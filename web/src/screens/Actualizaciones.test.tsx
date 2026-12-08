import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { Actualizaciones } from "./Actualizaciones";

const api = "/api/v1/machine/maintenance";
const fetcher = vi.fn<typeof fetch>();

beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value: function(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value: function(this: HTMLDialogElement) { this.open = false; } },
  });
  fetcher.mockImplementation(async path => {
    if (path === api) return Response.json({ current: "v0.9.3", historyAvailable: true, history: [] });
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

it("keeps verification reachable from the existing updates page", async () => {
  render(<ProveedorIdioma inicial="es"><Actualizaciones /></ProveedorIdioma>);
  expect((await screen.findByRole("link", { name: "Verificar" })).getAttribute("href")).toBe("#/maquina/verificacion");
  expect(fetcher).toHaveBeenCalledTimes(1);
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

it("reviews the skills plan first and applies only the reviewed ID", async () => {
  const operaciones = "/api/v1/machine/operations";
  fetcher.mockImplementation(async (path, init) => {
    if (path === api) return Response.json({ current: "v0.9.3", historyAvailable: true, history: [] });
    if (path === operaciones + "/preview") {
      expect(JSON.parse(String(init?.body))).toEqual({ action: "skills" });
      return Response.json({ id: "revisado", steps: [{ stage: "apply", id: "skills:refresh" }], targets: ["/home/skills/active-delivery"], expiresAt: "2026-12-01T17:06:00Z" });
    }
    if (path === operaciones + "/apply") return Response.json({ status: "applied" });
    return new Response(null, { status: 404 });
  });
  render(<ProveedorIdioma inicial="es"><Actualizaciones /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", { name: "Actualizar skills" }));
  fireEvent.click(await screen.findByRole("button", { name: "Revisar plan" }));
  expect(await screen.findByText("/home/skills/active-delivery")).toBeDefined();
  expect(fetcher.mock.calls.some(([path]) => path === operaciones + "/apply")).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Aplicar plan" }));
  await screen.findByText(/Actualizar skills · Esta máquina/);
  expect(fetcher).toHaveBeenCalledWith(operaciones + "/apply", expect.objectContaining({
    method: "POST", body: JSON.stringify({ id: "revisado" }),
  }));
});
