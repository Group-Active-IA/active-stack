// Los adjuntos de texto y los PDF con extracción local van dentro del mensaje.
// Los archivos binarios admitidos van aparte en base64. En los dos casos se
// avisa antes de enviar su contenido al proveedor del agente.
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
export const MAX_PDF = 30 << 20;
export const MAX_BINARIO_TOTAL = 32 << 20;
export const MAX_IMAGENES_TOTAL = 8 << 20;
export const MAX_TEXTO_PDF = 8 << 20;
// El PDF del que se extrae el texto en el navegador (Codex) conserva su tope.
export const MAX_PDF_TEXTO = 6 << 20;
// Claude lee un PDF completo hasta 600 páginas; con más, se envía solo su texto.
export const MAX_PAGINAS_CLAUDE = 600;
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

/** Tope de un PDF según se envíe entero o se extraiga su texto en el navegador. */
export function limitePdf(pdfTexto?: boolean): number { return pdfTexto ? MAX_PDF_TEXTO : MAX_PDF; }

export interface Adjunto {
  nombre: string;
  texto: string;
  /** Solo en imágenes y PDF: contenido en base64, tipo, tamaño y el archivo para la miniatura. */
  datos?: string;
  tipo?: string;
  bytes?: number;
  archivo?: File;
  /** Solo en PDF enviados enteros o como texto: páginas contadas en el navegador. */
  paginas?: number;
  /** El PDF se envía como su texto, sin imágenes. */
  soloTexto?: boolean;
}
export type MotivoRechazo = "sensible" | "binario" | "grande" | "total" | "cantidad" | "ilegible" |
  "noAdmitido" | "documento" | "imagenGrande" | "pdfGrande" | "totalBinario" | "pdfSinTexto" | "pdfPaginas" | "mensaje" |
  "totalImagenes" | "pdfTextoGrande";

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
export async function leerAdjunto(archivo: File, actuales: Adjunto[], admitidos: string[] = [], agente?: string, pdfTexto = false): Promise<Adjunto | MotivoRechazo> {
  if (actuales.length >= MAX_ARCHIVOS) return "cantidad";
  if (esSensible(archivo.name)) return "sensible";
  const tipo = tipoBinario(archivo);
  if (!tipo && DOCUMENTOS.has(archivo.name.split(".").pop()?.toLowerCase() ?? "")) return "documento";
  if (tipo) {
    const pdf = tipo === "application/pdf";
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
    const binarios = actuales.reduce((suma, a) => suma + (a.bytes ?? 0), 0);
    if (!pdf && binarios + archivo.size > MAX_BINARIO_TOTAL) return "totalBinario";
    if (!pdf && actuales.reduce((suma, a) => suma + (a.tipo?.startsWith("image/") ? a.bytes ?? 0 : 0), 0) + archivo.size > MAX_IMAGENES_TOTAL) {
      return "totalImagenes";
    }
    let paginas: number | undefined;
    if (pdf) {
      const lectura = await leerPaginas(archivo, admitidos.includes("text/plain"));
      if (typeof lectura === "string") return lectura;
      if (lectura?.texto !== undefined) {
        const datos = new TextEncoder().encode(lectura.texto);
        if (binarios + datos.length > MAX_BINARIO_TOTAL) return "totalBinario";
        return { nombre: archivo.name, texto: "", tipo, bytes: datos.length, paginas: lectura.paginas, soloTexto: true, datos: await base64(datos) };
      }
      if (binarios + archivo.size > MAX_BINARIO_TOTAL) return "totalBinario";
      paginas = lectura?.paginas;
    }
    try {
      return { nombre: archivo.name, texto: "", tipo, bytes: archivo.size, archivo, datos: await base64(archivo),
        ...(paginas === undefined ? {} : { paginas }) };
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

/**
 * Cuenta las páginas de un PDF que se envía entero y, si pasa de las que lee Claude
 * y el agente recibe texto de PDF, extrae su texto. Si el navegador no puede leerlo,
 * el PDF se envía igual, sin el dato de páginas: el agente puede leerlo.
 */
async function leerPaginas(archivo: File, conTexto: boolean): Promise<{paginas: number; texto?: string} | "pdfTextoGrande" | "pdfSinTexto" | undefined> {
  try {
    const { leerPdfClaude } = await import("./textoPdf");
    const resultado = await leerPdfClaude(archivo, conTexto ? MAX_PAGINAS_CLAUDE : Infinity, MAX_TEXTO_PDF);
    if (resultado === "grande") return "pdfTextoGrande";
    if (resultado === "ilegible") return undefined;
    return resultado;
  } catch { return undefined; }
}

/** Un PDF que viaja entero y todavía se puede releer en el navegador. */
export function esPdfEntero(a: Adjunto): boolean { return a.tipo === "application/pdf" && Boolean(a.datos) && !a.soloTexto && Boolean(a.archivo); }

/**
 * Relee un PDF enviado entero y devuelve el mismo adjunto con solo su texto, sin mirar cuántas páginas
 * tiene: es lo que se ofrece cuando el modelo rechazó el PDF entero. `otros` son los demás adjuntos del
 * mensaje, para respetar el tope de archivos en base64.
 */
export async function soloTextoDe(adjunto: Adjunto, otros: Adjunto[]): Promise<Adjunto | MotivoRechazo> {
  if (!adjunto.archivo) return "ilegible";
  let lectura;
  try {
    const { leerPdfClaude } = await import("./textoPdf");
    lectura = await leerPdfClaude(adjunto.archivo, 0, MAX_TEXTO_PDF);
  } catch { return "ilegible"; }
  if (lectura === "grande") return "pdfTextoGrande";
  if (lectura === "ilegible" || lectura === "pdfSinTexto") return lectura;
  if (lectura.texto === undefined) return "pdfSinTexto";
  const datos = new TextEncoder().encode(lectura.texto);
  if (otros.reduce((suma, a) => suma + (a.bytes ?? 0), 0) + datos.length > MAX_BINARIO_TOTAL) return "totalBinario";
  return { nombre: adjunto.nombre, texto: "", tipo: adjunto.tipo, bytes: datos.length, paginas: lectura.paginas, soloTexto: true, datos: await base64(datos) };
}

/** Tokens aproximados de un PDF que viaja entero, según sus páginas (medido). */
export function tokensPdf(paginas: number, modelo?: string): number { return paginas * tokensPorPagina(modelo); }

/** Tokens aproximados de un texto, según sus bytes UTF-8. */
export function tokensTexto(bytes: number): number { return Math.ceil(bytes / BYTES_POR_TOKEN_TEXTO); }

/** Tokens aproximados de un PDF adjunto: por páginas si va entero, por el tamaño del texto si va solo el texto. */
export function tokensAdjuntoPdf(a: Adjunto, modelo?: string): number {
  return a.soloTexto ? tokensTexto(a.bytes ?? 0) : tokensPdf(a.paginas ?? 0, modelo);
}

/** Los archivos que viajan aparte del texto, en base64. El texto de un PDF va marcado. */
export function paraEnviar(adjuntos: Adjunto[]): {name: string; data: string; pdfText?: true}[] {
  return adjuntos.flatMap(a => a.datos ? [a.soloTexto ? {name: a.nombre, data: a.datos, pdfText: true as const} : {name: a.nombre, data: a.datos}] : []);
}

function cerca(texto: string): string {
  let largo = 3;
  for (const coincidencia of texto.matchAll(/`+/g)) largo = Math.max(largo, coincidencia[0].length + 1);
  return "`".repeat(largo);
}

/** Arma el texto final: el mensaje y, debajo, cada archivo con su nombre. */
export function conAdjuntos(mensaje: string, todos: Adjunto[]): string {
  const adjuntos = todos.filter(a => !a.datos);
  if (!adjuntos.length) return mensaje;
  const bloques = adjuntos.map(a => {
    const marca = cerca(a.texto);
    return `[Archivo adjunto: ${a.nombre}]\n${marca}\n${a.texto}\n${marca}`;
  });
  return `${mensaje}\n\n${bloques.join("\n\n")}`;
}
