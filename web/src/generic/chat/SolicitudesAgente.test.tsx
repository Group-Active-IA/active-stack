import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../../i18n/idioma";
import { HerramientaPendiente, PreguntaPendiente, type SolicitudPregunta } from "./SolicitudesAgente";

afterEach(cleanup);

const vence = () => new Date(Date.now() + 60_000).toISOString();
const pregunta = (extra: Partial<SolicitudPregunta> = {}): SolicitudPregunta => ({
  kind: "question", id: "q1", tool: "AskUserQuestion", expiresAt: vence(),
  questions: [{question: "¿Qué color preferís?", header: "Color", options: [{label: "Rojo", description: "r"}, {label: "Azul"}]}], ...extra,
});

const montar = (ui: React.ReactElement) => render(<ProveedorIdioma inicial="es">{ui}</ProveedorIdioma>);

it("la pregunta muestra las opciones numeradas y envía la elegida, también con el teclado", async () => {
  const responder = vi.fn(async () => {});
  montar(<PreguntaPendiente solicitud={pregunta()} responder={responder} rechazar={async () => {}} />);
  expect(screen.getByText("1.")).toBeDefined();
  const enviar = screen.getByRole("button", {name: "Responder"}) as HTMLButtonElement;
  expect(enviar.disabled).toBe(true);
  fireEvent.keyDown(screen.getByRole("group", {name: /Qué color/}), {key: "2"});
  expect(enviar.disabled).toBe(false);
  fireEvent.click(enviar);
  await vi.waitFor(() => expect(responder).toHaveBeenCalledWith("q1", {"¿Qué color preferís?": "Azul"}));
});

it("una respuesta propia reemplaza a las opciones", async () => {
  const responder = vi.fn(async () => {});
  montar(<PreguntaPendiente solicitud={pregunta()} responder={responder} rechazar={async () => {}} />);
  fireEvent.click(screen.getByRole("radio", {name: /Rojo/}));
  fireEvent.change(screen.getByRole("textbox", {name: /Otra respuesta/}), {target: {value: "Verde"}});
  fireEvent.click(screen.getByRole("button", {name: "Responder"}));
  await vi.waitFor(() => expect(responder).toHaveBeenCalledWith("q1", {"¿Qué color preferís?": "Verde"}));
});

it("la selección múltiple junta las opciones y «No responder» rechaza", async () => {
  const responder = vi.fn(async () => {});
  const rechazar = vi.fn(async () => {});
  const multiple = pregunta({questions: [{question: "¿Cuáles?", multiSelect: true, options: [{label: "A"}, {label: "B"}]}]});
  montar(<PreguntaPendiente solicitud={multiple} responder={responder} rechazar={rechazar} />);
  fireEvent.click(screen.getByRole("checkbox", {name: /A/}));
  fireEvent.click(screen.getByRole("checkbox", {name: /B/}));
  fireEvent.click(screen.getByRole("button", {name: "Responder"}));
  await vi.waitFor(() => expect(responder).toHaveBeenCalledWith("q1", {"¿Cuáles?": "A, B"}));
  cleanup();
  montar(<PreguntaPendiente solicitud={pregunta()} responder={responder} rechazar={rechazar} />);
  fireEvent.click(screen.getByRole("button", {name: "No responder"}));
  await vi.waitFor(() => expect(rechazar).toHaveBeenCalledWith("q1"));
});

it("una pregunta vencida no se puede responder", () => {
  montar(<PreguntaPendiente solicitud={pregunta({expiresAt: new Date(Date.now() - 1000).toISOString()})} responder={async () => {}} rechazar={async () => {}} />);
  expect((screen.getByRole("button", {name: "Responder"}) as HTMLButtonElement).disabled).toBe(true);
});

it("la herramienta MCP muestra su nombre y sus parámetros antes de permitirla", async () => {
  const decidir = vi.fn(async () => {});
  montar(<HerramientaPendiente solicitud={{kind: "tool", id: "m1", tool: "mcp__calendar__crear", input: '{"titulo":"Reunión"}', expiresAt: vence()}} decidir={decidir} />);
  expect(screen.getByText("mcp__calendar__crear")).toBeDefined();
  expect(screen.getByText(/"titulo": "Reunión"/)).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name: "Aprobar"}));
  await vi.waitFor(() => expect(decidir).toHaveBeenCalledWith("m1", "allow"));
});

it("un comando de Bash se muestra como comando, no como JSON", () => {
  montar(<HerramientaPendiente solicitud={{kind: "tool", id: "b1", tool: "Bash", input: '{"command":"npm test","description":"Corre las pruebas"}', expiresAt: vence()}} decidir={async () => {}} />);
  expect(screen.getByText("El agente quiere ejecutar un comando")).toBeDefined();
  expect(screen.getByText("npm test")).toBeDefined();
  expect(screen.getByText("Corre las pruebas")).toBeDefined();
});

it("ofrece permitir en la sesión y siempre solo cuando el agente puede recordar la regla", async () => {
  const decidir = vi.fn(async () => {});
  const { unmount } = montar(<HerramientaPendiente solicitud={{kind: "tool", id: "b2", tool: "Bash", input: '{"command":"npm test"}', expiresAt: vence()}} decidir={decidir} />);
  expect(screen.queryByRole("button", {name: "Permitir siempre"})).toBeNull();
  unmount();
  montar(<HerramientaPendiente recordar solicitud={{kind: "tool", id: "b3", tool: "Bash", input: '{"command":"npm test"}', expiresAt: vence()}} decidir={decidir} />);
  expect(screen.getByRole("button", {name: "Permitir en esta sesión"})).toBeTruthy();
  fireEvent.click(screen.getByRole("button", {name: "Permitir siempre"}));
  await waitFor(() => expect(decidir).toHaveBeenCalledWith("b3", "allow_always"));
});
