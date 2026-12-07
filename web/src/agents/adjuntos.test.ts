import { describe, expect, it } from "vitest";
import { conAdjuntos, esSensible, leerAdjunto, MAX_ARCHIVOS, MAX_POR_ARCHIVO } from "./adjuntos";

const archivo = (nombre: string, contenido: string) => new File([contenido], nombre);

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
