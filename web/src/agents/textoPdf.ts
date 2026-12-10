import { getDocument, GlobalWorkerOptions } from "pdfjs-dist";
import worker from "pdfjs-dist/build/pdf.worker.min.mjs?worker&url";

export const MAX_PAGINAS_PDF = 100;
const MAX_TIEMPO_PDF = 15_000;

type ResultadoPdf = {texto: string} | "grande" | "ilegible" | "pdfSinTexto" | "pdfPaginas";

// The browser only extracts selectable text. The worker lives on the same
// origin and receives the bytes explicitly selected in the composer.
export async function extraerTextoPdf(archivo: File, limite: number): Promise<ResultadoPdf> {
  GlobalWorkerOptions.workerSrc = worker;
  const tarea = getDocument({
    data: new Uint8Array(await archivo.arrayBuffer()),
    stopAtErrors: true,
    disableFontFace: true,
    useSystemFonts: false,
    useWorkerFetch: false,
    useWasm: false,
    isOffscreenCanvasSupported: false,
    isImageDecoderSupported: false,
  });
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
            if (bytes >= limite) {
              await lector.cancel();
              return "grande";
            }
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
