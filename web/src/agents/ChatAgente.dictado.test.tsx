import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import type { EventoChat, SesionChat } from "./chatApi";

type Resultado = {isFinal: boolean; 0: {transcript: string}};

class DictadoPrueba {
  static disponible = vi.fn(async (_: {langs: string[]; processLocally: boolean}) => "available");
  static available = DictadoPrueba.disponible;
  static install = vi.fn(async (_: {langs: string[]; processLocally: boolean}) => true);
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

function simularChat(events: EventoChat[] = []) {
  const enviar = vi.fn();
  vi.stubGlobal("SpeechRecognition", DictadoPrueba);
  vi.stubGlobal("webkitSpeechRecognition", undefined);
  vi.stubGlobal("fetch", vi.fn(async (route: string, init?: RequestInit) => {
    if (route.endsWith("/send")) {
      enviar(JSON.parse(String(init?.body)));
      return new Response(null, {status: 204});
    }
    if (route.endsWith("/interrupt")) return new Response(null, {status: 204});
    return Response.json({events, running: true, dropped: false});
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
  DictadoPrueba.disponible.mockReset();
  DictadoPrueba.install.mockReset();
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

it.each(["cancelado", "oculto"])("conserva el borrador ante %s y descarta eventos tardíos", async causa => {
  const enviar = simularChat();
  const renderizado = render(chat());
  const mensaje = await screen.findByRole<HTMLTextAreaElement>("textbox", {name: "Mensaje"});
  fireEvent.change(mensaje, {target: {value: "Queda editable"}});
  const motor = await iniciar();
  act(() => motor.onresult?.({results: [resultado("no debe entrar")]}));
  const finTardio = motor.onend;
  if (causa === "oculto") renderizado.rerender(chat(false));
  else fireEvent.keyDown(mensaje, {key: "Escape"});
  act(() => finTardio?.());
  expect(motor.abort).toHaveBeenCalledTimes(1);
  expect(mensaje.value).toBe("Queda editable");
  expect(enviar).not.toHaveBeenCalled();
});

it.each(["audio-capture", "not-allowed", "stop"])("conserva los resultados finales si falla el motor (%s)", async causa => {
  const enviar = simularChat();
  render(chat());
  const mensaje = await screen.findByRole<HTMLTextAreaElement>("textbox", {name: "Mensaje"});
  fireEvent.change(mensaje, {target: {value: "Borrador"}});
  const motor = await iniciar();
  act(() => motor.onresult?.({results: [resultado("texto rescatado"), resultado("intermedio", false)]}));
  const finTardio = motor.onend;
  if (causa === "stop") {
    motor.stop.mockImplementationOnce(() => { throw new Error("Motor detenido"); });
    fireEvent.click(screen.getByRole("button", {name: "Terminar dictado"}));
  } else {
    act(() => motor.onerror?.({error: causa}));
  }
  act(() => finTardio?.());
  expect(motor.abort).toHaveBeenCalledTimes(1);
  expect(mensaje.value).toBe("Borrador texto rescatado");
  expect(enviar).not.toHaveBeenCalled();
  expect(screen.getByText(causa === "not-allowed" ? /no dio acceso al micrófono/ : /Se interrumpió el acceso al micrófono/)).toBeDefined();
});

it("da prioridad a cancelar el dictado con Escape aun fuera del compositor", async () => {
  simularChat([{sequence: 1, type: "turn.started"}]);
  render(<><button type="button">Fuera del compositor</button>{chat()}</>);
  await screen.findByRole("button", {name: "Interrumpir"});
  const motor = await iniciar();
  const fuera = screen.getByRole("button", {name: "Fuera del compositor"});
  fuera.focus();
  fireEvent.keyDown(fuera, {key: "Escape"});
  const interrupciones = () => vi.mocked(fetch).mock.calls.filter(([route]) => String(route).endsWith("/interrupt"));
  expect(motor.abort).toHaveBeenCalledTimes(1);
  expect(interrupciones()).toHaveLength(0);
  fireEvent.keyDown(fuera, {key: "Escape", repeat: true});
  expect(interrupciones()).toHaveLength(0);
  fireEvent.keyDown(fuera, {key: "Escape"});
  expect(interrupciones()).toHaveLength(1);
});

it.each(["downloadable", "downloading"])("pide consentimiento con el paquete %s y no inicia el micrófono al instalarlo", async disponibilidad => {
  const enviar = simularChat();
  DictadoPrueba.disponible.mockResolvedValueOnce(disponibilidad);
  let terminarInstalacion!: (listo: boolean) => void;
  DictadoPrueba.install.mockImplementationOnce(() => new Promise(resolver => { terminarInstalacion = resolver; }));
  render(chat());
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  const instalar = await screen.findByRole("button", {name: "Activar paquete de idioma", description: /Puede descargarlo si hace falta/});
  expect(DictadoPrueba.install).not.toHaveBeenCalled();
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
  fireEvent.click(instalar);
  expect(DictadoPrueba.install).toHaveBeenCalledExactlyOnceWith({langs: ["es-AR"], processLocally: true});
  expect(screen.getByText("Preparando el paquete de idioma…")).toBeDefined();
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
  await act(async () => terminarInstalacion(true));
  await screen.findByText(/El paquete de idioma está listo/);
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
  const motor = await iniciar();
  expect(motor.start).toHaveBeenCalledTimes(1);
  expect(enviar).not.toHaveBeenCalled();
});

it.each(["rechazo", "falla"])("permite volver a autorizar cuando falla la preparación del paquete (%s)", async causa => {
  simularChat();
  DictadoPrueba.disponible.mockResolvedValueOnce("downloadable");
  if (causa === "rechazo") DictadoPrueba.install.mockRejectedValueOnce(new DOMException("Denied", "NotAllowedError"));
  else DictadoPrueba.install.mockResolvedValueOnce(false);
  render(chat());
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  fireEvent.click(await screen.findByRole("button", {name: "Activar paquete de idioma"}));
  await screen.findByText(/No se pudo preparar el paquete/);
  expect(screen.getByRole<HTMLButtonElement>("button", {name: "Activar paquete de idioma"}).disabled).toBe(false);
  expect(DictadoPrueba.install).toHaveBeenCalledTimes(1);
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
});

it("explica que el dictado del teclado puede usar la nube cuando el motor local no está disponible", async () => {
  simularChat();
  DictadoPrueba.disponible.mockResolvedValueOnce("unavailable");
  render(chat());
  const mensaje = await screen.findByRole<HTMLTextAreaElement>("textbox", {name: "Mensaje"});
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  await screen.findByText(/dictado de tu teclado, que puede usar la nube/);
  expect(document.activeElement).toBe(mensaje);
  expect(screen.queryByRole("button", {name: "Activar paquete de idioma"})).toBeNull();
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
  expect(DictadoPrueba.install).not.toHaveBeenCalled();
});

it("ignora el resultado del paquete al cambiar de sesión", async () => {
  simularChat();
  DictadoPrueba.disponible.mockResolvedValueOnce("downloadable");
  let terminarInstalacion!: (listo: boolean) => void;
  DictadoPrueba.install.mockImplementationOnce(() => new Promise(resolver => { terminarInstalacion = resolver; }));
  const renderizado = render(chat());
  fireEvent.click(await screen.findByRole("button", {name: "Dictar"}));
  fireEvent.click(await screen.findByRole("button", {name: "Activar paquete de idioma"}));
  renderizado.rerender(chat(false));
  await act(async () => terminarInstalacion(true));
  renderizado.rerender(chat());
  expect(screen.queryByText(/El paquete de idioma está listo/)).toBeNull();
  expect(DictadoPrueba.solicitudes).toHaveLength(0);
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
