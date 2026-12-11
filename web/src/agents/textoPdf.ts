import { getDocument, GlobalWorkerOptions } from "pdfjs-dist";
import worker from "pdfjs-dist/build/pdf.worker.min.mjs?worker&url";

export const MAX_PAGINAS_PDF = 100;
const MAX_TIEMPO_PDF = 15_000;

type ResultadoPdf = {texto: string} | "grande" | "ilegible" | "pdfSinTexto" | "pdfPaginas";

// The browser only extracts selectable text. The worker lives on the same
// origin and receives the bytes explicitly selected in the composer.
async function abrirPdf(archivo: File) {
  GlobalWorkerOptions.workerSrc = worker;
  return getDocument({
    data: new Uint8Array(await archivo.arrayBuffer()),
    stopAtErrors: true,
    disableFontFace: true,
    useSystemFonts: false,
    useWorkerFetch: false,
    useWasm: false,
    isOffscreenCanvasSupported: false,
    isImageDecoderSupported: false,
  });
}

export async function extraerTextoPdf(archivo: File, limite: number): Promise<ResultadoPdf> {
  const tarea = await abrirPdf(archivo);
  const vencimiento = setTimeout(() => void tarea.destroy().catch(() => {}), MAX_TIEMPO_PDF);
  try {
    const pdf = await tarea.promise;
    if (pdf.numPages > MAX_PAGINAS_PDF) return "pdfPaginas";
    const partes: string[] = [];
    const encoder = new TextEncoder();
    let bytes = 0;
    for (let numero = 1; numero <= pdf.numPages; numero++) {
      const pagina = await pdf.getPage(numero);
      const lector = pagina.streamTextContent().getReader();
      try {
        for (;;) {
          const parte = await lector.read();
          if (parte.done) break;
          for (const item of parte.value.items) {
            if (typeof item.str !== "string") continue;
            const texto = item.str + (item.hasEOL ? "\n" : " ");
            bytes += encoder.encode(texto).length;
            // No se cancela el lector: cancel() hace fallar a pdf.js y el límite se leería como PDF
            // ilegible. Al salir, destroy() de la tarea detiene la extracción.
            if (bytes >= limite) return "grande";
            partes.push(texto);
          }
        }
      } finally {
        lector.releaseLock();
        pagina.cleanup();
      }
      partes.push("\n");
      bytes++;
    }
    const texto = partes.join("").trim();
    return texto ? {texto} : "pdfSinTexto";
  } catch {
    return "ilegible";
  } finally {
    clearTimeout(vencimiento);
    await tarea.destroy().catch(() => {});
  }
}

// Claude reads the whole PDF up to its page limit. A longer one travels as its
// text only. Reading many pages takes longer than the extraction for Codex.
const MAX_TIEMPO_PDF_CLAUDE = 60_000;

export type PdfClaude = {paginas: number; texto?: string} | "grande" | "ilegible" | "pdfSinTexto";

/** Counts the pages and, above maxPaginas, extracts up to limite bytes of UTF-8 text. */
export async function leerPdfClaude(archivo: File, maxPaginas: number, limite: number): Promise<PdfClaude> {
  const tarea = await abrirPdf(archivo);
  const vencimiento = setTimeout(() => void tarea.destroy().catch(() => {}), MAX_TIEMPO_PDF_CLAUDE);
  try {
    const pdf = await tarea.promise;
    const paginas = pdf.numPages;
    if (paginas <= maxPaginas) return {paginas};
    const partes: string[] = [];
    const encoder = new TextEncoder();
    let bytes = 0;
    for (let numero = 1; numero <= paginas; numero++) {
      const pagina = await pdf.getPage(numero);
      try {
        // getTextContent reads the whole page, so going over the limit needs no
        // cancellation: the task is destroyed below.
        const contenido = await pagina.getTextContent();
        for (const item of contenido.items) {
          if (!("str" in item) || typeof item.str !== "string") continue;
          const texto = item.str + (item.hasEOL ? "\n" : " ");
          bytes += encoder.encode(texto).length;
          if (bytes > limite) return "grande";
          partes.push(texto);
        }
      } finally {
        pagina.cleanup();
      }
      partes.push("\n");
      if (++bytes > limite) return "grande";
    }
    const texto = partes.join("").trim();
    return texto ? {paginas, texto} : "pdfSinTexto";
  } catch {
    return "ilegible";
  } finally {
    clearTimeout(vencimiento);
    await tarea.destroy().catch(() => {});
  }
}
