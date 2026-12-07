import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { PoliticaVisual } from "./PoliticaVisual";

afterEach(cleanup);
const montar = (cuerpo: unknown) => render(<ProveedorIdioma inicial="es">
  <PoliticaVisual projectId="p" enviar={vi.fn(async () => Response.json(cuerpo)) as unknown as typeof fetch} /></ProveedorIdioma>);

it("marca la política vigente, la aprobación del sistema y el estado de cada maqueta", async () => {
  montar({present: true, mode: "system-and-mockups", revision: "4", approval: "approved (2026-12-04)", mockups: [
    {change: "ui-turnos", decision: "yes", approval: "approved (2026-12-07)", verify: "passed"},
    {change: "ui-menu", decision: "yes", approval: "pending"},
    {change: "ci-pr", decision: "no (no UI)"},
  ]});
  const politicas = await screen.findByRole("list", {name: "Políticas posibles"});
  const vigente = within(politicas).getAllByRole("listitem").find(li => li.getAttribute("aria-current") === "true")!;
  expect(within(vigente).getByText("Sistema y maquetas")).toBeDefined();
  expect(screen.getByText("Sistema aprobado")).toBeDefined();
  expect(screen.getByText("Revisión 4")).toBeDefined();
  expect(screen.getByText("Pendiente de aprobación")).toBeDefined();
  expect(screen.getByText("Sin maqueta")).toBeDefined();
  expect(screen.getByText("Verificación: passed")).toBeDefined();
});

it("no se muestra si el proyecto no tiene sistema de diseño", async () => {
  montar({present: false, mockups: []});
  await new Promise(r => setTimeout(r, 30));
  expect(screen.queryByText("Política visual")).toBeNull();
});
