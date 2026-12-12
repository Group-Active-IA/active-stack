import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import type { EventoChat } from "./chatApi";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

// Textos tal como los escribió Claude Code 2.1.319 contra una API simulada.
const TEXTO_CONTEXTO = "Prompt is too long · the request is ~241297 tokens (limit 200000)";
const TEXTO_PDF = "PDF too large (max 100 pages, 20MB). Try reading the file a different way (e.g., extract text with pdftotext).";

function fallido(sequence: number, extra: Partial<EventoChat>): EventoChat {
  return {sequence, type: "turn.failed", ...extra};
}

function montar({idioma = "es", atributos = ["application/pdf", "text/plain"], eventos = [] as EventoChat[], busy = false}: {
  idioma?: "es" | "en"; atributos?: string[]; eventos?: EventoChat[]; busy?: boolean;
} = {}) {
  const servidor = {eventos, busy};
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    if (route.includes("/events")) {
      const despues = Number(new URL(route, "http://x").searchParams.get("after"));
      return Response.json({events: servidor.eventos.filter(e => e.sequence > despues), running: true, dropped: false, busy: servidor.busy});
    }
    return Response.json({});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial={idioma}><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true, attachments: atributos}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  return {fetcher, servidor};
}

const CASOS: {motivo: string; texto: string; es: string; en: string}[] = [
  {motivo: "contextExceeded", texto: TEXTO_CONTEXTO,
    es: "El mensaje no entra en la memoria de trabajo del modelo. Probá con un modelo de más contexto, con un adjunto más chico o compactando la conversación con el botón «Compactar».",
    en: "The message does not fit in the model's working memory. Try a model with a larger context, a smaller attachment, or compacting the conversation with the Compact button."},
  {motivo: "pdfRejected", texto: TEXTO_PDF,
    es: "El modelo elegido no puede leer ese PDF. Probá con otro modelo.",
    en: "The chosen model cannot read that PDF. Try another model."},
  {motivo: "usageLimit", texto: "You've hit your 5-hour limit", es: "Llegaste al límite de uso de tu plan.", en: "You reached your plan's usage limit."},
  {motivo: "rateLimited", texto: "API Error: Server is temporarily limiting requests", es: "El servicio está limitando los pedidos por un rato. Es temporal: esperá unos minutos y probá de nuevo.",
    en: "The service is limiting requests for a while. It is temporary: wait a few minutes and try again."},
  {motivo: "overloaded", texto: "API Error: 529 Overloaded", es: "El servicio está saturado. Es temporal: esperá unos minutos y probá de nuevo.",
    en: "The service is overloaded. It is temporary: wait a few minutes and try again."},
];

it.each(CASOS.flatMap(c => (["es", "en"] as const).map(idioma => ({...c, idioma}))))("explica $motivo en $idioma y deja el texto de Claude aparte", async ({motivo, texto, idioma, es, en}) => {
  montar({idioma, eventos: [fallido(1, {reason: motivo, text: texto})]});
  const alerta = await screen.findByRole("alert");
  expect(alerta.textContent).toContain(idioma === "es" ? es : en);
  expect(screen.getByText(idioma === "es" ? "Texto original de Claude" : "Claude's original text")).toBeDefined();
  expect(screen.getByText(texto)).toBeDefined();
  expect(screen.queryByRole("button", {name: /solo el texto|text only/i})).toBeNull();
});

it("dice cuándo se renueva el límite del plan, en la hora local y el idioma del panel", async () => {
  const resetsAt = 1796973284;
  montar({eventos: [fallido(1, {reason: "usageLimit", text: "You've hit your 5-hour limit", resetsAt})]});
  const cuando = new Intl.DateTimeFormat("es", {dateStyle: "medium", timeStyle: "short"}).format(new Date(resetsAt * 1000));
  expect((await screen.findByRole("alert")).textContent).toContain(`Llegaste al límite de uso de tu plan. Se renueva el ${cuando}.`);
});

it("con un motivo desconocido muestra el aviso general y el texto de Claude", async () => {
  montar({eventos: [fallido(1, {reason: "other", text: "boom"})]});
  expect((await screen.findByRole("alert")).textContent).toContain("El agente no pudo completar la respuesta.");
  expect(screen.getByText("boom")).toBeDefined();
});

