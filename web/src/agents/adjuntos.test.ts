import { describe, expect, it, vi } from "vitest";
import { conAdjuntos, esSensible, leerAdjunto, MAX_ARCHIVOS, MAX_IMAGEN, MAX_IMAGENES_TOTAL, MAX_PAGINAS_IMAGEN, MAX_PDF, MAX_PDF_TEXTO,
  MAX_POR_ARCHIVO, MAX_TEXTO_PDF, base64, limitePdf, subidaPendiente, uploadsPara, limitesTexto, paraEnviar, tokensAdjuntoPdf, tokensPdf, tokensPorPagina, tokensTexto } from "./adjuntos";
import { extraerTextoPdf, leerPdfClaude } from "./textoPdf";

vi.mock("./textoPdf", () => ({extraerTextoPdf: vi.fn(), leerPdfClaude: vi.fn(async () => "ilegible")}));

const archivo = (nombre: string, contenido: string) => new File([contenido], nombre);

describe("adjuntos: documentos y bytes", () => {
  it.each(["a.docx", "b.xlsx", "c.zip"])("explica el rechazo de %s", async nombre => {
    expect(await leerAdjunto(archivo(nombre, "PK"), [])).toBe("documento");
  });
  it("cuenta bytes UTF-8 y no caracteres", async () => {
    // 30000 caracteres de 2 bytes = 60000 bytes: pasa el tope por archivo solo si se cuentan bytes (40 KiB).
    expect(await leerAdjunto(archivo("tildes.txt", "é".repeat(30000)), [])).toBe("grande");
  });
});

describe("adjuntos", () => {
  it.each([".env", ".env.local", "src/.env", "clave.pem", "id_rsa", "a/b/server.key", "credentials.json", ".npmrc"])("rechaza %s por sensible", nombre => {
    expect(esSensible(nombre)).toBe(true);
  });
  it.each(["README.md", "env.ts", "turnos.tsx", "key.md", "pemex.txt"])("acepta %s", nombre => {
    expect(esSensible(nombre)).toBe(false);
  });

  it("lee texto y rechaza binarios, grandes y sensibles", async () => {
    expect(await leerAdjunto(archivo("a.txt", "hola"), [])).toEqual({nombre: "a.txt", texto: "hola"});
    expect(await leerAdjunto(archivo("a.bin", "ab\u0000cd"), [])).toBe("binario");
    expect(await leerAdjunto(archivo("grande.txt", "x".repeat(MAX_POR_ARCHIVO + 1)), [])).toBe("grande");
    expect(await leerAdjunto(archivo(".env", "SECRETO=1"), [])).toBe("sensible");
  });

  it("respeta el máximo de archivos y el total", async () => {
    const llenos = Array.from({length: MAX_ARCHIVOS}, (_, i) => ({nombre: `${i}`, texto: "x"}));
    expect(await leerAdjunto(archivo("otro.txt", "x"), llenos)).toBe("cantidad");
    const casiLleno = [{nombre: "a", texto: "x".repeat(MAX_POR_ARCHIVO)}, {nombre: "b", texto: "x".repeat(MAX_POR_ARCHIVO - 10)}];
    expect(await leerAdjunto(archivo("c.txt", "x".repeat(100)), casiLleno)).toBe("total");
  });

  it("arma el mensaje con cada archivo y no se confunde con bloques de código propios", () => {
    const texto = conAdjuntos("Mirá esto", [{nombre: "a.md", texto: "```js\nx\n```"}]);
    expect(texto.startsWith("Mirá esto\n\n[Archivo adjunto: a.md]\n````")).toBe(true);
    expect(conAdjuntos("solo texto", [])).toBe("solo texto");
  });
});

