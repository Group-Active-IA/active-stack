import { describe, expect, it, vi } from "vitest";
import { conAdjuntos, esSensible, leerAdjunto, MAX_ARCHIVOS, MAX_PDF, MAX_POR_ARCHIVO, limitesTexto } from "./adjuntos";
import { extraerTextoPdf } from "./textoPdf";

vi.mock("./textoPdf", () => ({extraerTextoPdf: vi.fn()}));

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
    const grande = new File([new Uint8Array(MAX_PDF+1)], "grande.pdf", {type:"application/pdf"});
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
