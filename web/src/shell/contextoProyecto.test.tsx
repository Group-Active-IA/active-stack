import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "../App";

const alpha = { id: "alpha", name: "Proyecto Alfa", path: "C:\\Proyectos\\Alfa" };
const beta = { id: "beta", name: "Proyecto Beta", path: "C:\\Proyectos\\Beta" };
const secciones = ["Resumen", "Trabajo", "Sesiones", "Fundación", "Arneses", "Documentos"];
const slugs = ["resumen", "trabajo", "sesiones", "fundacion", "arneses", "documentos"];

function registro() {
  return vi.fn(async (input: string) => {
    const path = new URL(input, location.origin).pathname;
    if (path === "/api/v1/projects/dashboard") return Response.json({ installedAgents: 0, projects: [alpha, beta].map(proyecto => ({
      ...proyecto, available: true, team: false, git: { available: false }, foundation: { status: "missing", complete: false }, sessions: [],
    })) });
    const proyecto = [alpha, beta].find(({ id }) => path === "/api/v1/projects/" + id);
    return proyecto ? Response.json(proyecto) : new Response(null, { status: 404 });
  });
}

beforeEach(() => {
  window.location.hash = "#/proyectos";
  vi.spyOn(navigator, "language", "get").mockReturnValue("es-AR");
  sessionStorage.clear();
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe("contexto de proyecto", () => {
  it("abre el chat que pidió una revisión desde el tablero aunque haya otra selección previa", async () => {
    const proyecto = { ...alpha, available: true, team: true, git: { available: true, branch: "main" },
      foundation: { status: "available", complete: true } };
    const chats = [
      { id: "previo", projectId: alpha.id, directory: alpha.path, agent: "codex", agentName: "Codex", kind: "chat", running: true, needsReview: false },
      { id: "revision", projectId: alpha.id, directory: alpha.path, agent: "claude", agentName: "Claude Code", kind: "chat", running: true, needsReview: true },
    ];
    sessionStorage.setItem("active-stack.terminal-selection.alpha", "previo");
    const fetch = vi.fn(async (input: string) => {
      const { pathname, searchParams } = new URL(input, location.origin);
      if (pathname === "/api/v1/projects/dashboard") return Response.json({ projects: [{ ...proyecto, sessions: chats }], installedAgents: 2 });
      if (pathname === "/api/v1/projects/alpha") return Response.json(alpha);
      if (pathname === "/api/v1/sessions") return Response.json({ sessions: [], chatSessions: chats, supported: true, programs: [] });
      if (pathname === "/api/v1/chat/events") return Response.json({ id: searchParams.get("id"), events: [], running: true });
      return new Response(null, { status: 404 });
    });
    vi.stubGlobal("fetch", fetch);
    render(<App />);
    fireEvent.click(await screen.findByRole("link", { name: "Revisar diff" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Sesiones" })).toBeDefined();
    const revision = await screen.findByRole("button", { name: "Claude Code · Chat · 2" });
    expect(revision.getAttribute("aria-pressed")).toBe("true");
    expect(location.hash).toBe("#/proyectos/alpha/sesiones?chat=revision");
  });

  it("recorre Alfa, lista y Beta y restaura el contexto con el historial del navegador", async () => {
    vi.stubGlobal("fetch", registro());
    render(<App />);
    const main = within(screen.getByRole("main"));
    expect(screen.queryByRole("link", { name: "Sesiones" })).toBeNull();
    fireEvent.click(await main.findByRole("link", { name: alpha.name }));
    await waitFor(() => expect(location.hash).toBe("#/proyectos/alpha/resumen"));
    expect(await main.findByText(alpha.path)).toBeDefined();
    fireEvent.click(screen.getByRole("link", { name: "Todos los proyectos" }));
    await waitFor(() => expect(location.hash).toBe("#/proyectos"));
    fireEvent.click(await main.findByRole("link", { name: beta.name }));
    expect(await main.findByText(beta.path)).toBeDefined();
    act(() => history.back());
    await waitFor(() => expect(location.hash).toBe("#/proyectos"));
    act(() => history.back());
    await waitFor(() => expect(location.hash).toBe("#/proyectos/alpha/resumen"));
    expect(await main.findByRole("heading", { level: 1, name: "Resumen" })).toBeDefined();
    expect(await main.findByText(alpha.path)).toBeDefined();
    expect(main.queryByText(beta.path)).toBeNull();
    act(() => history.forward());
    await waitFor(() => expect(location.hash).toBe("#/proyectos"));
    expect(await main.findByRole("heading", { level: 1, name: "Proyectos" })).toBeDefined();
    expect(document.title).toBe("Proyectos · Active Stack");
    act(() => history.forward());
    await waitFor(() => expect(location.hash).toBe("#/proyectos/beta/resumen"));
    expect(await main.findByRole("heading", { level: 1, name: "Resumen" })).toBeDefined();
    expect(await main.findByText(beta.path)).toBeDefined();
    expect(main.queryByText(alpha.path)).toBeNull();
  });

  it("muestra nombre, carpeta y título en cada pantalla con una URL compartible", async () => {
    vi.stubGlobal("fetch", registro());
    location.hash = "#/proyectos/alpha/sesiones";
    render(<App />);
    const main = within(screen.getByRole("main"));
    const nav = within(screen.getByRole("navigation", { name: "Navegación principal" }));
    expect(await main.findByText(alpha.path)).toBeDefined();
    for (const [index, seccion] of secciones.entries()) {
      const enlace = nav.getByRole("link", { name: seccion });
      expect(enlace.getAttribute("href")).toBe("#/proyectos/alpha/" + slugs[index]);
      fireEvent.click(enlace);
      expect(await main.findByRole("heading", { level: 1, name: seccion })).toBeDefined();
      expect(main.getByText(alpha.name)).toBeDefined();
      expect(main.getByText(alpha.path)).toBeDefined();
      expect(document.title).toContain(seccion + " · " + alpha.name);
    }
    expect(nav.queryByRole("link", { name: "Catálogo" })).toBeNull();
  });

  it("pide elegir proyecto para una ruta sin ID aunque exista una selección antigua", async () => {
    const fetch = registro();
    vi.stubGlobal("fetch", fetch);
    sessionStorage.setItem("active-stack.current-project", alpha.id);
    location.hash = "#/sesiones";
    render(<App />);
    const main = within(screen.getByRole("main"));
    expect(main.getByText("Elegí un proyecto registrado para continuar.")).toBeDefined();
    expect(main.getByRole("link", { name: "Ver proyectos" })).toBeDefined();
    expect(main.queryByText(alpha.path)).toBeNull();
    expect(screen.queryByRole("link", { name: "Sesiones" })).toBeNull();
    expect(fetch).not.toHaveBeenCalled();
  });

  it("rechaza un ID ausente y conserva el camino para elegir otro proyecto", async () => {
    const fetch = registro();
    vi.stubGlobal("fetch", fetch);
    location.hash = "#/proyectos/eliminado/documentos";
    render(<App />);
    const main = within(screen.getByRole("main"));
    expect(await main.findByText("Elegí un proyecto registrado para continuar.")).toBeDefined();
    expect(main.getByText("Este proyecto ya no está disponible.")).toBeDefined();
    expect(screen.queryByRole("link", { name: "Documentos" })).toBeNull();
    expect(fetch.mock.calls.map(([url]) => url)).toEqual(["/api/v1/projects/eliminado"]);
  });

  it("vuelve a validar la URL al recargar y detecta una carpeta eliminada", async () => {
    const fetch = registro();
    vi.stubGlobal("fetch", fetch);
    location.hash = "#/proyectos/alpha/documentos";
    const primera = render(<App />);
    expect(await screen.findByText(alpha.path)).toBeDefined();
    primera.unmount();
    fetch.mockImplementation(async () => new Response(null, { status: 404 }));
    render(<App />);
    expect(await screen.findByText("Este proyecto ya no está disponible.")).toBeDefined();
    expect(screen.queryByText(alpha.path)).toBeNull();
    expect(screen.queryByRole("navigation", { name: "Ruta del proyecto" })).toBeNull();
    expect(document.title).toBe("Documentos · Active Stack");
  });

  it("distingue un fallo de carga y permite volver a intentar", async () => {
    vi.stubGlobal("fetch", registro().mockResolvedValueOnce(new Response(null, { status: 503 })));
    location.hash = "#/proyectos/alpha/arneses";
    render(<App />);
    expect(await screen.findByText("No se pudo comprobar el proyecto.")).toBeDefined();
    expect(screen.queryByText("Este proyecto ya no está disponible.")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Reintentar" }));
    expect(await screen.findByText(alpha.path)).toBeDefined();
  });
});
