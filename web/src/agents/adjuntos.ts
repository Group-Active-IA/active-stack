// Los adjuntos de texto y los PDF con extracción local (Codex) van dentro del mensaje.
// Las imágenes van aparte en base64. El PDF del chat de Claude no viaja en el mensaje: se sube
// al panel (`/chat/upload`) y el mensaje lleva solo su id. En todos los casos se avisa antes
// de enviar su contenido al proveedor del agente.
export const MAX_ARCHIVOS = 5;
// El servidor rechaza un mensaje de más de 64 KiB (bytes UTF-8): el texto de los archivos
// deja lugar al mensaje y al marco de cada adjunto.
export const MAX_MENSAJE = 64 << 10;
export const MAX_POR_ARCHIVO = 40 << 10;
export const MAX_TOTAL = 52 << 10;
// Codex acepta mensajes de hasta 64 KiB (drivers/codex/turn_input.go); Claude, lo mismo.
// OpenCode y los demás agentes ACP rechazan más de 32 KiB (drivers/acp/protocol.go): topes a la mitad.
export function limitesTexto(agente?: string) {
  return agente === "claude" || agente === "codex"
    ? { mensaje: MAX_MENSAJE, archivo: MAX_POR_ARCHIVO, total: MAX_TOTAL }
    : { mensaje: 32 << 10, archivo: 20 << 10, total: 26 << 10 };
}
// Los mismos topes que valida el servidor.
export const MAX_IMAGEN = 15 << 18;
// Tope de subida de un PDF (el mismo que usa Claude Code para leer un archivo por páginas).
export const MAX_PDF = 100 << 20;
export const MAX_IMAGENES_TOTAL = 8 << 20;
export const MAX_TEXTO_PDF = 8 << 20;
// El PDF del que se extrae el texto en el navegador (Codex) conserva su tope.
export const MAX_PDF_TEXTO = 6 << 20;
// Claude abre el PDF con Read: entero hasta 10 páginas, por partes (20 páginas por lectura) si tiene más.
export const MAX_PAGINAS_ENTERO = 10;
// Y solo si pesa hasta 20 MiB: más grande, Read lo abre por partes aunque tenga pocas páginas.
export const MAX_PDF_ENTERO = 20 << 20;
// Con más de 100 páginas el navegador también extrae el texto completo y se sube aparte.
export const MAX_PAGINAS_IMAGEN = 100;
// Estimación medida, texto e imagen por página: unos 3.100 con los modelos Claude 5.x (139.658 tokens por 45 páginas con
// Haiku 5.5) y unos 2.000 con los anteriores (91.429 por 45 páginas con Haiku 4.5). Sin modelo conocido se usa el mayor.
export const TOKENS_POR_PAGINA = 3100;
export const TOKENS_POR_PAGINA_ANTERIOR = 2000;

/** Tokens por página según el modelo efectivo del chat («claude-haiku-5-5»); el desconocido cuenta como 5.x. */
export function tokensPorPagina(modelo?: string): number {
  const mayor = /^claude-[a-z]+-(\d+)/.exec(modelo ?? "")?.[1];
  return mayor !== undefined && Number(mayor) < 5 ? TOKENS_POR_PAGINA_ANTERIOR : TOKENS_POR_PAGINA;
}
// Texto solo: la documentación de Anthropic (glosario) da unos 3,5 caracteres por token en inglés y,
// desde Claude 4.7, un 30 % más de tokens por el mismo texto: 3,5 / 1,3 = 2,7. No hay cifra oficial
// para el español; se usan bytes UTF-8 (≥ caracteres), así que la estimación queda del lado alto.
export const BYTES_POR_TOKEN_TEXTO = 2.7;

/** Tope de un PDF según se suba al panel (Claude) o se extraiga su texto en el navegador (Codex). */
export function limitePdf(pdfTexto?: boolean): number { return pdfTexto ? MAX_PDF_TEXTO : MAX_PDF; }

