import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../../i18n/idioma";
import { HerramientaPendiente, PlanPendiente, PreguntaPendiente, type SolicitudPlan, type SolicitudPregunta } from "./SolicitudesAgente";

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
  montar(<HerramientaPendiente recordar solicitud={{kind: "tool", id: "b3", tool: "Bash", input: '{"command":"npm test"}', rule: "Bash(npm test)", alwaysPersists: true, expiresAt: vence()}} decidir={decidir} />);
  expect(screen.getByRole("button", {name: "Permitir en esta sesión"})).toBeTruthy();
  fireEvent.click(screen.getByRole("button", {name: "Permitir siempre"}));
  await waitFor(() => expect(decidir).toHaveBeenCalledWith("b3", "allow_always"));
});

it("sin regla que guardar (un comando de varias líneas) solo ofrece aprobar o rechazar", () => {
  montar(<HerramientaPendiente recordar solicitud={{kind: "tool", id: "b4", tool: "Bash", input: '{"command":"git add -A\\ngit commit -m x"}', alwaysPersists: true, expiresAt: vence()}} decidir={async () => {}} />);
  expect(screen.queryByRole("button", {name: "Permitir en esta sesión"})).toBeNull();
  expect(screen.queryByRole("button", {name: "Permitir siempre"})).toBeNull();
  expect(screen.getByRole("button", {name: "Aprobar"})).toBeTruthy();
  expect(screen.getByRole("button", {name: "Rechazar"})).toBeTruthy();
});

it("la búsqueda, la página, la habilidad y el cuaderno se muestran con sus datos y no como JSON", () => {
  const casos: [string, string, string, string | RegExp][] = [
    ["WebSearch", '{"query":"precio del dólar hoy"}', "El agente quiere buscar en la web", "precio del dólar hoy"],
    ["WebFetch", '{"url":"https://example.com/a","prompt":"resumí la nota"}', "El agente quiere abrir una página de internet", "https://example.com/a"],
    ["Skill", '{"skill":"emil-design-eng","args":"revisar"}', "El agente quiere usar una habilidad", "emil-design-eng revisar"],
    ["NotebookEdit", '{"notebook_path":"n.ipynb","new_source":"print(1)","edit_mode":"insert"}', "El agente quiere modificar un cuaderno", /n\.ipynb \(insert\)/],
  ];
  for (const [tool, input, titulo, dato] of casos) {
    const { unmount } = montar(<HerramientaPendiente recordar solicitud={{kind: "tool", id: tool, tool, input, rule: tool, alwaysPersists: true, expiresAt: vence()}} decidir={async () => {}} />);
    expect(screen.getByText(titulo)).toBeDefined();
    expect(screen.getByText(dato)).toBeDefined();
    // Un cuaderno se aprueba cada vez: no ofrece recordar la regla.
    expect(screen.queryByRole("button", {name: /siempre/i}) === null).toBe(tool === "NotebookEdit");
    unmount();
  }
});

it("el plan se muestra en markdown y se aprueba o se sigue planificando", async () => {
  const decidir = vi.fn(async () => {});
  const plan: SolicitudPlan = {kind: "plan", id: "p1", tool: "ExitPlanMode", expiresAt: vence(), plan: "## Pasos\n\n1. Hacer **algo**\n\n![x](https://malo.example/i.png)"};
  montar(<PlanPendiente solicitud={plan} decidir={decidir} />);
  expect(screen.getByRole("heading", {name: "Pasos"})).toBeDefined();
  expect(screen.getByText("algo").tagName).toBe("STRONG");
  expect(document.querySelector("img")).toBeNull();
  fireEvent.click(screen.getByRole("button", {name: "Aprobar plan"}));
  await vi.waitFor(() => expect(decidir).toHaveBeenCalledWith("p1", "allow"));
  cleanup();
  montar(<PlanPendiente solicitud={{...plan, planTruncated: true}} decidir={decidir} />);
  expect(screen.getByText(/recortado/)).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name: "Seguir planificando"}));
  await vi.waitFor(() => expect(decidir).toHaveBeenCalledWith("p1", "deny"));
});

it("muestra la regla exacta que se guarda y oculta «siempre» si no se conserva", () => {
  const base = {kind: "tool" as const, id: "r1", tool: "Bash", input: '{"command":"git status"}', rule: "Bash(git status:*)", expiresAt: vence()};
  const { unmount } = montar(<HerramientaPendiente recordar solicitud={base} decidir={async () => {}} />);
  expect(screen.getByText("Bash(git status:*)")).toBeTruthy();
  expect(screen.queryByRole("button", {name: "Permitir siempre"})).toBeNull();
  expect(screen.getByText(/«siempre» no se conserva/)).toBeTruthy();
  unmount();
  montar(<HerramientaPendiente recordar solicitud={{...base, alwaysPersists: true}} decidir={async () => {}} />);
  expect(screen.getByRole("button", {name: "Permitir siempre"})).toBeTruthy();
});
