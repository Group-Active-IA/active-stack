import { beforeEach, expect, it, vi } from "vitest";

const getDocument = vi.fn();
vi.mock("pdfjs-dist", () => ({getDocument: (...a: unknown[]) => getDocument(...a), GlobalWorkerOptions: {}}));
vi.mock("pdfjs-dist/build/pdf.worker.min.mjs?worker&url", () => ({default: "worker.js"}));

import { extraerTextoPdf } from "./textoPdf";

/** Un PDF falso de una página con el texto dado; cancel() falla como en pdf.js al cortar la lectura. */
function documento(texto: string) {
  const lector = {
    leido: false,
    read: vi.fn(async () => {
      if (lector.leido) return {done: true, value: undefined};
      lector.leido = true;
      return {done: false, value: {items: [{str: texto, hasEOL: false}]}};
    }),
    cancel: vi.fn(async () => { throw new Error("cancel rompe pdf.js"); }),
    releaseLock: vi.fn(),
  };
  const pagina = {streamTextContent: () => ({getReader: () => lector}), cleanup: vi.fn()};
  getDocument.mockReturnValue({promise: Promise.resolve({numPages: 1, getPage: async () => pagina}), destroy: vi.fn(async () => {})});
  return lector;
}

beforeEach(() => getDocument.mockReset());
const pdf = new File(["%PDF-"], "a.pdf", {type: "application/pdf"});

it("al superar el tope devuelve «grande», no «ilegible», y no cancela el lector", async () => {
  const lector = documento("x".repeat(100));
  expect(await extraerTextoPdf(pdf, 50)).toBe("grande");
  expect(lector.cancel).not.toHaveBeenCalled();
});

it("dentro del tope devuelve el texto", async () => {
  documento("hola");
  expect(await extraerTextoPdf(pdf, 50)).toEqual({texto: "hola"});
});
