import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { OperacionesMaquina } from "./OperacionesMaquina";
import { Maquina } from "./Maquina";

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

it("keeps the second row selected when reviewing a reinstall", async () => {
  fetcher.mockImplementation(async path => {
    if (path === root + "?lang=es") return Response.json({ agents: [...options.agents,
      { id: "codex", name: "Codex", configured: true, permissionTiers: true, components: [] },
    ] });
    if (path === "/api/v1/machine") return Response.json({ ...normal, agents: [
      { id: "claude", name: "Claude Code", installed: true, session: "started", configuration: "unmanaged" },
      { id: "codex", name: "Codex", installed: false, session: "unknown", configuration: "managed" },
    ] });
    if (path === root + "/preview") return Response.json({ ...plan, mode: "full" });
    return new Response(null, { status: 404 });
  });
  render(<ProveedorIdioma inicial="es"><Maquina /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", { name: "Reinstalar Codex" }));
  fireEvent.click(await screen.findByRole("button", { name: "Revisar plan" }));
  expect((await screen.findByRole("dialog")).textContent).toContain("Codex");
  expect(fetcher).toHaveBeenCalledWith(root + "/preview", expect.objectContaining({
    body: JSON.stringify({ action: "reinstall", agent: "codex" }),
  }));
  expect(document.activeElement).toBe(screen.getByRole("button", { name: "Cancelar" }));
  fetcher.mockImplementationOnce(async () => new Response(null, { status: 204 }));
  fireEvent(screen.getByRole("dialog"), new Event("cancel", { cancelable: true }));
  await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "Reinstalar Codex" })));
});

