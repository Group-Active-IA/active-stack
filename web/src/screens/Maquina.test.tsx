import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { Maquina } from "./Maquina";

const datos = {
  schemaVersion: 1,
  agents: [
    { id: "codex", name: "Codex", installed: true, session: "started", configuration: "unmanaged" },
    { id: "claude", name: "Claude Code", installed: false, session: "not_applicable", configuration: "managed" },
    { id: "opencode", name: "OpenCode", installed: true, session: "unknown", configuration: "unknown" },
  ],
  dependencies: [{ name: "git", detected: true }],
  backups: [{ id: "respaldo", createdAt: "2026-12-01T01:00:00Z", fileCount: 3 }],
  backupsAvailable: true,
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("shows agents and dependencies on the same page", async () => {
  const fetcher = vi.fn().mockImplementation(async ruta => Response.json(ruta === "/api/v1/machine" ? datos : { agents: [] }));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><Maquina /></ProveedorIdioma>);
  expect(await screen.findByRole("rowheader", { name: "Codex" })).toBeDefined();
  const codex = screen.getByRole("row", { name: /Codex/ });
  expect(within(codex).getByText("Instalado")).toBeDefined();
  expect(within(codex).getByText("Iniciada")).toBeDefined();
  expect(within(codex).getByText("Sin configurar")).toBeDefined();
  const claude = screen.getByRole("row", { name: /Claude Code/ });
  expect(within(claude).getByText("No instalado")).toBeDefined();
  expect(within(claude).getByText("No aplica")).toBeDefined();
  expect(within(claude).getByText("Configurado")).toBeDefined();
  const opencode = screen.getByRole("row", { name: /OpenCode/ });
  expect(within(opencode).getAllByText("No disponible")).toHaveLength(2);

  expect(screen.getByText("git")).toBeDefined();
  expect(screen.getByText(/No se pudo determinar el estado de sesión/)).toBeDefined();
  expect(screen.getByText(/No se pudo consultar el registro de instalación/)).toBeDefined();
  expect(screen.queryByText("respaldo")).toBeNull();
  expect(screen.queryByRole("tablist")).toBeNull();
  expect(fetcher).toHaveBeenCalledTimes(2);
  expect(fetcher).toHaveBeenCalledWith("/api/v1/machine", expect.objectContaining({ credentials: "same-origin" }));
  expect(fetcher.mock.calls[0][1].method).toBeUndefined();
});

it("shows backup data without adding agents or a second navigation", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json(datos)));
  render(<ProveedorIdioma inicial="es"><Maquina mostrarBackups /></ProveedorIdioma>);
  expect(await screen.findByText("respaldo")).toBeDefined();
  expect(screen.getByText("3 archivos")).toBeDefined();
  expect(screen.queryByText("git")).toBeNull();
  expect(screen.queryByRole("table")).toBeNull();
  expect(screen.queryByRole("tablist")).toBeNull();
});

it("distinguishes an unreadable backup store from an empty store", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({ ...datos, backups: [], backupsAvailable: false })));
  render(<ProveedorIdioma inicial="en"><Maquina mostrarBackups /></ProveedorIdioma>);
  expect(await screen.findByText("Backups could not be checked.")).toBeDefined();
  expect(screen.queryByRole("tablist")).toBeNull();
  expect(screen.queryByText("No backups found.")).toBeNull();
});

it("shows an empty state when the backup store can be checked", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({ ...datos, backups: [] })));
  render(<ProveedorIdioma inicial="es"><Maquina mostrarBackups /></ProveedorIdioma>);
  expect(await screen.findByText("No hay respaldos.")).toBeDefined();
  expect(screen.queryByText("No se pudieron consultar los respaldos.")).toBeNull();
});

it("rejects an invalid schema and allows a new read", async () => {
  let lectura = 0;
  const fetcher = vi.fn().mockImplementation(async ruta => {
    if (ruta !== "/api/v1/machine") return Response.json({ agents: [] });
    return Response.json(++lectura === 1 ? { ...datos, schemaVersion: 2 } : datos);
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><Maquina /></ProveedorIdioma>);
  expect(await screen.findByText("No se pudo consultar esta máquina.")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Reintentar" }));
  expect(await screen.findByRole("rowheader", { name: "Codex" })).toBeDefined();
});
