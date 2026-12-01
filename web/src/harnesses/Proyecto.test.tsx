import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { VistaProyecto } from "./Proyecto";

const arnes = {id: "openspec", name: "OpenSpec", description: {es: "Presente", en: "Present"},
  longDescription: {es: "Descripción del catálogo", en: "Catalog description"}, source: "project"};
const inherited = {...arnes, id: "engram", name: "Engram", source: "machine"};
const datos = {
  schemaVersion: 1, name: "proyecto-demo", git: {available: true, branch: "main", detached: false, worktrees: 2},
  foundation: {status: "available", version: 5, phases: [{id: "kb", status: "in_progress"}]},
  files: {roadmap: true, openSpec: true, memory: false, handoffs: false, design: false},
  harnesses: {own: [arnes], inherited: [inherited], inheritedAvailable: true},
};
const id = "0".repeat(32);

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("loads branch and recorded phases using only the selected project ID", async () => {
  const fetcher = vi.fn().mockResolvedValue(Response.json(datos));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><VistaProyecto id={id} vista="resumen" /></ProveedorIdioma>);
  expect(await screen.findByRole("heading", {level: 1, name: "proyecto-demo"})).toBeDefined();
  expect(screen.getByText("main")).toBeDefined();
  expect(screen.getByText("2")).toBeDefined();
  expect(screen.getByText("Base de conocimiento")).toBeDefined();
  expect(screen.getByText("En curso")).toBeDefined();
  expect(screen.getByText("CHANGES.md")).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith(`/api/v1/projects/summary?id=${id}`, expect.objectContaining({credentials: "same-origin"}));
});

it("shows an unsupported foundation version without claiming phase progress", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({
    ...datos, foundation: {status: "unsupported", version: 42, phases: []},
  })));
  render(<ProveedorIdioma inicial="es"><VistaProyecto id={id} vista="resumen" /></ProveedorIdioma>);
  expect(await screen.findByText("Versión de fundación no soportada")).toBeDefined();
  expect(screen.queryByText("En curso")).toBeNull();
});

it("separates local and inherited harnesses and shows catalog descriptions", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json(datos)));
  render(<ProveedorIdioma inicial="es"><VistaProyecto id={id} vista="arneses" /></ProveedorIdioma>);
  expect(await screen.findByRole("heading", {name: "Propios del proyecto"})).toBeDefined();
  expect(screen.getByRole("heading", {name: "Heredados de la máquina"})).toBeDefined();
  expect(screen.getByRole("heading", {name: "OpenSpec"})).toBeDefined();
  expect(screen.getByRole("heading", {name: "Engram"})).toBeDefined();
  fireEvent.click(screen.getAllByText("Descripción")[0]);
  expect(screen.getAllByText("Descripción del catálogo")[0].closest("details")?.open).toBe(true);
});

it("explains why Git details are unavailable in a linked worktree", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({
    ...datos, git: {available: false, detached: false, worktrees: null, linkedMetadata: true},
  })));
  render(<ProveedorIdioma inicial="es"><VistaProyecto id={id} vista="resumen" /></ProveedorIdioma>);
  expect(await screen.findByText(/usa metadatos de Git enlazados/)).toBeDefined();
  expect(screen.queryByText("main")).toBeNull();
});
