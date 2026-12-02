import remarkGfm from "remark-gfm";
import remarkParse from "remark-parse";
import { unified } from "unified";

interface Nodo {
  type: string;
  checked?: boolean | null;
  children?: readonly Nodo[];
}

const parser = unified().use(remarkParse).use(remarkGfm);

export function progresoMarkdown(markdown: string) {
  const faltan: Nodo[] = [parser.parse(markdown)];
  let total = 0;
  let completos = 0;
  while (faltan.length) {
    const nodo = faltan.pop()!;
    if (nodo.type === "listItem" && typeof nodo.checked === "boolean") {
      total++;
      if (nodo.checked) completos++;
    }
    if (nodo.children) {
      for (const hijo of nodo.children) faltan.push(hijo);
    }
  }
  return { total, completos };
}

export type DestinoDocumento =
  | { tipo: "web"; url: string }
  | { tipo: "documento"; ruta: string };

export function destinoMarkdown(
  href: string,
  actual: string,
  documentos: ReadonlySet<string>,
): DestinoDocumento | undefined {
  if (/^https?:\/\//i.test(href)) {
    try {
      const destino = new URL(href);
      if (!destino.username && !destino.password) return { tipo: "web", url: destino.href };
    } catch { /* Invalid URL remains inert. */ }
    return;
  }
  // Browser protocols and root-relative URLs are never followed from a project document.
  if (!href || href.startsWith("/") || /[:\\]/.test(href)) return;
  const relativa = href.split(/[?#]/, 1)[0];
  if (!relativa) return;
  try {
    const componentes = actual.split("/").slice(0, -1);
    for (const parte of relativa.split("/")) {
      const segmento = decodeURIComponent(parte);
      if (segmento.includes("/") || segmento.includes("\\") || segmento.includes(":")) return;
      if (!segmento || segmento === ".") continue;
      if (segmento === "..") {
        if (!componentes.length) return;
        componentes.pop();
      } else {
        componentes.push(segmento);
      }
    }
    const ruta = componentes.join("/");
    if (documentos.has(ruta)) return { tipo: "documento", ruta };
  } catch { /* Invalid escapes remain inert. */ }
}