export interface Adjunto {
  nombre: string;
  texto: string;
  /** Solo en imágenes: contenido en base64. Un PDF de Claude no lleva `datos`: se sube aparte. */
  datos?: string;
  tipo?: string;
  bytes?: number;
  archivo?: File;
  /** Solo en un PDF de Claude: páginas contadas en el navegador. */
  paginas?: number;
  /** Identifica el adjunto mientras se sube (el nombre puede repetirse). */
  uid?: string;
  /** Texto extraído en el navegador, a subir junto al PDF: va si pasa de 100 páginas o falta el complemento. */
  textoExtraido?: string;
  /** Bytes UTF-8 del texto extraído, para estimar sus tokens. */
  textoBytes?: number;
  /** Estado de la subida al panel (solo PDF de Claude) y, si falló, por qué. */
  subida?: EstadoSubida;
  errorSubida?: {motivo: "tooLarge" | "unsupported" | "other"; limite?: number};
  /** Ids que devolvió el panel al subir el PDF y su texto. */
  fileId?: string;
  textFileId?: string;
}
/** `necesitaComplemento`: PDF sin texto que solo se puede leer con el complemento de lectura de PDF; no se sube hasta que esté listo. */
export type EstadoSubida = "subiendo" | "listo" | "error" | "necesitaComplemento";
export type MotivoRechazo = "sensible" | "binario" | "grande" | "total" | "cantidad" | "ilegible" |
  "noAdmitido" | "documento" | "imagenGrande" | "pdfGrande" | "pdfSinTexto" | "pdfPaginas" | "mensaje" |
  "totalImagenes" | "pdfTextoGrande" | "subidaGrande" | "subidaNoSoportada" | "subidaFallo";

const POR_EXTENSION: Record<string, string> = {
  png: "image/png", jpg: "image/jpeg", jpeg: "image/jpeg", gif: "image/gif", webp: "image/webp", pdf: "application/pdf",
};
// Documentos de Office y comprimidos: el agente los leería desde el disco del proyecto, y la interfaz no guarda archivos ahí.
const DOCUMENTOS = new Set(["docx", "doc", "xlsx", "xls", "pptx", "ppt", "odt", "ods", "zip", "rar", "7z", "gz", "tar"]);
const BINARIOS = new Set(Object.values(POR_EXTENSION));

function tipoBinario(archivo: File): string | undefined {
  if (BINARIOS.has(archivo.type)) return archivo.type;
  return POR_EXTENSION[archivo.name.split(".").pop()?.toLowerCase() ?? ""];
}

function base64Sincrono(datos: Uint8Array): string {
  let binario = "";
  for (let i = 0; i < datos.length; i += 0x8000) binario += String.fromCharCode(...datos.subarray(i, i + 0x8000));
  return btoa(binario);
}

/**
 * Base64 sin bloquear la interfaz: un archivo se codifica con FileReader, fuera del hilo principal
 * (el bucle tarda ~1,4 s con 30 MiB). El texto de un PDF (hasta 8 MiB) ya está en memoria y va en bucle.
 */
export function base64(origen: Blob | Uint8Array): Promise<string> {
  if (ArrayBuffer.isView(origen)) return Promise.resolve(base64Sincrono(origen as Uint8Array));
  if (typeof FileReader === "undefined") return origen.arrayBuffer().then(b => base64Sincrono(new Uint8Array(b)));
  return new Promise((resolver, rechazar) => {
    const lector = new FileReader();
    lector.onerror = () => rechazar(lector.error);
    lector.onload = () => {
      const url = String(lector.result);
      resolver(url.slice(url.indexOf(",") + 1));
    };
    lector.readAsDataURL(origen);
  });
}

const SENSIBLE = /(^|[\/])(\.env(\..*)?|id_(rsa|dsa|ecdsa|ed25519)|.*\.(pem|key|p12|pfx|keystore|jks)|\.npmrc|\.netrc|credentials(\.json)?|secrets?(\.\w+)?)$/i;

