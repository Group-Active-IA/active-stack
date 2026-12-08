import { afterEach, describe, expect, it } from "vitest";
import { mostrarChat, observar, reiniciarAvisos, useAvisos } from "./avisos";
import { renderHook } from "@testing-library/react";

afterEach(reiniciarAvisos);

const sinLeer = () => [...renderHook(() => useAvisos()).result.current.sinLeer.keys()];
const chat = (id: string, activity: string, turns = 0) => ({id, running: true, activity, turns});

describe("avisos de chats", () => {
  it("avisa cuando termina un chat que no se está mirando, aunque el turno haya sido corto", () => {
    expect(observar("p", [chat("a", "idle", 0)])).toBe(false);
    expect(observar("p", [chat("a", "idle", 1)])).toBe(true);
    expect(sinLeer()).toEqual(["a"]);
    mostrarChat("a");
    expect(sinLeer()).toEqual([]);
  });

  it("no avisa del chat que está en pantalla", () => {
    mostrarChat("a");
    observar("p", [chat("a", "working")]);
    expect(observar("p", [chat("a", "idle", 1)])).toBe(false);
  });

  it("avisa cuando el agente se queda esperando una decisión, una sola vez", () => {
    observar("p", [chat("a", "working")]);
    expect(observar("p", [chat("a", "blocked")])).toBe(true);
    expect(observar("p", [chat("a", "blocked")])).toBe(false);
  });

  it("quita la marca de un chat que se cerró", () => {
    observar("p", [chat("a", "working")]);
    observar("p", [chat("a", "idle", 1)]);
    observar("p", []);
    expect(sinLeer()).toEqual([]);
  });
});
