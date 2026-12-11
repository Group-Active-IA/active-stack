import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { Transcripciones } from "./Transcripciones";

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

it("lista las conversaciones y abre una en solo lectura", async () => {
  vi.stubGlobal("fetch", vi.fn(async (route: string) => route.includes("id=")
    ? Response.json({id: "a", messages: [{role: "user", text: "Hola"}, {role: "assistant", text: "Buenas"}]})
    : Response.json({transcripts: [{id: "a", modified: "2026-12-07T10:00:00Z", preview: "Hola, armame algo"}]})));
  render(<ProveedorIdioma inicial="es"><Transcripciones projectId="p" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: "Hola, armame algo"}));
  expect(await screen.findByText("Buenas")).toBeDefined();
  expect(screen.queryByRole("textbox")).toBeNull();
  fireEvent.click(screen.getByRole("button", {name: "Volver a la lista"}));
  expect(await screen.findByRole("button", {name: "Hola, armame algo"})).toBeDefined();
});

it("avisa si no hay conversaciones guardadas", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({transcripts: []})));
  render(<ProveedorIdioma inicial="es"><Transcripciones projectId="p" /></ProveedorIdioma>);
  expect(await screen.findByText(/no hay conversaciones guardadas/i)).toBeDefined();
});

const guardada = {id:"saved", modified:"2026-12-07T10:00:00Z", preview:"Cambiar el parser", branch:"feature/parser", directory:"/worktrees/parser"};

it("continúa una página vacía de la búsqueda de Codex y reinicia el cursor al cambiar la consulta", async () => {
  const fetcher = vi.fn(async (route: string) => {
    const params = new URLSearchParams(route.split("?")[1]);
    expect(params.get("agent")).toBe("codex");
    if (params.get("query") === "parser") {
      return params.get("cursor") === "search-page-2"
        ? Response.json({transcripts:[guardada]})
        : Response.json({transcripts:[], nextCursor:"search-page-2"});
    }
    if (params.get("query") === "sin resultados") expect(params.has("cursor")).toBe(false);
    return Response.json({transcripts:[]});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><Transcripciones projectId="p" agent="codex" /></ProveedorIdioma>);
  const search = screen.getByRole("searchbox", {name:"Buscar por texto o rama"});
  fireEvent.change(search, {target:{value:"parser"}});
  fireEvent.keyDown(search, {key:"Enter"});
  const siguiente = await screen.findByRole("button", {name:"Cargar más conversaciones"});
  expect(screen.queryByText(/no se encontraron conversaciones/i)).toBeNull();
  fireEvent.click(siguiente);
  expect(await screen.findByText(guardada.branch)).toBeDefined();
  expect(screen.getByText(guardada.directory)).toBeDefined();
  fireEvent.change(search, {target:{value:"sin resultados"}});
  fireEvent.click(screen.getByRole("button", {name:"Buscar"}));
  expect(await screen.findByText(/no se encontraron conversaciones/i)).toBeDefined();
  expect(screen.queryByText(guardada.branch)).toBeNull();
});

it("distingue una conversación eliminada y conserva el historial por páginas al abrir otra", async () => {
  const retomar = vi.fn();
  vi.stubGlobal("fetch", vi.fn(async (route: string) => {
    const params = new URLSearchParams(route.split("?")[1]);
    if (params.get("id") === "missing") return new Response(null, {status:404});
    if (params.get("id") === guardada.id) {
      return params.get("cursor") === "older"
        ? Response.json({id:guardada.id, messages:[{role:"user", text:"Mensaje anterior"}]})
        : Response.json({id:guardada.id, messages:[{role:"assistant", text:"Último mensaje"}], nextCursor:"older"});
    }
    return Response.json({transcripts:[{...guardada, id:"missing", preview:"Conversación eliminada"}, guardada]});
  }));
  render(<ProveedorIdioma inicial="es"><Transcripciones projectId="p" agent="codex" alRetomar={retomar} /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Conversación eliminada"}));
  expect((await screen.findByRole("alert")).textContent).toContain("Esta conversación ya no está disponible");
  fireEvent.click(screen.getByRole("button", {name:guardada.preview}));
  await screen.findByText("Último mensaje");
  fireEvent.click(screen.getByRole("button", {name:"Cargar mensajes anteriores"}));
  await screen.findByText("Mensaje anterior");
  expect(within(screen.getByRole("list", {name:"Conversaciones anteriores"})).getAllByRole("listitem").map(item => item.textContent))
    .toEqual(["VosMensaje anterior", "AgenteÚltimo mensaje"]);
  fireEvent.click(screen.getByRole("button", {name:"Retomar conversación guardada"}));
  expect(retomar).toHaveBeenCalledWith(guardada);
});