describe("imágenes y PDF", () => {
  const pdf = new File(["%PDF-"], "informe.pdf", {type: "application/pdf"});

  it("los acepta en base64 solo si el agente los recibe", async () => {
    expect(await leerAdjunto(pdf, [])).toBe("noAdmitido");
    const aceptado = await leerAdjunto(pdf, [], ["application/pdf"]);
    expect(aceptado).toMatchObject({nombre: "informe.pdf", datos: "JVBERi0=", tipo: "application/pdf", texto: ""});
  });

  it("no mete su contenido dentro del texto del mensaje", () => {
    expect(conAdjuntos("mirá", [{nombre: "informe.pdf", texto: "", datos: "JVBERi0="}])).toBe("mirá");
  });

  it("convierte solo cuando se anuncia la extracción de PDF", async () => {
    vi.mocked(extraerTextoPdf).mockResolvedValueOnce({texto: "Clave PDF: ORQUIDEA-3172"});
    const adjunto = await leerAdjunto(pdf, [], ["image/png"], "codex", true);
    expect(adjunto).toEqual({nombre:"informe.pdf", tipo:"application/pdf", texto:"Clave PDF: ORQUIDEA-3172"});
    expect(extraerTextoPdf).toHaveBeenLastCalledWith(pdf, limitesTexto("codex").archivo);
    expect(typeof adjunto !== "string" && conAdjuntos("Mirá", [adjunto])).toContain("Clave PDF: ORQUIDEA-3172");
  });

  it("respeta el límite del PDF y el de los adjuntos de texto", async () => {
    vi.mocked(extraerTextoPdf).mockClear();
    const grande = new File([new Uint8Array(MAX_PDF_TEXTO+1)], "grande.pdf", {type:"application/pdf"});
    expect(await leerAdjunto(grande, [], [], "codex", true)).toBe("pdfGrande");
    expect(extraerTextoPdf).not.toHaveBeenCalled();
    vi.mocked(extraerTextoPdf).mockResolvedValueOnce("grande");
    const casiLleno = [{nombre:"previo.txt", texto:"x".repeat(limitesTexto("codex").total-12)}];
    expect(await leerAdjunto(pdf, casiLleno, [], "codex", true)).toBe("total");
    expect(extraerTextoPdf).toHaveBeenLastCalledWith(pdf, 12);
  });

  it("distingue un escaneo sin texto, un PDF corrupto y un PDF de demasiadas páginas", async () => {
    for (const motivo of ["pdfSinTexto", "ilegible", "pdfPaginas"] as const) {
      vi.mocked(extraerTextoPdf).mockResolvedValueOnce(motivo);
      expect(await leerAdjunto(pdf, [], [], "codex", true)).toBe(motivo);
    }
  });
});

describe("adjuntos: tope por agente", () => {
  it("usa la mitad con agentes que no son Claude", async () => {
    const texto = "a".repeat(25 << 10);
    expect(limitesTexto("gemini").mensaje).toBe(32 << 10);
    expect(await leerAdjunto(archivo("x.txt", texto), [], [], "gemini")).toBe("grande");
    expect(typeof await leerAdjunto(archivo("x.txt", texto), [], [], "claude")).toBe("object");
  });
});

describe("adjuntos: Codex y OpenCode conservan sus topes", () => {
  it("mantiene los topes de texto y el del PDF que se extrae", () => {
    // Codex acepta 64 KiB por mensaje (drivers/codex/turn_input.go); OpenCode y ACP, 32 KiB (drivers/acp/protocol.go).
    expect(limitesTexto("codex")).toEqual(limitesTexto("claude"));
    expect(limitesTexto("codex")).toEqual({mensaje: 64 << 10, archivo: 40 << 10, total: 52 << 10});
    expect(limitesTexto("opencode")).toEqual({mensaje: 32 << 10, archivo: 20 << 10, total: 26 << 10});
    expect(limitePdf(true)).toBe(6 << 20);
    expect(MAX_PDF_TEXTO).toBe(6 << 20);
    expect(MAX_IMAGENES_TOTAL).toBe(8 << 20);
  });

  it("no cuenta páginas en el PDF que extrae Codex", async () => {
    vi.mocked(leerPdfClaude).mockClear();
    vi.mocked(extraerTextoPdf).mockResolvedValueOnce({texto: "hola"});
    await leerAdjunto(new File(["%PDF-"], "a.pdf", {type: "application/pdf"}), [], ["image/png"], "codex", true);
    expect(leerPdfClaude).not.toHaveBeenCalled();
  });

  it("rechaza más de 8 MB en imágenes como antes", async () => {
    const imagen = (nombre: string) => new File([new Uint8Array(MAX_IMAGEN)], nombre, {type: "image/png"});
    const previas = [{nombre: "a.png", texto: "", tipo: "image/png", bytes: MAX_IMAGEN, datos: "x"},
      {nombre: "b.png", texto: "", tipo: "image/png", bytes: MAX_IMAGEN, datos: "x"}];
    expect(await leerAdjunto(imagen("c.png"), previas, ["image/png"], "codex")).toBe("totalImagenes");
  });
});

