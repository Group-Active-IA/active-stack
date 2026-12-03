import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { VistaProyecto } from "./Proyecto";

const arnes = {id: "openspec", name: "OpenSpec", installedVersion: "1.2.3", description: {es: "Presente", en: "Present"},
  longDescription: {es: "Descripción del catálogo", en: "Catalog description"}, source: "project"};
const inherited = {...arnes, id: "engram", name: "Engram", installedVersion: undefined, source: "machine"};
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
  expect(await screen.findByRole("heading", {name: "Repositorio"})).toBeDefined();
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
  expect(screen.getByText("1.2.3")).toBeDefined();
  expect(screen.getByText("Sin versión registrada")).toBeDefined();
  expect(screen.getByRole("link", {name:"Ver catálogo de la máquina"}).getAttribute("href")).toBe("#/catalogo");
  fireEvent.click(screen.getAllByText("Descripción")[0]);
  expect(screen.getAllByText("Descripción del catálogo")[0].closest("details")?.open).toBe(true);
});

it("links to project work and rereads folder state on demand", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json(datos))
    .mockResolvedValueOnce(Response.json({
      ...datos, git: {...datos.git, branch: "next"},
      fileStates: {roadmap: "unreadable", openSpec: "present", memory: "missing", handoffs: "missing", design: "missing"},
    }));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><VistaProyecto id={id} vista="resumen" /></ProveedorIdioma>);
  expect((await screen.findByRole("link", {name: "Ir a Sesiones"})).getAttribute("href")).toBe(`#/proyectos/${id}/sesiones`);
  expect(screen.getByRole("link", {name: "Ir a Fundación"}).getAttribute("href")).toBe(`#/proyectos/${id}/fundacion`);
  fireEvent.click(screen.getByRole("button", {name:"Volver a leer"}));
  expect(await screen.findByText("next")).toBeDefined();
  expect(screen.getByText("No se pudo leer")).toBeDefined();
});

it("explains why Git details are unavailable in a linked worktree", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({
    ...datos, git: {available: false, detached: false, worktrees: null, linkedMetadata: true},
  })));
  render(<ProveedorIdioma inicial="es"><VistaProyecto id={id} vista="resumen" /></ProveedorIdioma>);
  expect(await screen.findByText(/usa metadatos de Git enlazados/)).toBeDefined();
  expect(screen.queryByText("main")).toBeNull();
});