it("sin motivo ni texto (otros agentes) muestra el aviso general de siempre", async () => {
  montar({eventos: [fallido(1, {})]});
  expect((await screen.findByRole("alert")).textContent).toBe("El agente no pudo completar la respuesta.");
  expect(screen.queryByText("Texto original de Claude")).toBeNull();
});

it("muestra en qué reintento va y lo quita cuando llega la respuesta", async () => {
  const {servidor} = montar({idioma: "en", busy: true, eventos: [
    {sequence: 1, type: "turn.started"},
    {sequence: 2, type: "turn.retrying", retry: {attempt: 2, max: 10, delayMs: 1003, status: 529}},
  ]});
  expect(await screen.findByText("Retrying (2 of 10)…")).toBeDefined();
  servidor.eventos.push({sequence: 3, type: "assistant.completed", text: "listo", id: "m"});
  await vi.waitFor(() => expect(screen.queryByText("Retrying (2 of 10)…")).toBeNull(), {timeout: 3000});
  expect(screen.getByText("The agent is responding…")).toBeDefined();
});

it("al terminar un turno con error no queda el reintento", async () => {
  montar({eventos: [{sequence: 1, type: "turn.started"}, {sequence: 2, type: "turn.retrying", retry: {attempt: 1, max: 10, delayMs: 5}},
    fallido(3, {reason: "overloaded", text: "x"})]});
  await screen.findByRole("alert");
  expect(screen.queryByText(/Reintentando/)).toBeNull();
});

it("ya no ofrece «Enviar solo el texto»: el PDF de Claude se sube y Claude lo abre desde el disco", async () => {
  montar({eventos: [{sequence: 1, type: "turn.started"}, fallido(2, {reason: "pdfRejected", text: TEXTO_PDF})]});
  await screen.findByText("Texto original de Claude", {}, {timeout: 4000});
  expect(screen.queryByRole("button", {name: /solo el texto/i})).toBeNull();
});

it("un documento quitado de la conversación se avisa sin culpar al PDF ni al modelo", async () => {
  montar({eventos: [{sequence: 1, type: "turn.started"}, {sequence: 2, type: "turn.notice", reason: "mediaRemoved", text: "[media removed]"} as EventoChat,
    {sequence: 3, type: "turn.completed"}]});
  expect((await screen.findByText(/respondió sin un archivo o una imagen que ya no entraba/, {}, {timeout: 4000}))).toBeDefined();
  expect(screen.queryByRole("button", {name: /solo el texto/i})).toBeNull();
});

it("el fallo va al final de la conversación, después de los mensajes, y se trae a la vista", async () => {
  const mover = vi.fn();
  Element.prototype.scrollIntoView = mover;
  try {
    montar({eventos: [
      {sequence: 1, type: "user.message", text: "primer mensaje"},
      {sequence: 2, type: "assistant.completed", text: "primera respuesta"},
      {sequence: 3, type: "user.message", text: "mensaje con el PDF"},
      fallido(4, {reason: "pdfRejected", text: TEXTO_PDF}),
    ]});
    const alerta = await screen.findByRole("alert");
    const registro = screen.getByRole("log");
    expect(registro.contains(alerta)).toBe(true);
    for (const texto of ["primer mensaje", "primera respuesta", "mensaje con el PDF"]) {
      const mensaje = screen.getByText(texto);
      expect(mensaje.compareDocumentPosition(alerta) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    }
    expect(mover).toHaveBeenCalled();
  } finally {
    delete (Element.prototype as {scrollIntoView?: unknown}).scrollIntoView;
  }
});

it("en el historial retomado marca «Conversación compactada» y no muestra recordatorios internos", async () => {
  montar({eventos: [
    {sequence: 1, type: "user.message", text: "antes", history: true} as EventoChat,
    {sequence: 2, type: "history.compacted"},
    {sequence: 3, type: "user.message", text: "después", history: true} as EventoChat,
  ]});
  const marca = await screen.findByRole("separator", {name: "Conversación compactada"});
  expect(screen.getByText("antes").compareDocumentPosition(marca) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  expect(screen.getByText("después").compareDocumentPosition(marca) & Node.DOCUMENT_POSITION_PRECEDING).toBeTruthy();
  expect(screen.queryByText(/system-reminder|This session is being continued/)).toBeNull();
});

it("la marca de compactación también está en inglés", async () => {
  montar({idioma: "en", eventos: [{sequence: 1, type: "history.compacted"}]});
  expect(await screen.findByRole("separator", {name: "Conversation compacted"})).toBeDefined();
});
