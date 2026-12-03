import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { VerificacionMaquina } from "./VerificacionMaquina";

const ruta = "/api/v1/machine/maintenance/verify";
const informe = { schemaVersion: 1, checks: [
  { id: "catalog", status: "passed" },
  { id: "configuration", status: "skipped" },
] };

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("verifies on demand, renders the actual JSON and explains skipped configuration", async () => {
  const fetcher = vi.fn().mockResolvedValue(Response.json(informe));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><VerificacionMaquina /></ProveedorIdioma>);

  expect(fetcher).not.toHaveBeenCalled();
  const verificar = screen.getByRole("button", { name: "Verificar" });
  fireEvent.click(verificar);
  expect(screen.getByRole("status", { name: "Verificando la instalación" })).toBeDefined();
  expect(verificar.getAttribute("aria-busy")).toBe("true");
  fireEvent.click(verificar);
  expect(await screen.findByText("Correcto")).toBeDefined();
  expect(screen.getByText("No hay agentes en el registro de instalación de Active Stack.")).toBeDefined();
  expect(screen.getByText(JSON.stringify(informe, null, 2), { normalizer: value => value })).toBeDefined();
  expect(fetcher).toHaveBeenCalledTimes(1);
  expect(fetcher).toHaveBeenCalledWith(ruta, expect.objectContaining({ credentials: "same-origin" }));
  expect(fetcher.mock.calls[0][1].method ?? "GET").toBe("GET");
});

it("distinguishes an operation in progress from an unavailable source and can retry", async () => {
  const fetcher = vi.fn()
    .mockResolvedValueOnce(new Response(null, { status: 409 }))
    .mockResolvedValueOnce(new Response(null, { status: 503 }))
    .mockResolvedValueOnce(Response.json(informe));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><VerificacionMaquina /></ProveedorIdioma>);

  const verificar = screen.getByRole("button", { name: "Verificar" });
  fireEvent.click(verificar);
  expect(await screen.findByText("Hay una operación en curso. Volvé a intentar cuando termine.")).toBeDefined();
  fireEvent.click(verificar);
  expect(await screen.findByText(/Los datos de instalación no están disponibles/)).toBeDefined();
  fireEvent.click(verificar);
  expect(await screen.findByText("Correcto")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("handles an invalid report without displaying stale checks", async () => {
  const fetcher = vi.fn()
    .mockResolvedValueOnce(Response.json(informe))
    .mockResolvedValueOnce(Response.json({ schemaVersion: 1, checks: [null] }));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><VerificacionMaquina /></ProveedorIdioma>);

  const verificar = screen.getByRole("button", { name: "Verificar" });
  fireEvent.click(verificar);
  expect(await screen.findByText("Correcto")).toBeDefined();
  fireEvent.click(verificar);
  expect(await screen.findByRole("alert")).toBeDefined();
  expect(screen.queryByText("Correcto")).toBeNull();
});
