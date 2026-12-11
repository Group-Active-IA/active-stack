import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { cambiarModo } from "../shell/modo";
import { ChatAgente } from "./ChatAgente";
import type { EventoChat } from "./chatApi";

afterEach(() => {
  cleanup();
  cambiarModo("calmo");
  vi.unstubAllGlobals();
});

const MODELOS = [
  {id: "opus", name: "Opus", label: "Opus 5.5", resolved: "claude-opus-5-5", supportsEffort: true, efforts: [{id: "low"}, {id: "medium"}, {id: "high"}]},
  {id: "haiku45", name: "Haiku", label: "Haiku 4.5", resolved: "claude-haiku-4-5", supportsEffort: false, efforts: []},
];

function montar({agente = "claude", datos = {}, eventos = [] as EventoChat[], atributos = ["application/pdf", "text/plain"], idioma = "es"}: {
  agente?: string; datos?: Record<string, unknown>; eventos?: EventoChat[]; atributos?: string[]; idioma?: "es" | "en";
} = {}) {
  const servidor = {eventos, datos};
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send") || route.endsWith("/config")) return new Response(null, {status: 204});
    if (route.includes("/events")) {
      const despues = Number(new URL(route, "http://x").searchParams.get("after"));
      return Response.json({events: servidor.eventos.filter(e => e.sequence > despues), running: true, dropped: false, ...servidor.datos});
    }
    if (route.includes("catalog=codex")) return Response.json({models: [{id: "gpt", name: "GPT", efforts: [{id: "low"}, {id: "high"}], defaultEffort: "low"}]});
    return Response.json({});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial={idioma}><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true, attachments: atributos}}
    opciones={{modelos: [], esfuerzos: ["low", "medium", "high", "xhigh", "max"]}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: agente, agentName: agente, directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  return {servidor, fetcher};
}

it("sin elección el chip muestra solo el valor real con marca y el nombre accesible trae el texto completo", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5", defaultEffort: "medium"}}});
  const modelo = await screen.findByRole("button", {name: "Modelo: Predeterminado (Opus 5.5)"});
  expect(modelo.textContent).toBe("Opus 5.5· Predeterminado");
  expect(modelo.getAttribute("title")).toBe("Modelo: Predeterminado (Opus 5.5)");
  const esfuerzo = screen.getByRole("button", {name: "Esfuerzo: Predeterminado (Medio)"});
  expect(esfuerzo.textContent).toBe("Medio· Predeterminado");
  fireEvent.click(modelo);
  expect(within(screen.getByRole("menu", {name: "Modelo"})).getByRole("menuitemradio", {name: "Predeterminado (Opus 5.5)"})).toBeDefined();
});

it("sin esfuerzo configurado el chip dice «Esfuerzo» y el nombre accesible solo «Predeterminado»", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5"}}});
  const chip = await screen.findByRole("button", {name: "Esfuerzo: Predeterminado"});
  expect(chip.textContent).toBe("Esfuerzo· Predeterminado");
});

