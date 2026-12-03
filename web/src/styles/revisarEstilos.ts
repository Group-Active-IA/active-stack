import { consultaBreakpoint } from "./breakpoints.ts";

// Las dimensiones compartidas salen del sistema de diseño. Las particulares
// de una pantalla se nombran como propiedades personalizadas cerca de su uso.

export interface Infraccion {
  archivo: string;
  linea: number;
  propiedad: string;
  motivo: string;
}

const PROPIEDADES_DE_MEDIDA = /^(padding|margin|gap|row-gap|column-gap|border-radius|border-(top|bottom)-(left|right)-radius)(-[a-z]+)?$/;
const PROPIEDADES_DE_TAMANO = /^(?:(?:min-|max-)?(?:width|height|inline-size|block-size)|font-size|letter-spacing)$/;
const COLOR_HEX = /#[0-9a-fA-F]{3,8}\b/;
const COLOR_FUNCION = /\b(rgb|rgba|hsl|hsla|hwb|lab|lch|oklab|oklch|color)\(/;
const MEDIDA_LITERAL = /(?<![\w.-])(\d*\.?\d+)(px|rem|em)\b/g;

function quitarComentarios(texto: string): string {
  // Conserva los saltos de línea para no perder los números de línea.
  return texto.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, " "));
}

// Las reglas @font-face declaran las fuentes empaquetadas y por fuerza llevan el nombre
// literal de la familia; es el único lugar donde se permite (styles/fuentes.css).
function quitarFontFace(texto: string): string {
  return texto.replace(/@font-face\s*\{[^}]*\}/g, (c) => c.replace(/[^\n]/g, " "));
}

export function revisarCss(archivo: string, texto: string): Infraccion[] {
  const limpio = quitarFontFace(quitarComentarios(texto));
  const infracciones: Infraccion[] = [];
  const declaraciones = limpio.replace(/@media\s*([^{}]+)\{/g, (consulta, condicion: string, indice: number) => {
    const valor = condicion.trim();
    if (/(?:\b(?:width|height)\b|--as-)/.test(valor) && !consultaBreakpoint(valor)) {
      const linea = limpio.slice(0, indice).split("\n").length;
      infracciones.push({ archivo, linea, propiedad: "@media", motivo: "usar un breakpoint de styles/breakpoints.ts" });
    }
    return consulta.replace(/[^\n{]/g, " ");
  });
  const declaracion = /([a-zA-Z-]+)\s*:\s*([^;{}]+)/g;
  for (let m = declaracion.exec(declaraciones); m !== null; m = declaracion.exec(declaraciones)) {
    const propiedad = (m[1] ?? "").toLowerCase();
    const valor = (m[2] ?? "").trim();
    const linea = limpio.slice(0, m.index).split("\n").length;
    const marcar = (motivo: string) => infracciones.push({ archivo, linea, propiedad, motivo });

    if (COLOR_HEX.test(valor) || COLOR_FUNCION.test(valor)) marcar("color literal: usar una variable --as-color-*");
    const heredada = /^(inherit|initial|unset|revert)$/.test(valor);
    if ((propiedad === "font-family" || propiedad === "font") && !heredada && !valor.includes("var(--as-font")) {
      marcar("fuente literal: usar var(--as-font-*)");
    }
    if (PROPIEDADES_DE_MEDIDA.test(propiedad) || PROPIEDADES_DE_TAMANO.test(propiedad)) {
      for (const medida of valor.matchAll(MEDIDA_LITERAL)) {
        const numero = Number(medida[1]);
        const unidad = medida[2];
        if (numero === 0 || (numero === 1 && unidad === "px")) continue;
        marcar(`medida literal ${medida[0]}: usar un token o una dimensión local con nombre`);
      }
    }
    if (propiedad === "font-weight" && /^\d/.test(valor)) marcar("peso literal: usar var(--as-weight-*)");
  }
  return infracciones;
}
