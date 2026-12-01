import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { OperacionesMaquina } from "./OperacionesMaquina";

const root = "/api/v1/machine/operations";
const normal = {
  schemaVersion: 1, agents: [], dependencies: [], backups: [], backupsAvailable: true,
};
const options = {
  agents: [{ id: "claude", name: "Claude Code", configured: false, permissionTiers: true, components: [] }],
};
const plan = {
  id: "server-plan",
  steps: [{ id: "snapshot", stage: "prepare" }, { id: "permissions", stage: "apply" }],
  targets: ["/fixture/settings.json"],
};
const fetcher = vi.fn<typeof fetch>();

beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value: function(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value: function(this: HTMLDialogElement) { this.open = false; } },
  });
  fetcher.mockImplementation(async (path) => {
    if (path === root + "?lang=es") return Response.json(options);
    if (path === "/api/v1/machine") return Response.json(normal);
    if (path === root + "/preview") return Response.json(plan);
    if (path === root + "/cancel") return new Response(null, { status: 204 });
    if (path === root + "/apply") return Response.json({ status: "applied" });
    return new Response(null, { status: 404 });
  });
  vi.stubGlobal("fetch", fetcher);
});

afterEach(() => {
  cleanup();
  fetcher.mockReset();
  vi.unstubAllGlobals();
});

async function preview() {
  render(<ProveedorIdioma inicial="es"><OperacionesMaquina /></ProveedorIdioma>);
  fireEvent.change(await screen.findByLabelText("Acción"), { target: { value: "permissions" } });
  fireEvent.click(screen.getByRole("button", { name: "Revisar plan" }));
  expect(await screen.findByRole("dialog")).toBeDefined();
  expect(screen.getByText("/fixture/settings.json")).toBeDefined();
  expect(fetcher.mock.calls.some(([path]) => path === root + "/apply")).toBe(false);
}

it("cancels a reviewed plan without invoking apply", async () => {
  await preview();
  fireEvent.click(screen.getByRole("button", { name: "Cancelar" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(fetcher).toHaveBeenCalledWith(root + "/cancel", expect.objectContaining({ body: JSON.stringify({ id: plan.id }) }));
  expect(fetcher.mock.calls.some(([path]) => path === root + "/apply")).toBe(false);
});

it("confirms only the plan identifier and reports the result", async () => {
  await preview();
  fireEvent.click(screen.getByRole("button", { name: "Aplicar plan" }));
  expect(await screen.findByText("Operación completada.")).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith(root + "/apply", expect.objectContaining({ body: JSON.stringify({ id: plan.id }) }));
});