/** Bytes UTF-8 de un texto: es lo que mide el servidor, no los caracteres. */
export function bytesUtf8(texto: string): number { return new TextEncoder().encode(texto).length; }

export function esSensible(nombre: string): boolean { return SENSIBLE.test(nombre); }

/** Lee un archivo como texto, o dice por qué no se puede adjuntar. */
export async function leerAdjunto(archivo: File, actuales: Adjunto[], admitidos: string[] = [], agente?: string, pdfTexto = false, pdfListo = false, archivosLocales = false): Promise<Adjunto | MotivoRechazo> {
  if (actuales.length >= MAX_ARCHIVOS) return "cantidad";
  if (esSensible(archivo.name)) return "sensible";
  const tipo = tipoBinario(archivo);
  if (!tipo && DOCUMENTOS.has(archivo.name.split(".").pop()?.toLowerCase() ?? "")) return "documento";
  if (tipo) {
    const pdf = tipo === "application/pdf";
    if (pdf && archivosLocales) return leerPdfParaSubir(archivo, tipo, pdfListo);
    const extraerPDF = pdf && pdfTexto;
    if (!admitidos.includes(tipo) && !extraerPDF) return "noAdmitido";
    if (archivo.size > (pdf ? limitePdf(extraerPDF) : MAX_IMAGEN)) return pdf ? "pdfGrande" : "imagenGrande";
    if (extraerPDF) {
      const limites = limitesTexto(agente);
      const disponible = limites.total - actuales.reduce((suma, a) => suma + bytesUtf8(a.texto), 0);
      if (disponible <= 0) return "total";
      try {
        const { extraerTextoPdf } = await import("./textoPdf");
        const resultado = await extraerTextoPdf(archivo, Math.min(limites.archivo, disponible));
        if (resultado === "grande" && disponible < limites.archivo) return "total";
        return typeof resultado === "string" ? resultado : { nombre: archivo.name, tipo, texto: resultado.texto };
      } catch { return "ilegible"; }
    }
    if (actuales.reduce((suma, a) => suma + (a.tipo?.startsWith("image/") ? a.bytes ?? 0 : 0), 0) + archivo.size > MAX_IMAGENES_TOTAL) {
      return "totalImagenes";
    }
    try {
      return { nombre: archivo.name, texto: "", tipo, bytes: archivo.size, archivo, datos: await base64(archivo) };
    } catch { return "ilegible"; }
  }
  if (archivo.size > limitesTexto(agente).archivo) return "grande";
  const usado = actuales.reduce((suma, a) => suma + bytesUtf8(a.texto), 0);
  if (usado + archivo.size > limitesTexto(agente).total) return "total";
  let texto: string;
  try { texto = await archivo.text(); } catch { return "ilegible"; }
  if (texto.includes("\u0000")) return "binario";
  return { nombre: archivo.name, texto };
}

let contador = 0;

/** Páginas de un PDF, sin extraer texto; 0 si el navegador no lo puede leer. */
export async function contarPaginas(archivo: File): Promise<number> {
  try {
    const { leerPdfClaude } = await import("./textoPdf");
    const conteo = await leerPdfClaude(archivo, Infinity, MAX_TEXTO_PDF);
    return typeof conteo === "object" ? conteo.paginas : 0;
  } catch { return 0; }
}

/**
 * PDF del chat de Claude: se cuentan las páginas en el navegador y se decide si hace falta el texto.
 * Con más de 100 páginas, o sin el complemento de lectura de PDF (Claude solo vería texto), se extrae
 * el texto completo para subirlo junto al PDF. El adjunto queda «subiendo»: lo sube quien llama.
 */
