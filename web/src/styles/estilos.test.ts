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

  it("respeta el movimiento reducido del sistema de diseño", () => {
    const tokens = readFileSync(resolve(process.cwd(), "..", "design-system", "tokens.css"), "utf8");
    expect(tokens).toContain("prefers-reduced-motion: reduce");
  });

  it("permite 0 y 1px y las variables", () => {
    const bueno = ".a { margin: 0; border: 1px solid var(--as-color-line); padding: var(--as-space-2) 1px; font-family: var(--as-font-sans); }";
    expect(revisarCss("ok.css", bueno)).toEqual([]);
  });
});
