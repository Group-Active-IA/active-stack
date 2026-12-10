import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import type { SesionChat } from "./chatApi";

type Resultado = {isFinal: boolean; 0: {transcript: string}};

class DictadoPrueba {
  static disponible = vi.fn(async (_: {langs: string[]; processLocally: boolean}) => "available");
  static available = DictadoPrueba.disponible;
  static install = vi.fn();
  static solicitudes: DictadoPrueba[] = [];
  processLocally = false;
  lang = "";
  continuous = false;
  interimResults = true;
  onresult: ((evento: {results: Resultado[]}) => void) | null = null;
  onerror: ((evento: {error: string}) => void) | null = null;
  onend: (() => void) | null = null;
  start = vi.fn();
  stop = vi.fn();
  abort = vi.fn();

  constructor() {
    DictadoPrueba.solicitudes.push(this);
  }
}

const sesion: SesionChat = {
  kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
  directory: "/project", running: true,
};

function chat(visible = true, idioma: "es" | "en" = "es") {
  return <ProveedorIdioma inicial={idioma}><ChatAgente visible={visible} suspendida={false}
    sesion={sesion} perfil={{chat: true, approvals: true, diff: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>;
}

function simularChat() {
  const enviar = vi.fn();
  vi.stubGlobal("SpeechRecognition", DictadoPrueba);
  vi.stubGlobal("webkitSpeechRecognition", undefined);
  vi.stubGlobal("fetch", vi.fn(async (route: string, init?: RequestInit) => {
    if (route.endsWith("/send")) {
      enviar(JSON.parse(String(init?.body)));
      return new Response(null, {status: 204});
    }
    return Response.json({events: [], running: true, dropped: false});
  }));
  return enviar;
}

function resultado(transcript: string, isFinal = true): Resultado {
  return {isFinal, 0: {transcript}};
}

async function iniciar() {
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  await screen.findByText("Reconocimiento local en curso.");
  return DictadoPrueba.solicitudes.at(-1)!;
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  DictadoPrueba.solicitudes = [];
  DictadoPrueba.disponible.mockClear();
  DictadoPrueba.install.mockClear();
});

it("inserta solo resultados finales en el borrador actual y conserva el envío explícito", async () => {
  const enviar = simularChat();
  render(chat());
  const mensaje = await screen.findByRole<HTMLTextAreaElement>("textbox", {name: "Mensaje"});
  fireEvent.change(mensaje, {target: {value: "Texto previo"}});
  const motor = await iniciar();
  expect(DictadoPrueba.disponible).toHaveBeenCalledWith({langs: ["es-AR"], processLocally: true});
  expect(motor.processLocally).toBe(true);
  expect(motor.lang).toBe("es-AR");
  expect(motor.start).toHaveBeenCalledTimes(1);
  act(() => motor.onresult?.({results: [resultado("uno")]}));
  act(() => motor.onresult?.({results: [resultado("uno"), resultado("dos"), resultado("intermedio", false)]}));
  fireEvent.change(mensaje, {target: {value: "Edición mientras escuchaba:"}});
  fireEvent.keyDown(mensaje, {key: "Enter"});
  expect(enviar).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", {name: "Terminar dictado"}));
  expect(motor.stop).toHaveBeenCalledTimes(1);
  act(() => motor.onend?.());
  expect(mensaje.value).toBe("Edición mientras escuchaba: uno dos");
  expect(enviar).not.toHaveBeenCalled();
  fireEvent.change(mensaje, {target: {value: "Texto revisado"}});
  fireEvent.click(screen.getByRole("button", {name: "Enviar"}));
  expect(enviar).toHaveBeenCalledWith({projectId: "project", id: "chat", text: "Texto revisado"});
});

it.each(["not-allowed", "audio-capture", "cancelado", "oculto"])("conserva el borrador ante %s y descarta eventos tardíos", async causa => {
  const enviar = simularChat();
  const renderizado = render(chat());
  const mensaje = await screen.findByRole<HTMLTextAreaElement>("textbox", {name: "Mensaje"});
  fireEvent.change(mensaje, {target: {value: "Queda editable"}});
  const motor = await iniciar();
  act(() => motor.onresult?.({results: [resultado("no debe entrar")]}));
  const finTardio = motor.onend;
  if (causa === "oculto") renderizado.rerender(chat(false));
  else if (causa === "cancelado") fireEvent.keyDown(mensaje, {key: "Escape"});
  else act(() => motor.onerror?.({error: causa}));
  act(() => finTardio?.());
  expect(motor.abort).toHaveBeenCalledTimes(1);
  expect(mensaje.value).toBe("Queda editable");
  expect(enviar).not.toHaveBeenCalled();
  if (causa === "not-allowed") expect(screen.getByText(/no dio acceso al micrófono/)).toBeDefined();
  if (causa === "audio-capture") expect(screen.getByText(/Se interrumpió el acceso al micrófono/)).toBeDefined();
});

it("ofrece el dictado del teclado si falta el paquete y no lo descarga", async () => {
  simularChat();
  DictadoPrueba.disponible.mockResolvedValueOnce("downloadable");
  render(chat());
  const mensaje = await screen.findByRole<HTMLTextAreaElement>("textbox", {name: "Mensaje"});
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  await screen.findByText(/Podés usar el dictado de tu teclado/);
  expect(document.activeElement).toBe(mensaje);
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
  expect(DictadoPrueba.install).not.toHaveBeenCalled();
});

it("no inicia el micrófono si cambia de sesión durante la comprobación", async () => {
  simularChat();
  let responder!: (disponibilidad: string) => void;
  DictadoPrueba.disponible.mockImplementationOnce(() => new Promise(resolver => { responder = resolver; }));
  const renderizado = render(chat());
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  await screen.findByText("Comprobando el reconocimiento local…");
  renderizado.rerender(chat(false));
  await act(async () => responder("available"));
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
});

it("preserva el borrador si el motor antiguo carece de procesamiento en el dispositivo", async () => {
  simularChat();
  const arrancar = vi.fn();
  vi.stubGlobal("SpeechRecognition", class {
    static available = DictadoPrueba.disponible;
    start = arrancar;
  });
  render(chat());
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  await screen.findByText(/no está disponible para este idioma/);
  expect(arrancar).not.toHaveBeenCalled();
});

it("conserva el texto previo cuando el resultado excede el límite en bytes", async () => {
  simularChat();
  render(chat());
  const mensaje = await screen.findByRole<HTMLTextAreaElement>("textbox", {name: "Mensaje"});
  fireEvent.change(mensaje, {target: {value: "Borrador"}});
  const motor = await iniciar();
  act(() => motor.onresult?.({results: [resultado("á".repeat(32 << 10))]}));
  act(() => motor.onend?.());
  expect(mensaje.value).toBe("Borrador");
  expect(screen.getByText("El dictado supera el límite del borrador.")).toBeDefined();
});
