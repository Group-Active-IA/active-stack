// Adjuntar archivos al mensaje. El texto va dentro del mensaje; las imágenes y los
// PDF van aparte, en base64, solo si el agente declara que los recibe. En los dos
// casos el contenido viaja al proveedor del agente: la interfaz lo avisa antes.
export const MAX_ARCHIVOS = 5;
// El servidor rechaza un mensaje de más de 64 KiB (bytes UTF-8): el texto de los archivos
// deja lugar al mensaje y al marco de cada adjunto.
export const MAX_MENSAJE = 64 << 10;
export const MAX_POR_ARCHIVO = 40 << 10;
export const MAX_TOTAL = 52 << 10;
// Los demás agentes (ACP) rechazan mensajes de más de 32 KiB: topes a la mitad.
export function limitesTexto(agente?: string) {
  return agente === "claude" ? { mensaje: MAX_MENSAJE, archivo: MAX_POR_ARCHIVO, total: MAX_TOTAL } : { mensaje: 32 << 10, archivo: 20 << 10, total: 26 << 10 };
}
// Los mismos topes que valida el servidor.
export const MAX_IMAGEN = 15 << 18;
export const MAX_PDF = 6 << 20;
export const MAX_BINARIO_TOTAL = 8 << 20;

export interface Adjunto {
  nombre: string;
  texto: string;
  /** Solo en imágenes y PDF: contenido en base64, tipo, tamaño y el archivo para la miniatura. */
  datos?: string;
  tipo?: string;
  bytes?: number;
  archivo?: File;
}
export type MotivoRechazo = "sensible" | "binario" | "grande" | "total" | "cantidad" | "ilegible" |
  "noAdmitido" | "documento" | "imagenGrande" | "pdfGrande" | "totalBinario";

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

function base64(datos: Uint8Array): string {
  let binario = "";
  for (let i = 0; i < datos.length; i += 0x8000) binario += String.fromCharCode(...datos.subarray(i, i + 0x8000));
  return btoa(binario);
}

const SENSIBLE = /(^|[\/])(\.env(\..*)?|id_(rsa|dsa|ecdsa|ed25519)|.*\.(pem|key|p12|pfx|keystore|jks)|\.npmrc|\.netrc|credentials(\.json)?|secrets?(\.\w+)?)$/i;

/** Bytes UTF-8 de un texto: es lo que mide el servidor, no los caracteres. */
export function bytesUtf8(texto: string): number { return new TextEncoder().encode(texto).length; }

export function esSensible(nombre: string): boolean { return SENSIBLE.test(nombre); }

/** Lee un archivo como texto, o dice por qué no se puede adjuntar. */
export async function leerAdjunto(archivo: File, actuales: Adjunto[], admitidos: string[] = [], agente?: string): Promise<Adjunto | MotivoRechazo> {
  if (actuales.length >= MAX_ARCHIVOS) return "cantidad";
  if (esSensible(archivo.name)) return "sensible";
  const tipo = tipoBinario(archivo);
  if (!tipo && DOCUMENTOS.has(archivo.name.split(".").pop()?.toLowerCase() ?? "")) return "documento";
  if (tipo) {
    if (!admitidos.includes(tipo)) return "noAdmitido";
    const pdf = tipo === "application/pdf";
    if (archivo.size > (pdf ? MAX_PDF : MAX_IMAGEN)) return pdf ? "pdfGrande" : "imagenGrande";
    if (actuales.reduce((suma, a) => suma + (a.bytes ?? 0), 0) + archivo.size > MAX_BINARIO_TOTAL) return "totalBinario";
    try {
      return { nombre: archivo.name, texto: "", tipo, bytes: archivo.size, archivo, datos: base64(new Uint8Array(await archivo.arrayBuffer())) };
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

function cerca(texto: string): string {
  let marca = "```";
  while (texto.includes(marca)) marca += "`";
  return marca;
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
