import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

// Contraste WCAG 2.2 de los pares de color del sistema de diseño. Fija lo que pidió la
// revisión de Juan Cruz (text-faint) y evita que un cambio de token lo rompa sin avisar.
const tokens = readFileSync(resolve(process.cwd(), "..", "design-system", "tokens.css"), "utf8");

function color(nombre: string): string {
  const m = new RegExp(`--as-color-${nombre}:\\s*(#[0-9a-fA-F]{6})`).exec(tokens);
  if (!m?.[1]) throw new Error(`falta el token --as-color-${nombre}`);
  return m[1];
}

function luminancia(hex: string): number {
  const canal = (i: number) => {
    const c = parseInt(hex.slice(1 + i * 2, 3 + i * 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * canal(0) + 0.7152 * canal(1) + 0.0722 * canal(2);
}

function contraste(a: string, b: string): number {
  const [x, y] = [luminancia(a), luminancia(b)].sort((p, q) => q - p);
  return (x! + 0.05) / (y! + 0.05);
}

const PARES: readonly [texto: string, fondo: string][] = [
  ["text", "surface"], ["text", "bg"],
  ["text-secondary", "surface"], ["text-secondary", "surface-sunken"],
  ["text-muted", "surface"], ["text-muted", "bg"], ["text-muted", "surface-sunken"],
  ["text-faint", "surface"], ["text-faint", "bg"], ["text-faint", "surface-sunken"],
  ["accent", "surface"], ["accent", "accent-soft"], ["accent-deep", "accent-soft"],
  ["accent-deep", "accent-line"], ["on-accent", "accent"], ["on-accent", "accent-deep"],
  ["side-text", "side-bg"], ["side-muted", "side-bg"], ["side-text", "side-selected"], ["side-text", "side-raised"],
  ["side-strong", "side-bg"], ["side-strong", "side-selected"], ["side-strong", "side-raised"],
  ["ok", "ok-bg"], ["ok", "ok-bg-soft"], ["warn", "warn-bg"], ["warn", "warn-bg-strong"],
  ["danger", "danger-bg"], ["danger", "danger-bg-strong"], ["info", "info-bg"],
];

describe("contraste de los tokens (texto normal, mínimo 4,5:1)", () => {
  for (const [t, f] of PARES) {
    it(`${t} sobre ${f}`, () => {
      expect(contraste(color(t), color(f))).toBeGreaterThanOrEqual(4.5);
    });
  }

  it.each(["surface", "bg", "surface-sunken", "side-bg"])("el anillo de foco contrasta al menos 3:1 sobre %s", fondo => {
    expect(contraste(color("accent-bright"), color(fondo))).toBeGreaterThanOrEqual(3);
  });

  it.each(["surface", "bg", "surface-sunken", "surface-subtle", "side-bg"])("el borde de control contrasta al menos 3:1 sobre %s", fondo => {
    expect(contraste(color("control-border"), color(fondo))).toBeGreaterThanOrEqual(3);
  });

  it.each([
    ["side-strong", "side-selected"],
    ["accent", "surface"],
    ["accent", "surface-sunken"],
  ])("el indicador de selección %s contrasta al menos 3:1 sobre %s", (indicador, fondo) => {
    expect(contraste(color(indicador), color(fondo))).toBeGreaterThanOrEqual(3);
  });
});