describe("PDF en el chat de Claude", () => {
  const admitidos = ["application/pdf", "text/plain"];
  const pdf = new File(["%PDF-"], "informe.pdf", {type: "application/pdf"});

  it("acepta un PDF de 100 MiB y rechaza uno más grande, sin leerlo", async () => {
    expect(MAX_PDF).toBe(100 << 20);
    const tope = new File([new Uint8Array(MAX_PDF)], "tope.pdf", {type: "application/pdf"});
    vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 43});
    expect(await leerAdjunto(tope, [], admitidos, "claude", false, true, true)).toMatchObject({nombre: "tope.pdf", bytes: MAX_PDF, paginas: 43});
    vi.mocked(leerPdfClaude).mockClear();
    const grande = new File([new Uint8Array(MAX_PDF + 1)], "grande.pdf", {type: "application/pdf"});
    expect(await leerAdjunto(grande, [], admitidos, "claude", false, true, true)).toBe("pdfGrande");
    expect(leerPdfClaude).not.toHaveBeenCalled();
  });

  it("cuenta las páginas, queda para subir y no lleva base64", async () => {
    vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 43});
    const adjunto = await leerAdjunto(pdf, [], admitidos, "claude", false, true, true);
    expect(adjunto).toMatchObject({nombre: "informe.pdf", paginas: 43, subida: "subiendo", bytes: 5});
    expect(adjunto).not.toHaveProperty("datos");
    expect(adjunto).not.toHaveProperty("textoExtraido");
    expect(leerPdfClaude).toHaveBeenLastCalledWith(pdf, MAX_PAGINAS_IMAGEN, MAX_TEXTO_PDF);
    expect(paraEnviar([adjunto as never])).toEqual([]);
    expect(conAdjuntos("mirá", [adjunto as never])).toBe("mirá");
  });

  it("con más de 100 páginas también extrae el texto completo", async () => {
    vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 700, texto: "ñandú"});
    const adjunto = await leerAdjunto(pdf, [], admitidos, "claude", false, true, true);
    expect(adjunto).toMatchObject({paginas: 700, textoExtraido: "ñandú", textoBytes: 7, subida: "subiendo"});
  });

  it("sin el complemento extrae el texto aunque tenga pocas páginas", async () => {
    vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 3, texto: "hola"});
    const adjunto = await leerAdjunto(pdf, [], admitidos, "claude", false, false, true);
    expect(leerPdfClaude).toHaveBeenLastCalledWith(pdf, 0, MAX_TEXTO_PDF);
    expect(adjunto).toMatchObject({paginas: 3, textoExtraido: "hola"});
  });

  it("explica un texto demasiado grande o ausente", async () => {
    // Sin complemento el texto es lo único que Claude tendría: se rechaza.
    vi.mocked(leerPdfClaude).mockResolvedValueOnce("grande");
    expect(await leerAdjunto(pdf, [], admitidos, "claude", false, false, true)).toBe("pdfTextoGrande");
    // Con complemento se sube sin texto, para que lea por páginas.
    vi.mocked(leerPdfClaude).mockResolvedValueOnce("grande").mockResolvedValueOnce({paginas: 900});
    const sinTexto = await leerAdjunto(pdf, [], admitidos, "claude", false, true, true);
    expect(sinTexto).toMatchObject({paginas: 900, subida: "subiendo"});
    expect(sinTexto).not.toHaveProperty("textoExtraido");
    // Escaneado sin complemento: espera al complemento, sin subirse.
    vi.mocked(leerPdfClaude).mockResolvedValueOnce("pdfSinTexto");
    expect(await leerAdjunto(pdf, [], admitidos, "claude", false, false, true)).toMatchObject({subida: "necesitaComplemento", paginas: 0});
    vi.mocked(leerPdfClaude).mockResolvedValueOnce("ilegible");
    expect(await leerAdjunto(pdf, [], admitidos, "claude", false, false, true)).toBe("ilegible");
  });

  it("con el complemento, un escaneo sin texto sube igual y cuenta sus páginas", async () => {
    vi.mocked(leerPdfClaude).mockResolvedValueOnce("pdfSinTexto").mockResolvedValueOnce({paginas: 150});
    expect(await leerAdjunto(pdf, [], admitidos, "claude", false, true, true)).toMatchObject({paginas: 150, subida: "subiendo"});
    vi.mocked(leerPdfClaude).mockResolvedValueOnce("ilegible");
    const ilegible = await leerAdjunto(pdf, [], admitidos, "claude", false, true, true);
    expect(ilegible).toMatchObject({paginas: 0, subida: "subiendo"});
  });

  it("un PDF subido no cuenta en el total de imágenes", async () => {
    vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 1});
    const previo = [{nombre: "a.pdf", texto: "", tipo: "application/pdf", bytes: 50 << 20, subida: "listo" as const}];
    expect(typeof await leerAdjunto(pdf, previo, admitidos, "claude", false, true, true)).toBe("object");
  });

  it("manda los ids subidos en uploads y bloquea el envío mientras sube o falla", () => {
    const listo = {nombre: "a.pdf", texto: "", tipo: "application/pdf", paginas: 12, fileId: "f1", textFileId: "t1", subida: "listo" as const};
    const sinTexto = {nombre: "b.pdf", texto: "", tipo: "application/pdf", paginas: 2, fileId: "f2", subida: "listo" as const};
    expect(uploadsPara([listo, sinTexto, {nombre: "c.txt", texto: "x"}])).toEqual([
      {fileId: "f1", textFileId: "t1", pages: 12}, {fileId: "f2", pages: 2}]);
    expect(subidaPendiente([listo, sinTexto])).toBe(false);
    expect(subidaPendiente([listo, {...sinTexto, subida: "subiendo"}])).toBe(true);
    expect(subidaPendiente([{...sinTexto, subida: "error"}])).toBe(true);
    expect(subidaPendiente([{nombre: "x.png", texto: "", datos: "x"}])).toBe(false);
  });

  it("las imágenes siguen en base64", async () => {
    const imagen = new File(["abc"], "a.png", {type: "image/png"});
    const adjunto = await leerAdjunto(imagen, [], ["image/png"], "claude", false, true, true);
    expect(adjunto).toMatchObject({nombre: "a.png", datos: "YWJj"});
    expect(paraEnviar([adjunto as never])).toEqual([{name: "a.png", data: "YWJj"}]);
  });
});