it("en inglés usa «· Default» y los nombres en inglés", async () => {
  montar({idioma: "en", datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5", defaultEffort: "medium"}}});
  const modelo = await screen.findByRole("button", {name: "Model: Default (Opus 5.5)"});
  expect(modelo.textContent).toBe("Opus 5.5· Default");
  expect(screen.getByRole("button", {name: "Effort: Default (Medium)"}).textContent).toBe("Medium· Default");
});

it("con un nivel elegido el chip muestra el nivel sin marca", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5", model: "opus", effort: "high", defaultEffort: "medium"}}});
  const chip = await screen.findByRole("button", {name: "Esfuerzo: Alto"});
  expect(chip.textContent).toBe("Alto");
  expect(screen.getByRole("button", {name: "Modelo: Opus"}).textContent).toBe("Opus");
});

it("ofrece solo los niveles del modelo y oculta el esfuerzo si no admite ninguno", async () => {
  const {servidor} = montar({datos: {models: MODELOS, details: {model: "opus", resolvedModel: "claude-opus-5-5"}}});
  fireEvent.click(await screen.findByRole("button", {name: /^Esfuerzo/}));
  const menu = await screen.findByRole("menu", {name: /^Esfuerzo/});
  expect(within(menu).getAllByRole("menuitemradio").map(o => o.textContent)).toHaveLength(4); // Predeterminado + 3 niveles
  expect(within(menu).queryByText("Máximo")).toBeNull();
  servidor.datos = {models: MODELOS, details: {model: "haiku45", resolvedModel: "claude-haiku-4-5"}};
  await vi.waitFor(() => expect(screen.queryByRole("button", {name: /^Esfuerzo/})).toBeNull(), {timeout: 4000});
  expect(screen.getByRole("button", {name: /^Modelo/})).toBeDefined();
});

it("permite volver a «Predeterminado» con la sesión abierta", async () => {
  const {fetcher} = montar({datos: {models: MODELOS, details: {model: "opus", effort: "high", resolvedModel: "claude-opus-5-5"}}});
  fireEvent.click(await screen.findByRole("button", {name: /^Esfuerzo/}));
  fireEvent.click(await screen.findByRole("menuitemradio", {name: "Predeterminado"}));
  await vi.waitFor(() => {
    const [, init] = fetcher.mock.calls.find(([route]) => route.endsWith("/config"))!;
    expect(JSON.parse(String(init?.body))).toEqual({projectId: "project", id: "chat", effort: "default"});
  });
  await vi.waitFor(() => expect((screen.getByRole("button", {name: /^Modelo/}) as HTMLButtonElement).disabled).toBe(false));
  fireEvent.click(screen.getByRole("button", {name: /^Modelo/}));
  fireEvent.click(await screen.findByRole("menuitemradio", {name: "Predeterminado"}));
  await vi.waitFor(() => {
    const cuerpos = fetcher.mock.calls.filter(([route]) => route.endsWith("/config")).map(([, init]) => JSON.parse(String(init?.body)));
    expect(cuerpos).toContainEqual({projectId: "project", id: "chat", model: "default"});
  });
});

it("el encabezado muestra el modelo real, no «Predeterminado»", async () => {
  cambiarModo("detallado");
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5"}}});
  expect(await screen.findByText("Modelo: Opus 5.5")).toBeDefined();
});

it("el contador de tokens suma lo escrito y leído de la caché y lo desglosa", async () => {
  cambiarModo("detallado");
  montar({datos: {tokens: {input: 10, output: 168, cacheWrite: 122955, cacheRead: 0}}});
  const total = await screen.findByText("123.133 tokens");
  expect(total.getAttribute("title")).toBe("Nuevos: 10 · Escritos en caché: 122.955 · Leídos de caché: 0 · Salida: 168");
});

it("Compactar solo existe si Claude informa el comando y muestra cómo terminó", async () => {
  const {servidor, fetcher} = montar({datos: {commands: [{name: "compact", kind: "command", stack: false}]}});
  const boton = await screen.findByRole("button", {name: "Compactar"});
  fireEvent.click(boton);
  await vi.waitFor(() => {
    const [, init] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
    expect(JSON.parse(String(init?.body)).text).toBe("/compact");
  });
  servidor.eventos.push({sequence: 1, type: "turn.started"}, {sequence: 2, type: "compact.started"});
  expect(await screen.findByText("Compactando la conversación…", {}, {timeout: 4000})).toBeDefined();
  servidor.eventos.push({sequence: 3, type: "compact.finished", reason: "failed", text: "Not enough messages to compact."},
    {sequence: 4, type: "turn.completed"});
  expect(await screen.findByText("Todavía no hay suficientes mensajes para compactar.", {}, {timeout: 4000})).toBeDefined();
});

it("no ofrece Compactar si el agente no lo informa", async () => {
  montar({datos: {commands: [{name: "clear", kind: "command", stack: false}]}});
  await screen.findByRole("textbox", {name: "Mensaje"});
  expect(screen.queryByRole("button", {name: "Compactar"})).toBeNull();
});

it("avisa cuando Claude respondió sin el PDF y deja reenviar solo el texto", async () => {
  montar({eventos: [{sequence: 1, type: "turn.started"},
    {sequence: 2, type: "turn.notice", reason: "mediaRemoved", text: "API Error: a document in the conversation could not be processed and was removed."},
    {sequence: 3, type: "turn.completed"}], datos: {busy: false}});
  expect((await screen.findByText(/Claude no pudo leer el PDF adjunto y respondió sin él/)).textContent)
    .toContain("hasta 100 páginas");
});

it("el selector de esfuerzo de Codex aparece al abrir, sin tocar nada", async () => {
  montar({agente: "codex", datos: {details: {model: "gpt"}}});
  expect(await screen.findByRole("button", {name: /^Esfuerzo/})).toBeDefined();
});
