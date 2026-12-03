import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { UsoAgentes } from "./UsoAgentes";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("shows the quota provider's diagnostic and clears it after a successful retry", async () => {
  vi.stubGlobal("fetch", vi.fn()
    .mockResolvedValueOnce(Response.json({sessions: [], quotaProviders: [{id: "codex", name: "Codex"}]}))
    .mockResolvedValueOnce(Response.json([]))
    .mockResolvedValueOnce(Response.json({available: false, reason: "quota_subscription"}))
    .mockResolvedValueOnce(Response.json({primary: {remainingPercent: 75}, secondary: null})));
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: "Consultar cupo"}));
  expect((await screen.findByRole("alert")).textContent).toContain("Iniciá sesión en la CLI del agente");
  fireEvent.click(screen.getByRole("button", {name: "Consultar cupo"}));
  expect(await screen.findByText("75%")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("requiere elegir explícitamente el proyecto que se usará para preparar evidencia", async () => {
  sessionStorage.setItem("active-stack.current-project", "anterior");
  try {
    vi.stubGlobal("fetch", vi.fn()
      .mockResolvedValueOnce(Response.json({sessions: [], quotaProviders: []}))
      .mockResolvedValueOnce(Response.json([{id: "actual", name: "Nuevo", path: "/proyectos/nuevo"}])));
    render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
    const proyecto = await screen.findByLabelText("Proyecto") as HTMLSelectElement;
    expect(proyecto.value).toBe("");
    expect(screen.queryByLabelText("PR fusionado")).toBeNull();
    fireEvent.change(proyecto, {target: {value: "actual"}});
    expect(screen.getByLabelText("PR fusionado")).toBeDefined();
    expect(screen.getByText("/proyectos/nuevo", {exact: true})).toBeDefined();
    fireEvent.change(proyecto, {target: {value: ""}});
    expect(screen.queryByLabelText("PR fusionado")).toBeNull();
  } finally {
    sessionStorage.removeItem("active-stack.current-project");
  }
});
