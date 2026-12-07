import { describe, expect, it } from "vitest";
import { resumirActividad } from "./useActividadProyecto";

describe("resumirActividad", () => {
  it("cuenta lo que trabaja y lo que espera, e ignora lo cerrado y lo quieto", () => {
    expect(resumirActividad([
      {running: true, activity: "working"}, {running: true, activity: "blocked"}, {running: true, activity: "blocked"},
      {running: true, activity: "idle"}, {running: false, activity: "working"}, {running: true},
    ])).toEqual({trabajando: 1, esperando: 2});
    expect(resumirActividad([])).toEqual({trabajando: 0, esperando: 0});
  });
});
