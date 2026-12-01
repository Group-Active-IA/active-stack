import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { Actualizaciones } from "./Actualizaciones";

const api = "/api/v1/machine/maintenance";
const informe = { schemaVersion: 1, checks: [{ id: "catalog", status: "passed" }] };
const fetcher = vi.fn<typeof fetch>();

beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value: function(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value: function(this: HTMLDialogElement) { this.open = false; } },
  });
  fetcher.mockImplementation(async path => {
    if (path === api) return Response.json({ current: "v0.9.3", historyAvailable: true, history: [] });
    if (path === api + "/verify") return Response.json(informe);
    if (path === api + "/check") return Response.json({ id: "checked", version: "v0.10.0", expiresAt: "2026-12-01T17:06:00Z" });
    if (path === api + "/apply") return Response.json({ status: "restarting" });
    return new Response(null, { status: 404 });
  });
  vi.stubGlobal("fetch", fetcher);
});

afterEach(() => {
  cleanup();
  fetcher.mockReset();
  vi.unstubAllGlobals();
});

it("shows the actual JSON and never posts while verifying", async () => {
  render(<ProveedorIdioma inicial="es"><Actualizaciones /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", { name: "Verificar" }));
  expect(await screen.findByText("Correcto")).toBeDefined();
  expect(screen.getByText(JSON.stringify(informe, null, 2), { normalizer: value => value })).toBeDefined();
  expect(fetcher.mock.calls.every(([, init]) => !init?.method || init.method === "GET")).toBe(true);
});

it("waits for confirmation and sends only the reviewed ID", async () => {
  render(<ProveedorIdioma inicial="es"><Actualizaciones /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", { name: "Buscar actualizaciones" }));
  fireEvent.click(await screen.findByRole("button", { name: /Revisar actualización/ }));
  expect(screen.getByRole("dialog")).toBeDefined();
  expect(screen.getByText("v0.9.3 → v0.10.0")).toBeDefined();
  expect(fetcher.mock.calls.some(([path]) => path === api + "/apply")).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Confirmar actualización" }));
  expect(await screen.findByText(/El panel se está reiniciando/)).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith(api + "/apply", expect.objectContaining({
    method: "POST", body: JSON.stringify({ id: "checked" }),
  }));
});
