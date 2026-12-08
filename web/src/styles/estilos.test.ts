import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { revisarCss } from "./revisarEstilos";

// npm test corre desde web/, así que src/ cuelga del directorio de trabajo.
const RAIZ_SRC = resolve(process.cwd(), "src");

function csss(dir: string): string[] {
  return readdirSync(dir).flatMap((nombre) => {
    const ruta = join(dir, nombre);
    if (statSync(ruta).isDirectory()) return csss(ruta);
    return ruta.endsWith(".css") ? [ruta] : [];
  });
}

describe("estilos de la interfaz", () => {
  it("ningún CSS de web/src trae colores, fuentes o medidas sueltas", () => {
    const archivos = csss(RAIZ_SRC);
    expect(archivos.length).toBeGreaterThan(0);
    const infracciones = archivos.flatMap((a) => revisarCss(relative(RAIZ_SRC, a), readFileSync(a, "utf8")));
    expect(infracciones).toEqual([]);
  });

  it("importa los tokens del sistema de diseño", () => {
    const global = readFileSync(join(RAIZ_SRC, "styles", "global.css"), "utf8");
    expect(global).toContain("design-system/tokens.css");
  });

  it("falla y nombra el archivo cuando hay un valor suelto", () => {
    const malo = readFileSync(join(RAIZ_SRC, "styles", "__fixtures__", "invalido.css.txt"), "utf8");
    const infracciones = revisarCss("styles/__fixtures__/invalido.css.txt", malo);
    const motivos = infracciones.map((i) => i.motivo).join("\n");
    expect(infracciones.every((i) => i.archivo === "styles/__fixtures__/invalido.css.txt")).toBe(true);
    expect(motivos).toContain("color literal");
    expect(motivos).toContain("fuente literal");
    expect(motivos).toContain("medida literal 12px");
    expect(motivos).toContain("medida literal 0.5rem");
  });

  it("permite font heredada y las fuentes empaquetadas en @font-face", () => {
    const css = '@font-face { font-family: "Inter"; src: url("./x.woff2"); } .a { font: inherit; }';
    expect(revisarCss("fuentes.css", css)).toEqual([]);
  });

  it("exige los nombres de breakpoints y permite consultas de preferencias", () => {
    const css = `@media (max-width: 800px) { .a { min-height: 0; } }
      @media (--as-inventado) { .a { min-width: 0; } }
      @media (--as-movil) { .a { min-height: 0; } }
      @media (prefers-reduced-motion: reduce) { .a { animation: none; } }`;
    expect(revisarCss("respuestas.css", css).map(i => [i.propiedad, i.linea])).toEqual([["@media", 1], ["@media", 2]]);
  });

  it("marca dimensiones, cuerpos, espaciado entre letras y pesos sin nombre", () => {
    const css = ".a { width: min(100%, 20rem); min-block-size: 44px; font-size: 1rem; letter-spacing: .06em; font-weight: 600; }";
    expect(revisarCss("geometria.css", css).map(i => i.propiedad)).toEqual([
      "width", "min-block-size", "font-size", "letter-spacing", "font-weight",
    ]);
  });

  it("respeta el movimiento reducido del sistema de diseño", () => {
    const tokens = readFileSync(resolve(process.cwd(), "..", "design-system", "tokens.css"), "utf8");
    expect(tokens).toContain("prefers-reduced-motion: reduce");
  });

  it("permite 0 y 1px y las variables", () => {
    const bueno = ".a { margin: 0; border: 1px solid var(--as-color-line); padding: var(--as-space-2) 1px; font-family: var(--as-font-sans); }";
    expect(revisarCss("ok.css", bueno)).toEqual([]);
  });
});

it("lo marcado como hidden no se muestra aunque su clase fije otro display", () => {
  const global = readFileSync(join(RAIZ_SRC, "styles", "global.css"), "utf8");
  expect(global).toMatch(/\[hidden\]\s*\{\s*display:\s*none\s*!important;?\s*\}/);
});