it("keeps backup creation explicit and reconciles a lost apply response without repeating it", async () => {
  fetcher.mockImplementation(async path => {
    if (path === root + "?lang=es") return Response.json(options);
    if (path === "/api/v1/machine") return Response.json(normal);
    if (path === root + "/preview") return Response.json(plan);
    if (path === root + "/apply") throw new Error("connection closed");
    if (path === root + "/result?id=server-plan") return Response.json({ status: "applied", backupId: "manual-1" });
    return new Response(null, { status: 404 });
  });
  render(<ProveedorIdioma inicial="es"><Maquina mostrarBackups /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", { name: "Crear backup ahora" }));
  const agent = await screen.findByLabelText<HTMLSelectElement>("Agente");
  expect(agent.value).toBe("");
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Revisar plan" }).disabled).toBe(true);
  fireEvent.change(agent, { target: { value: "claude" } });
  fireEvent.click(screen.getByRole("button", { name: "Revisar plan" }));
  fireEvent.click(await screen.findByRole("button", { name: "Aplicar plan" }));
  expect(await screen.findByText("manual-1")).toBeDefined();
  expect(fetcher.mock.calls.filter(([path]) => path === root + "/apply")).toHaveLength(1);
});

it("renames only the selected manual backup and preserves its identity", async () => {
  let name = "Copia manual";
  fetcher.mockImplementation(async path => {
    if (path === root + "?lang=es") return Response.json(options);
    if (path === "/api/v1/machine") return Response.json({ ...normal, backups: [
      { id: "uninstall", createdAt: "2026-12-02T12:00:00Z", fileCount: 2, renameAvailable: false },
      { id: "manual-1", description: name, createdAt: "2026-12-03T12:00:00Z", fileCount: 3, renameAvailable: true },
    ] });
    if (path === root + "/preview") return Response.json({ ...plan, previousName: name, name: "Antes del cambio" });
    if (path === root + "/apply") {
      name = "Antes del cambio";
      return Response.json({ status: "applied", backupId: "manual-1" });
    }
    return new Response(null, { status: 404 });
  });
  render(<ProveedorIdioma inicial="es"><Maquina mostrarBackups /></ProveedorIdioma>);
  expect(await screen.findByText("Nombre fijo en respaldos automáticos.")).toBeDefined();
  expect(screen.queryByRole("button", { name: "Renombrar uninstall" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Renombrar Copia manual" }));
  const campo = screen.getByLabelText<HTMLInputElement>("Nombre nuevo");
  const revisar = screen.getByRole<HTMLButtonElement>("button", { name: "Revisar plan" });
  fireEvent.change(campo, { target: { value: "  " } });
  expect(revisar.disabled).toBe(true);
  fireEvent.change(campo, { target: { value: " Antes del cambio " } });
  fireEvent.click(revisar);
  const dialogo = within(await screen.findByRole("dialog"));
  expect(dialogo.getByText("Copia manual")).toBeDefined();
  expect(dialogo.getByText("Antes del cambio")).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith(root + "/preview", expect.objectContaining({
    body: JSON.stringify({ action: "rename", backupId: "manual-1", name: "Antes del cambio" }),
  }));
  fireEvent.click(dialogo.getByRole("button", { name: "Aplicar plan" }));
  await waitFor(() => {
    const copia = screen.getByRole("button", { name: "Renombrar Antes del cambio" }).closest("li");
    expect(copia?.textContent).toContain("manual-1");
    expect(copia?.textContent).toContain("3 archivos");
  });
  expect(screen.getByText("uninstall")).toBeDefined();
});

it("keeps a running restore under review, then reports the recovery backup", async () => {
  let consultas = 0;
  fetcher.mockImplementation(async path => {
    if (path === root + "?lang=es") return Response.json(options);
    if (path === "/api/v1/machine") return Response.json({ ...normal, backups: [
      { id: "manual-1", description: "Copia anterior", createdAt: "2026-12-03T12:00:00Z", fileCount: 3, renameAvailable: true },
    ] });
    if (path === root + "/preview") return Response.json({
      ...plan, name: "Copia revisada", restoreTargets: [
        { path: "/fixture/settings.json", action: "replace" }, { path: "/fixture/schema.json", action: "remove" },
      ],
    });
    if (path === root + "/apply") throw new Error("connection closed");
    if (path === root + "/result?id=server-plan") return ++consultas === 1
      ? new Response(null, { status: 202 })
      : Response.json({ status: "failed", rollback: "restored", recoveryId: "pre-restore-1" });
    return new Response(null, { status: 404 });
  });
  render(<ProveedorIdioma inicial="es"><Maquina mostrarBackups /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", { name: "Restaurar Copia anterior" }));
  fireEvent.click(screen.getByRole("button", { name: "Revisar plan" }));
  const dialogo = within(await screen.findByRole("dialog"));
  expect(dialogo.getByText(/Copia revisada/)).toBeDefined();
  const pasos = within(dialogo.getByRole("region", { name: "Pasos del plan" })).getAllByRole("listitem");
  expect(pasos.map(paso => paso.textContent)).toEqual([
    "Guardar una copia de seguridad", "Aplicar · permissions",
  ]);
  const destinos = within(dialogo.getByRole("region", { name: "Destinos locales conocidos" })).getAllByRole("listitem");
  expect(destinos[0]?.textContent).toContain("Reemplazar");
  expect(destinos[0]?.textContent).toContain("/fixture/settings.json");
  expect(destinos[1]?.textContent).toContain("Retirar");
  expect(destinos[1]?.textContent).toContain("/fixture/schema.json");
  expect(dialogo.queryByText("Nombre nuevo")).toBeNull();
  fireEvent.click(dialogo.getByRole("button", { name: "Aplicar plan" }));
  const consultar = await screen.findByRole("button", { name: "Consultar resultado" });
  await waitFor(() => expect(consultar.getAttribute("aria-busy")).not.toBe("true"));
  expect(screen.getByText(/La operación sigue en curso/)).toBeDefined();
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Revisar plan" }).disabled).toBe(true);
  fireEvent.click(consultar);
  expect(await screen.findByText("pre-restore-1")).toBeDefined();
  expect(fetcher.mock.calls.filter(([path]) => path === root + "/apply")).toHaveLength(1);
});
