import { describe, expect, it } from "vitest";
import { aplicarEventos, aplicarSalidas } from "./eventosChat";
import type { EventoChat } from "./chatApi";

const ev = (sequence: number, type: string, extra: Partial<EventoChat> = {}): EventoChat => ({sequence, type, ...extra});

describe("aplicarEventos", () => {
  it("reemplaza el delta del bloque y luego lo completa sin duplicar", () => {
    let lista = aplicarEventos([], [ev(1, "assistant.delta", {id: "m#0", text: "Ho"})]);
    lista = aplicarEventos(lista, [ev(2, "assistant.delta", {id: "m#0", text: "Hola"})]);
    expect(lista).toHaveLength(1);
    lista = aplicarEventos(lista, [ev(3, "assistant.completed", {id: "m#0", text: "Hola."})]);
    expect(lista).toHaveLength(1);
    expect(lista[0]).toMatchObject({type: "assistant.completed", text: "Hola."});
    lista = aplicarEventos(lista, [ev(4, "assistant.delta", {id: "m#0", text: "Hol"})]);
    expect(lista[0]!.type).toBe("assistant.completed");
  });
  it("ignora el pensamiento vacío y los resultados", () => {
    expect(aplicarEventos([], [ev(1, "thinking"), ev(2, "tool.result", {id: "t"}), ev(3, "thinking", {text: "mm"})])).toHaveLength(1);
  });
});

describe("aplicarSalidas", () => {
  it("indexa la salida por id de herramienta", () => {
    const salidas = aplicarSalidas({}, [ev(1, "tool.result", {id: "t1", output: "ok"}), ev(2, "tool.used", {id: "t1"})]);
    expect(salidas.t1?.output).toBe("ok");
  });
});
