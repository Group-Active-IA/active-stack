import { describe, expect, it } from "vitest";
import { conAdjuntos, esSensible, leerAdjunto, MAX_ARCHIVOS, MAX_POR_ARCHIVO, limitesTexto } from "./adjuntos";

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
});

describe("adjuntos: tope por agente", () => {
  it("usa la mitad con agentes que no son Claude", async () => {
    const texto = "a".repeat(25 << 10);
    expect(limitesTexto("gemini").mensaje).toBe(32 << 10);
    expect(await leerAdjunto(archivo("x.txt", texto), [], [], "gemini")).toBe("grande");
    expect(typeof await leerAdjunto(archivo("x.txt", texto), [], [], "claude")).toBe("object");
  });
});
