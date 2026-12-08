// Adjuntar archivos al mensaje. El contenido va dentro del texto del mensaje, así
// que viaja al proveedor del agente: la interfaz lo avisa antes de enviar.
export const MAX_ARCHIVOS = 5;
export const MAX_POR_ARCHIVO = 24 << 10;
export const MAX_TOTAL = 48 << 10;

export interface Adjunto { nombre: string; texto: string }
export type MotivoRechazo = "sensible" | "binario" | "grande" | "total" | "cantidad" | "ilegible";

const SENSIBLE = /(^|[\/])(\.env(\..*)?|id_(rsa|dsa|ecdsa|ed25519)|.*\.(pem|key|p12|pfx|keystore|jks)|\.npmrc|\.netrc|credentials(\.json)?|secrets?(\.\w+)?)$/i;

export function esSensible(nombre: string): boolean { return SENSIBLE.test(nombre); }

/** Lee un archivo como texto, o dice por qué no se puede adjuntar. */
export async function leerAdjunto(archivo: File, actuales: Adjunto[]): Promise<Adjunto | MotivoRechazo> {
  if (actuales.length >= MAX_ARCHIVOS) return "cantidad";
  if (esSensible(archivo.name)) return "sensible";
  if (archivo.size > MAX_POR_ARCHIVO) return "grande";
  const usado = actuales.reduce((suma, a) => suma + new TextEncoder().encode(a.texto).length, 0);
  if (usado + archivo.size > MAX_TOTAL) return "total";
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
export function conAdjuntos(mensaje: string, adjuntos: Adjunto[]): string {
  if (!adjuntos.length) return mensaje;
  const bloques = adjuntos.map(a => {
    const marca = cerca(a.texto);
    return `[Archivo adjunto: ${a.nombre}]\n${marca}\n${a.texto}\n${marca}`;
  });
  return `${mensaje}\n\n${bloques.join("\n\n")}`;
}
