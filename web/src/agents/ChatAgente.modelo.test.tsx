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
  const modelo = await screen.findByRole("button", {name: "Elegir modelo. Actual: Predeterminado (Opus 5.5)"});
  expect(modelo.textContent).toBe("Opus 5.5");
  expect(modelo.getAttribute("title")).toBe("Modelo: Predeterminado (Opus 5.5)");
  const esfuerzo = screen.getByRole("button", {name: "Elegir esfuerzo. Actual: Predeterminado (Medio)"});
  expect(esfuerzo.textContent).toBe("Medio");
  fireEvent.click(modelo);
  expect(within(screen.getByRole("menu", {name: "Modelo"})).getByRole("menuitemradio", {name: "Predeterminado (Opus 5.5)"})).toBeDefined();
});

it("sin esfuerzo configurado el chip dice «Esfuerzo» y el nombre accesible solo «Predeterminado»", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5"}}});
  const chip = await screen.findByRole("button", {name: "Elegir esfuerzo. Actual: Predeterminado"});
  expect(chip.textContent).toBe("Esfuerzo");
});

it("en inglés el chip muestra el valor y el nombre accesible dice «Default»", async () => {
  montar({idioma: "en", datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5", defaultEffort: "medium"}}});
  const modelo = await screen.findByRole("button", {name: "Choose model. Current: Default (Opus 5.5)"});
  expect(modelo.textContent).toBe("Opus 5.5");
  expect(screen.getByRole("button", {name: "Choose effort. Current: Default (Medium)"}).textContent).toBe("Medium");
});

it("con un nivel elegido el chip muestra el nivel sin marca", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-opus-5-5", model: "opus", effort: "high", defaultEffort: "medium"}}});
  const chip = await screen.findByRole("button", {name: "Elegir esfuerzo. Actual: Alto"});
  expect(chip.textContent).toBe("Alto");
  expect(screen.getByRole("button", {name: "Elegir modelo. Actual: Opus 5.5"}).textContent).toBe("Opus 5.5");
});

it("ofrece solo los niveles del modelo y oculta el esfuerzo si no admite ninguno", async () => {
  const {servidor} = montar({datos: {models: MODELOS, details: {model: "opus", resolvedModel: "claude-opus-5-5"}}});
  fireEvent.click(await screen.findByRole("button", {name: /^Elegir esfuerzo/}));
  const menu = await screen.findByRole("menu", {name: /^Esfuerzo/});
  expect(within(menu).getAllByRole("menuitemradio").map(o => o.textContent)).toHaveLength(4); // Predeterminado + 3 niveles
  expect(within(menu).queryByText("Máximo")).toBeNull();
  servidor.datos = {models: MODELOS, details: {model: "haiku45", resolvedModel: "claude-haiku-4-5"}};
  await vi.waitFor(() => expect(screen.queryByRole("button", {name: /^Elegir esfuerzo/})).toBeNull(), {timeout: 4000});
  expect(screen.getByRole("button", {name: /^Elegir modelo/})).toBeDefined();
});

it("permite volver a «Predeterminado» con la sesión abierta", async () => {
  const {fetcher} = montar({datos: {models: MODELOS, details: {model: "opus", effort: "high", resolvedModel: "claude-opus-5-5"}}});
  fireEvent.click(await screen.findByRole("button", {name: /^Elegir esfuerzo/}));
  fireEvent.click(await screen.findByRole("menuitemradio", {name: "Predeterminado"}));
  await vi.waitFor(() => {
    const [, init] = fetcher.mock.calls.find(([route]) => route.endsWith("/config"))!;
    expect(JSON.parse(String(init?.body))).toEqual({projectId: "project", id: "chat", effort: "default"});
  });
  await vi.waitFor(() => expect((screen.getByRole("button", {name: /^Elegir modelo/}) as HTMLButtonElement).disabled).toBe(false));
  fireEvent.click(screen.getByRole("button", {name: /^Elegir modelo/}));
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


/** «Compactar» vive en el menú del anillo de contexto, junto a «Enviar». */
async function botonCompactar() {
  if (!screen.queryByRole("dialog", {name: "Contexto de la conversación"})) {
    fireEvent.click(await screen.findByRole("button", {name: /Abre el menú para compactar/}));
  }
  return screen.findByRole("button", {name: "Compactar"});
}

it("Compactar solo existe si Claude informa el comando y muestra cómo terminó", async () => {
  const {servidor, fetcher} = montar({datos: {commands: [{name: "compact", kind: "command", stack: false}]}});
  fireEvent.click(await botonCompactar());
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
  expect(screen.queryByRole("button", {name: /Abre el menú para compactar/})).toBeNull();
  expect(screen.queryByRole("button", {name: "Compactar"})).toBeNull();
});

it("avisa cuando Claude respondió sin un archivo que ya no entraba en la conversación", async () => {
  montar({eventos: [{sequence: 1, type: "turn.started"},
    {sequence: 2, type: "turn.notice", reason: "mediaRemoved", text: "API Error: a document in the conversation could not be processed and was removed."},
    {sequence: 3, type: "turn.completed"}], datos: {busy: false}});
  expect((await screen.findByText(/Claude respondió sin un archivo o una imagen que ya no entraba/)).textContent)
    .toContain("los PDF que adjuntaste siguen guardados");
});

it("el selector de esfuerzo de Codex aparece al abrir, sin tocar nada", async () => {
  montar({agente: "codex", datos: {details: {model: "gpt"}}});
  expect(await screen.findByRole("button", {name: /^Elegir esfuerzo/})).toBeDefined();
});

it("OpenCode no ofrece «Predeterminado» al elegir modelo o esfuerzo: solo Claude acepta volver a eso", async () => {
  montar({agente: "opencode", datos: {models: [{id: "a/uno", name: "Uno"}, {id: "a/dos", name: "Dos"}]}});
  fireEvent.click(await screen.findByRole("button", {name: /^Elegir modelo/}));
  const menu = await screen.findByRole("menu", {name: "Modelo"});
  expect(within(menu).getAllByRole("menuitemradio").map(o => o.textContent)).toEqual(["Uno", "Dos"]);
  fireEvent.click(screen.getByRole("button", {name: /^Elegir esfuerzo/}));
  const niveles = await screen.findByRole("menu", {name: "Esfuerzo"});
  expect(within(niveles).queryByRole("menuitemradio", {name: /Predeterminado/})).toBeNull();
});

const COMANDO_COMPACTAR = [{name: "compact", kind: "command", stack: false}];

it("con el contexto al 80 % o más el anillo se pone en atención y su menú sugiere compactar; con menos, no", async () => {
  const {servidor} = montar({datos: {commands: COMANDO_COMPACTAR, context: {used: 150000, window: 200000}}});
  await botonCompactar();
  await vi.waitFor(() => expect(screen.queryByText(/El contexto va por el/)).toBeNull());
  servidor.datos = {commands: COMANDO_COMPACTAR, context: {used: 170000, window: 200000}};
  expect(await screen.findByText("El contexto va por el 85 %. Compactar la conversación libera espacio antes de que se llene.", {}, {timeout: 4000})).toBeDefined();
  servidor.datos = {commands: COMANDO_COMPACTAR, context: {used: 100000, window: 200000}};
  await vi.waitFor(() => expect(screen.queryByText(/El contexto va por el/)).toBeNull(), {timeout: 4000});
});

it("sin el comando compactar no sugiere compactarlo", async () => {
  montar({datos: {context: {used: 190000, window: 200000}}});
  await screen.findByRole("textbox", {name: "Mensaje"});
  expect(screen.queryByText(/El contexto va por el/)).toBeNull();
});

it("compactar sin nada que resumir lo dice y deja el chat libre para seguir", async () => {
  const {servidor} = montar({datos: {commands: COMANDO_COMPACTAR}});
  fireEvent.click(await botonCompactar());
  servidor.eventos.push({sequence: 1, type: "turn.started"}, {sequence: 2, type: "compact.finished", reason: "failed", text: "Error: No messages to compact"},
    {sequence: 3, type: "turn.completed"});
  expect(await screen.findByText("Todavía no hay suficientes mensajes para compactar.", {}, {timeout: 4000})).toBeDefined();
  await vi.waitFor(() => expect((screen.getByRole("button", {name: "Compactar"}) as HTMLButtonElement).disabled).toBe(false), {timeout: 4000});
});

it("si el turno de una compactación termina, el botón y el envío vuelven a estar libres", async () => {
  const {servidor} = montar({datos: {commands: COMANDO_COMPACTAR, busy: true}, eventos: [
    {sequence: 1, type: "turn.started"}, {sequence: 2, type: "compact.started"}, {sequence: 3, type: "compact.finished", reason: "success"}]});
  expect(await screen.findByText("Conversación compactada.", {}, {timeout: 4000})).toBeDefined();
  servidor.datos = {commands: COMANDO_COMPACTAR, busy: false};
  servidor.eventos.push({sequence: 4, type: "turn.completed"});
  await botonCompactar();
  await vi.waitFor(() => expect((screen.getByRole("button", {name: "Compactar"}) as HTMLButtonElement).disabled).toBe(false), {timeout: 4000});
  expect(screen.queryByRole("button", {name: "Detener"})).toBeNull();
});

it("al retomar, antes del primer mensaje, el chip muestra el modelo de la conversación y no el del usuario", async () => {
  const haiku55 = {id: "haiku", name: "Haiku", label: "Haiku 5.5", resolved: "claude-haiku-5-5", supportsEffort: true, efforts: [{id: "low"}, {id: "medium"}]};
  montar({datos: {models: [...MODELOS, haiku55], details: {resolvedModel: "claude-haiku-5-5", defaultEffort: "medium"}}});
  const modelo = await screen.findByRole("button", {name: "Elegir modelo. Actual: Predeterminado (Haiku 5.5)"});
  expect(modelo.textContent).toBe("Haiku 5.5");
});

it("Haiku 4.5 no muestra el chip de esfuerzo, ni elegido ni como modelo por defecto", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-haiku-4-5"}}});
  await screen.findByRole("button", {name: "Elegir modelo. Actual: Predeterminado (Haiku 4.5)"});
  expect(screen.queryByRole("button", {name: /Elegir esfuerzo/})).toBeNull();
  cleanup();
  montar({datos: {models: MODELOS, details: {model: "haiku45", resolvedModel: "claude-haiku-4-5"}}});
  await screen.findByRole("button", {name: /Elegir modelo\. Actual: Haiku/});
  expect(screen.queryByRole("button", {name: /Elegir esfuerzo/})).toBeNull();
});

it("un modelo fuera del catálogo que el servidor dice que no admite esfuerzo oculta el chip", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-haiku-4-5-20251001", supportsEffort: false}}});
  await screen.findByRole("button", {name: /Elegir modelo/});
  expect(screen.queryByRole("button", {name: /Elegir esfuerzo/})).toBeNull();
});

it("Haiku 5.5 muestra «Medio» en el chip de esfuerzo", async () => {
  const haiku55 = {id: "haiku", name: "Haiku", label: "Haiku 5.5", resolved: "claude-haiku-5-5", supportsEffort: true, efforts: [{id: "low"}, {id: "medium"}]};
  montar({datos: {models: [...MODELOS, haiku55], details: {resolvedModel: "claude-haiku-5-5", defaultEffort: "medium"}}});
  const chip = await screen.findByRole("button", {name: "Elegir esfuerzo. Actual: Predeterminado (Medio)"});
  expect(chip.textContent).toBe("Medio");
});

it("un modelo que el agente no informó no afirma un nivel de esfuerzo", async () => {
  montar({datos: {models: MODELOS, details: {resolvedModel: "claude-opus-4-8"}}});
  const chip = await screen.findByRole("button", {name: "Elegir esfuerzo. Actual: Predeterminado"});
  expect(chip.textContent).toBe("Esfuerzo");
});

it("sin la lista del agente, el chip y el menú muestran nombres legibles, no los alias en minúsculas", async () => {
  const { SelectorModeloChat } = await import("./SelectorModeloChat");
  render(<ProveedorIdioma inicial="es"><SelectorModeloChat projectId="project" id="chat" agente="claude" bloqueado={false}
    detalles={{model: "haiku"}} opciones={{modelos: ["opus", "sonnet", "haiku", "claude-fable-5-1"], esfuerzos: [], nombres: {sonnet: "Sonnet 5.5"}}} /></ProveedorIdioma>);
  const chip = screen.getByRole("button", {name: "Elegir modelo. Actual: Haiku"});
  expect(chip.textContent).toBe("Haiku");
  fireEvent.click(chip);
  const nombres = within(screen.getByRole("menu")).getAllByRole("menuitemradio").map(item => item.textContent);
  expect(nombres).toEqual(["Predeterminado", "Opus", "Sonnet 5.5", "Haiku", "Fable 5.1"]);
});

it("con otro modelo y esfuerzo elegidos, «Predeterminado» dice a cuál vuelve", async () => {
  montar({datos: {models: MODELOS, details: {model: "opus", effort: "high", resolvedModel: "claude-opus-5-5", defaultModel: "claude-haiku-4-5", defaultEffort: "medium"}}});
  const modelo = await screen.findByRole("button", {name: "Elegir modelo. Actual: Opus 5.5"});
  fireEvent.click(modelo);
  expect(within(screen.getByRole("menu")).getAllByRole("menuitemradio")[0].textContent).toBe("Predeterminado (Haiku 4.5)");
  fireEvent.keyDown(screen.getByRole("menu"), {key: "Escape"});
  const esfuerzo = screen.getByRole("button", {name: "Elegir esfuerzo. Actual: Alto"});
  expect(esfuerzo.textContent).toBe("Alto");
  fireEvent.click(esfuerzo);
  expect(within(screen.getByRole("menu")).getAllByRole("menuitemradio")[0].textContent).toBe("Predeterminado (Medio)");
});

it("el menú de modelo no pasa del borde de la ventana: tiene alto máximo y se desplaza por dentro", async () => {
  const { SelectorModeloChat } = await import("./SelectorModeloChat");
  render(<ProveedorIdioma inicial="es"><SelectorModeloChat projectId="project" id="chat" agente="claude" bloqueado={false}
    detalles={{model: "haiku"}} opciones={{modelos: ["opus", "sonnet", "haiku"], esfuerzos: [], nombres: {}}} /></ProveedorIdioma>);
  fireEvent.click(screen.getByRole("button", {name: /Elegir modelo/}));
  const menu = screen.getByRole("menu");
  expect(menu.style.maxBlockSize).toMatch(/px$/);
});
