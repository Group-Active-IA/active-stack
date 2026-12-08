import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { EntregaProyecto } from "./EntregaProyecto";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function montar(cuerpo: unknown, fichas?: {id: string; title: string; mode?: string}[]) {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json(cuerpo)));
  render(<ProveedorIdioma inicial="es"><EntregaProyecto projectId="p" fichas={fichas} /></ProveedorIdioma>);
}

it("muestra el avance real de cada cambio de OpenSpec y cuándo está listo para archivar", async () => {
  montar({openspec: "available", handoffs: [], changes: [
    {name: "ui-turnos", completedTasks: 3, totalTasks: 7, status: "in-progress", planningComplete: true},
    {name: "ui-menu", completedTasks: 4, totalTasks: 4, status: "complete", planningComplete: true},
  ]});
  const lista = await screen.findByRole("list", {name: "Cambios de OpenSpec"});
  expect(within(lista).getByText(/Aplicar · 3 de 7 tareas/)).toBeDefined();
  expect(within(lista).getByText(/listo para archivar/)).toBeDefined();
  expect(within(lista).getByText("ui-turnos")).toBeDefined();
});

it("sin modo elegido lo dice, y con ODD muestra el traspaso real si existe", async () => {
  montar({openspec: "missing", changes: [], handoffs: [{id: "UI-13", modified: "2026-12-07T10:00:00Z"}]},
    [{id: "UI-12", title: "Turnos"}, {id: "UI-13", title: "Cálculo", mode: "ODD"}, {id: "UI-14", title: "Sin traspaso", mode: "ODD"}]);
  expect(await screen.findByText("Falta elegir modo")).toBeDefined();
  expect(screen.getByText(/knowledge-base\/entrega\/UI-13\.md/)).toBeDefined();
  expect(screen.getAllByText(/Todavía no tiene traspaso/)).toHaveLength(1);
  expect(screen.getByText(/no usa OpenSpec/)).toBeDefined();
});

it("avisa cuando no se pudo leer OpenSpec en lugar de inventar cambios", async () => {
  montar({openspec: "unavailable", changes: [], handoffs: []});
  expect(await screen.findByText(/No se pudo leer OpenSpec/)).toBeDefined();
});
