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

it("renders three real projections and requests only the read endpoint", async () => {
  const fetcher = vi.fn().mockResolvedValue(Response.json(datos));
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

  fireEvent.click(screen.getByRole("tab", { name: "Dependencias" }));
  expect(within(screen.getByRole("tabpanel")).getByText("git")).toBeDefined();
  fireEvent.click(screen.getByRole("tab", { name: "Backups" }));
  expect(within(screen.getByRole("tabpanel")).getByText("respaldo")).toBeDefined();
  expect(fetcher).toHaveBeenCalledTimes(1);
  expect(fetcher).toHaveBeenCalledWith("/api/v1/machine", expect.objectContaining({ credentials: "same-origin" }));
  expect(fetcher.mock.calls[0][1].method).toBeUndefined();
});

it("starts on the requested backup panel and distinguishes an unreadable store", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({ ...datos, backups: [], backupsAvailable: false })));
  render(<ProveedorIdioma inicial="en"><Maquina mostrarBackups /></ProveedorIdioma>);
  expect(await screen.findByText("Backups could not be checked.")).toBeDefined();
  expect(screen.getByRole("tab", { name: "Backups" }).getAttribute("aria-selected")).toBe("true");
});

it("rejects an invalid schema and allows a new read", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({ ...datos, schemaVersion: 2 }))
    .mockResolvedValueOnce(Response.json(datos));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><Maquina /></ProveedorIdioma>);
  expect(await screen.findByText("No se pudo consultar esta máquina.")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Reintentar" }));
  expect(await screen.findByRole("rowheader", { name: "Codex" })).toBeDefined();
});
