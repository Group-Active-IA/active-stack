import DOMPurify from "dompurify";
import type { Config } from "dompurify";

const limites = { fuente: 12_000, lineas: 200, svg: 1_000_000 };
const configuración: Config = {
  ALLOWED_TAGS: [
    "svg", "g", "defs", "marker", "rect", "circle", "ellipse", "polygon", "polyline",
    "line", "path", "text", "tspan", "title", "desc",
  ],
  ALLOWED_ATTR: [
    "id", "class", "xmlns", "viewBox", "width", "height", "x", "y", "x1", "y1", "x2", "y2",
    "cx", "cy", "rx", "ry", "r", "d", "points", "transform", "fill", "stroke", "stroke-width",
    "stroke-linecap", "stroke-linejoin", "stroke-dasharray", "fill-opacity", "stroke-opacity",
    "marker-start", "marker-end", "marker-mid", "markerWidth", "markerHeight", "markerUnits", "refX", "refY",
    "orient", "text-anchor", "dominant-baseline", "dy", "dx", "font-size", "font-weight", "opacity",
  ],
  ALLOW_DATA_ATTR: false,
  ALLOW_ARIA_ATTR: false,
};
const pintura = /^(?:#[0-9a-f]{3,8}|[a-z]+)$/i;
const referencia = /^url\(#([a-z0-9_-]+)\)$/i;
const cabeceraDiagrama = /^(?:flowchart|graph|sequenceDiagram|stateDiagram(?:-v2)?|gitGraph)(?:\s|$)/i;

// Preserve strictly local markers and presentation attributes in generated SVG.
export function svgProyecto(svg: string, id: string): SVGSVGElement | null {
  if (svg.length > limites.svg) return null;
  const clean = DOMPurify.sanitize(svg, { ...configuración, RETURN_DOM_FRAGMENT: true });
  const root = clean.querySelector<SVGSVGElement>("svg");
  if (!root || root.namespaceURI !== "http://www.w3.org/2000/svg" || !root.getAttribute("viewBox")) return null;
  const ids = new Map<string, string>();
  for (const item of root.querySelectorAll("[id]")) {
    const previo = item.getAttribute("id")!;
    if (/^[a-z0-9_-]+$/i.test(previo) && !ids.has(previo)) {
      const nuevo = id + "-" + previo;
      ids.set(previo, nuevo);
      item.setAttribute("id", nuevo);
    } else {
      item.removeAttribute("id");
    }
  }
  for (const item of root.querySelectorAll("*")) {
    for (const atributo of ["marker-start", "marker-mid", "marker-end"]) {
      const original = item.getAttribute(atributo);
      if (!original) continue;
      const coincidencia = referencia.exec(original);
      const nuevo = coincidencia && ids.get(coincidencia[1]);
      if (nuevo) item.setAttribute(atributo, `url(#${nuevo})`);
      else item.removeAttribute(atributo);
    }
    for (const atributo of ["fill", "stroke"]) {
      const original = item.getAttribute(atributo);
      if (original && !pintura.test(original)) item.removeAttribute(atributo);
    }
  }
  root.removeAttribute("id");
  root.removeAttribute("fill");
  root.removeAttribute("stroke");
  return root;
}

export async function renderizarDiagrama(fuente: string, id: string): Promise<SVGSVGElement | null> {
  const lineas = fuente.split("\n");
  if (fuente.length > limites.fuente || lineas.length > limites.lineas) return null;
  const cabecera = lineas.map(linea => linea.trim()).find(linea => linea && !linea.startsWith("%%"));
  if (!cabecera || !cabeceraDiagrama.test(cabecera)) return null;
  try {
    const { render } = await import("@dskripchenko/diagrams");
    return svgProyecto(render(fuente, { syntax: "mermaid" }).svg, id);
  } catch {
    return null;
  }
}