async function leerPdfParaSubir(archivo: File, tipo: string, pdfListo: boolean): Promise<Adjunto | MotivoRechazo> {
  if (archivo.size > MAX_PDF) return "pdfGrande";
  const { leerPdfClaude } = await import("./textoPdf");
  let lectura;
  try { lectura = await leerPdfClaude(archivo, pdfListo ? MAX_PAGINAS_IMAGEN : 0, MAX_TEXTO_PDF); } catch { lectura = "ilegible" as const; }
  const base = { nombre: archivo.name, texto: "", tipo, bytes: archivo.size, archivo, uid: `pdf-${++contador}` };
  let paginas = 0;
  let texto: string | undefined;
  if (lectura === "grande") {
    // Sin complemento el texto sería lo único que Claude tendría: no se puede adjuntar.
    if (!pdfListo) return "pdfTextoGrande";
    // Con el complemento se sube sin texto y Claude lo lee por páginas.
    paginas = await contarPaginas(archivo);
  } else if (lectura === "pdfSinTexto") {
    // Escaneado: solo el complemento puede leerlo. Espera a que esté listo; con él, sube como un PDF normal.
    if (!pdfListo) return { ...base, paginas: 0, subida: "necesitaComplemento" };
    paginas = await contarPaginas(archivo);
  } else if (lectura === "ilegible") {
    if (!pdfListo) return lectura;
  } else { paginas = lectura.paginas; texto = lectura.texto; }
  return { ...base, paginas, subida: "subiendo",
    ...(texto === undefined ? {} : { textoExtraido: texto, textoBytes: bytesUtf8(texto) }) };
}

/** Tokens aproximados de un PDF que Claude lee con imágenes, según sus páginas (medido). */
export function tokensPdf(paginas: number, modelo?: string): number { return paginas * tokensPorPagina(modelo); }

/** Tokens aproximados de un texto, según sus bytes UTF-8. */
export function tokensTexto(bytes: number): number { return Math.ceil(bytes / BYTES_POR_TOKEN_TEXTO); }

/** Tokens aproximados de un PDF de Claude si lo lee entero: por sus páginas. */
export function tokensAdjuntoPdf(a: Adjunto, modelo?: string): number { return tokensPdf(a.paginas ?? 0, modelo); }

/** Las imágenes, que viajan aparte del texto en base64. */
export function paraEnviar(adjuntos: Adjunto[]): {name: string; data: string}[] {
  return adjuntos.flatMap(a => a.datos ? [{name: a.nombre, data: a.datos}] : []);
}

/** Los PDF ya subidos al panel: el mensaje lleva sus ids, nunca su contenido ni una ruta. */
export function uploadsPara(adjuntos: Adjunto[]): {fileId: string; textFileId?: string; pages: number}[] {
  return adjuntos.flatMap(a => a.fileId
    ? [{fileId: a.fileId, ...(a.textFileId ? {textFileId: a.textFileId} : {}), pages: a.paginas ?? 0}] : []);
}

/** Hay un archivo que todavía se sube o que no se pudo subir: el mensaje no sale. */
export function subidaPendiente(adjuntos: Adjunto[]): boolean { return adjuntos.some(a => a.subida !== undefined && a.subida !== "listo"); }

function cerca(texto: string): string {
  let largo = 3;
  for (const coincidencia of texto.matchAll(/`+/g)) largo = Math.max(largo, coincidencia[0].length + 1);
  return "`".repeat(largo);
}

/** Arma el texto final: el mensaje y, debajo, cada archivo con su nombre. */
export function conAdjuntos(mensaje: string, todos: Adjunto[]): string {
  const adjuntos = todos.filter(a => !a.datos && !a.subida);
  if (!adjuntos.length) return mensaje;
  const bloques = adjuntos.map(a => {
    const marca = cerca(a.texto);
    return `[Archivo adjunto: ${a.nombre}]\n${marca}\n${a.texto}\n${marca}`;
  });
  return `${mensaje}\n\n${bloques.join("\n\n")}`;
}
