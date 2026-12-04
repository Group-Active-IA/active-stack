import { describe, expect, it } from "vitest";
import { COLUMNAS, fusionar, leerEstado, mover, redimensionar, type Celda, type EstadoGrilla } from "./layout";

const base: Celda[] = [
  { i: "a", x: 0, y: 0, w: 8, h: 10, minW: 4, minH: 5 },
  { i: "b", x: 8, y: 0, w: 4, h: 10, minW: 3 },
];
const porDefecto: EstadoGrilla = { layout: base, ocultos: [] };

describe("layout de bloques", () => {
  it("mueve sin salirse de las columnas ni subir de la fila 0", () => {
    expect(mover(base, "b", 5, 0).find(c => c.i === "b")?.x).toBe(COLUMNAS - 4);
    expect(mover(base, "a", -3, -4).find(c => c.i === "a")).toMatchObject({ x: 0, y: 0 });
    expect(mover(base, "a", 0, 2).find(c => c.i === "a")?.y).toBe(2);
  });

  it("redimensiona respetando mínimos y el borde derecho", () => {
    expect(redimensionar(base, "a", -9, 0).find(c => c.i === "a")?.w).toBe(4);
    expect(redimensionar(base, "b", 9, 0).find(c => c.i === "b")?.w).toBe(4);
    expect(redimensionar(base, "a", 0, -20).find(c => c.i === "a")?.h).toBe(5);
  });

  it("fusiona solo las celdas informadas y conserva las ocultas", () => {
    const resultado = fusionar(base, [{ i: "a", x: 0, y: 3, w: 6, h: 10 }]);
    expect(resultado.find(c => c.i === "a")).toMatchObject({ y: 3, w: 6, minW: 4 });
    expect(resultado.find(c => c.i === "b")).toEqual(base[1]);
  });

  it("recupera lo guardado y vuelve al diseño por defecto si no coincide o está dañado", () => {
    const guardado = JSON.stringify({ layout: [{ i: "a", x: 0, y: 0, w: 6, h: 8 }, { i: "b", x: 6, y: 0, w: 6, h: 8 }], ocultos: ["b", "zzz"] });
    const estado = leerEstado(guardado, ["a", "b"], porDefecto);
    expect(estado.ocultos).toEqual(["b"]);
    expect(estado.layout[0]).toMatchObject({ w: 6, minW: 4 });
    expect(leerEstado(guardado, ["a", "c"], porDefecto)).toBe(porDefecto);
    expect(leerEstado("{no es json", ["a", "b"], porDefecto)).toBe(porDefecto);
    expect(leerEstado(null, ["a", "b"], porDefecto)).toBe(porDefecto);
    expect(leerEstado(JSON.stringify({ layout: [{ i: "a", x: 9, y: 0, w: 8, h: 1 }, { i: "b", x: 0, y: 0, w: 1, h: 1 }] }), ["a", "b"], porDefecto)).toBe(porDefecto);
  });
});
