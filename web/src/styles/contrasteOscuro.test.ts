import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

// Contraste WCAG del tema oscuro. Los tokens que no redefine (barra lateral) salen del tema claro.
const claro = readFileSync(resolve(process.cwd(), "..", "design-system", "tokens.css"), "utf8");
const oscuro = readFileSync(resolve(process.cwd(), "..", "design-system", "tokens-oscuro.css"), "utf8");

function color(nombre: string): string {
  const regla = new RegExp(`--as-color-${nombre}: *(#[0-9a-fA-F]{6})`);
  const m = regla.exec(oscuro) ?? regla.exec(claro);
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

const PARES: readonly [string, string][] = [
  ["text", "surface"], ["text", "bg"], ["text-secondary", "surface"], ["text-secondary", "surface-sunken"],
  ["text-muted", "surface"], ["text-muted", "bg"], ["text-muted", "surface-sunken"],
  ["text-faint", "surface"], ["text-faint", "bg"], ["text-faint", "surface-sunken"],
  ["accent", "surface"], ["accent", "accent-soft"], ["accent-deep", "accent-soft"], ["accent-deep", "accent-line"],
  ["on-accent", "accent"], ["ok", "ok-bg"], ["ok", "ok-bg-soft"], ["warn", "warn-bg"], ["warn", "warn-bg-strong"],
  ["danger", "danger-bg"], ["danger", "danger-bg-strong"], ["info", "info-bg"],
];

describe("contraste del tema oscuro", () => {
  it.each(PARES)("%s sobre %s llega a 4,5:1", (texto, fondo) => {
    expect(contraste(color(texto), color(fondo))).toBeGreaterThanOrEqual(4.5);
  });
  it("el borde de los controles llega a 3:1 sobre las superficies", () => {
    for (const fondo of ["surface", "bg", "surface-sunken"]) {
      expect(contraste(color("control-border"), color(fondo))).toBeGreaterThanOrEqual(3);
    }
  });
});