describe("adjuntos: Codex acepta un texto de hasta 64 KiB", () => {
  it("admite un archivo de 30 KiB con Codex y lo rechaza con OpenCode", async () => {
    const texto = "a".repeat(30 << 10);
    expect(typeof await leerAdjunto(archivo("x.txt", texto), [], [], "codex")).toBe("object");
    expect(await leerAdjunto(archivo("x.txt", texto), [], [], "opencode")).toBe("grande");
  });
});

describe("adjuntos: tokens aproximados", () => {
  it("un PDF entero cuenta por página según el modelo y solo el texto, por su tamaño (2,7 bytes por token)", () => {
    expect(tokensPdf(43)).toBe(133_300);
    expect(tokensPdf(45, "claude-haiku-5-5")).toBe(139_500);
    expect(tokensPdf(45, "claude-haiku-4-5")).toBe(90_000);
    expect(tokensPdf(43, "claude-opus-4-8")).toBe(86_000);
    expect(tokensPorPagina("claude-sonnet-5-5[1m]")).toBe(3100);
    expect(tokensPorPagina("claude-haiku-4-5-20251001")).toBe(2000);
    expect(tokensPorPagina("algo-raro")).toBe(3100);
    expect(tokensPorPagina(undefined)).toBe(3100);
    expect(tokensTexto(2700)).toBe(1000);
    expect(tokensTexto(1)).toBe(1);
    expect(tokensAdjuntoPdf({nombre: "a.pdf", texto: "", paginas: 700, bytes: 2700})).toBe(2_170_000);
    expect(tokensAdjuntoPdf({nombre: "a.pdf", texto: "", paginas: 700, bytes: 2700}, "claude-haiku-4-5")).toBe(1_400_000);
  });
});

describe("adjuntos: base64 de un archivo grande", () => {
  it("codifica 30 MiB sin desbordar la pila y coincide con la referencia", async () => {
    const bytes = new Uint8Array(30 << 20);
    for (let i = 0; i < bytes.length; i += 251) bytes[i] = i & 255;
    const inicio = performance.now();
    const codificado = await base64(new File([bytes], "grande.pdf", {type: "application/pdf"}));
    console.log(`base64 30 MiB en jsdom: ${Math.round(performance.now() - inicio)} ms`);
    expect(codificado.length).toBe(Math.ceil(bytes.length / 3) * 4);
    expect(codificado).toBe(Buffer.from(bytes).toString("base64"));
    await expect(base64(bytes.subarray(0, 5))).resolves.toBe(Buffer.from(bytes.subarray(0, 5)).toString("base64"));
  });
});
