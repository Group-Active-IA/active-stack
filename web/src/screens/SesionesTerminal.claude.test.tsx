import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { SesionesTerminal } from "./SesionesTerminal";

vi.mock("./TerminalViewport", () => ({
  TerminalViewport: () => null,
  TerminalMedicion: () => null,
  medirTerminal: async () => ({columns: 74, rows: 29}),
}));

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

const perfil = {chat:true, approvals:true, diff:true};
const guardada = "0b8a2c1e-6f3d-4a5b-9c7e-123456789abc";
const chat = {id:"chat", running:true, events:[], dropped:false,
  session:{id:"chat", projectId:"project", directory:"/project", agent:"claude", agentName:"Claude", running:true}};

function preparar(ajustes: object, inicio: (n: number) => Response, workspace?: object) {
  let arranques = 0;
  const fetcher = vi.fn(async (route: string, _init?: RequestInit) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({
      supported:true, programs:[{id:"claude",name:"Claude"}], chatDrivers:{claude:perfil}, sessions:[], workspace});
    if (route.startsWith("/api/v1/chat/project")) return Response.json(ajustes);
    if (route.startsWith("/api/v1/chat/transcripts")) return Response.json({transcripts:[{id:guardada, modified:"2026-12-09T10:00:00Z"}]});
    if (route === "/api/v1/chat/start") return inicio(++arranques);
    if (route.includes("/events?")) return Response.json(chat);
    return new Response(null, {status:204});
  });
  vi.stubGlobal("fetch", fetcher);
  return fetcher;
}

function cuerpos(fetcher: ReturnType<typeof preparar>) {
  return fetcher.mock.calls.filter(([r]) => r === "/api/v1/chat/start").map(([, init]) => JSON.parse(String(init?.body)));
}

async function abrirFormulario() {
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  fireEvent.change(screen.getByLabelText("Interfaz de sesión"), {target:{value:"chat"}});
}

it("keeps hooks on by default and saves nothing unless asked", async () => {
  const fetcher = preparar({hooks:true, hooksConfirmed:true, available:true}, () => Response.json(chat));
  await abrirFormulario();
  const hooks = await screen.findByLabelText(/Ejecutar hooks del repo/);
  expect((hooks as HTMLInputElement).checked).toBe(true);
  expect((screen.getByLabelText(/Guardar la conversación/) as HTMLInputElement).checked).toBe(false);
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await waitFor(() => expect(cuerpos(fetcher)).toHaveLength(1));
  expect(cuerpos(fetcher)[0]).not.toHaveProperty("persist");
  expect(cuerpos(fetcher)[0]).not.toHaveProperty("hooks");
});

it("warns that the conversation is saved in ~/.claude and resumes a saved one", async () => {
  const fetcher = preparar({hooks:true, hooksConfirmed:true, available:true}, () => Response.json(chat));
  await abrirFormulario();
  fireEvent.click(await screen.findByLabelText(/Guardar la conversación/));
  expect(await screen.findByText(/se guarda en ~\/\.claude/)).toBeDefined();
  const lista = await screen.findByLabelText("Retomar una conversación anterior");
  fireEvent.change(lista, {target:{value:guardada}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await waitFor(() => expect(cuerpos(fetcher)).toHaveLength(1));
  expect(cuerpos(fetcher)[0]).toMatchObject({resumeId:guardada});
});

it("asks once to confirm hooks and local rules, and can open without them", async () => {
  const fetcher = preparar({hooks:true, hooksConfirmed:false, available:true},
    n => n === 1 ? Response.json({code:"confirm_hooks"}, {status:409}) : Response.json(chat));
  await abrirFormulario();
  await screen.findByLabelText(/Ejecutar hooks del repo/);
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  expect(await screen.findByText(/ejecuta hooks del repo y reglas locales/)).toBeDefined();
  await act(async () => { fireEvent.click(screen.getByRole("button", {name:"Abrir sin hooks"})); });
  await waitFor(() => expect(cuerpos(fetcher)).toHaveLength(2));
  expect(cuerpos(fetcher)[1]).toMatchObject({hooks:false});
});

it("sends the explicit confirmation when the person accepts", async () => {
  const fetcher = preparar({hooks:true, hooksConfirmed:false, available:true},
    n => n === 1 ? Response.json({code:"confirm_hooks"}, {status:409}) : Response.json(chat));
  await abrirFormulario();
  await screen.findByLabelText(/Ejecutar hooks del repo/);
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await screen.findByText(/ejecuta hooks del repo y reglas locales/);
  fireEvent.click(screen.getByRole("button", {name:"Confirmar y abrir"}));
  await waitFor(() => expect(cuerpos(fetcher)).toHaveLength(2));
  expect(cuerpos(fetcher)[1]).toMatchObject({confirmHooks:true});
});

it("resumes a saved conversation in the current folder even when a separate one was preselected", async () => {
  const fetcher = preparar({hooks:true, hooksConfirmed:true, available:true}, () => Response.json(chat),
    {directory:"/project", branch:"main", shared:1, createAllowed:true});
  await abrirFormulario();
  fireEvent.click(await screen.findByLabelText(/Guardar la conversación/));
  fireEvent.change(await screen.findByLabelText("Retomar una conversación anterior"), {target:{value:guardada}});
  expect(await screen.findByText(/usa la carpeta actual del proyecto/)).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await waitFor(() => expect(cuerpos(fetcher)).toHaveLength(1));
  expect(cuerpos(fetcher)[0]).toMatchObject({resumeId:guardada, directoryChoice:"current"});
});

it("lists the saved Claude conversations without asking to save this one, and resumes one", async () => {
  const fetcher = preparar({hooks:true, hooksConfirmed:true, available:true}, () => Response.json(chat));
  await abrirFormulario();
  expect((screen.getByLabelText(/Guardar la conversación/) as HTMLInputElement).checked).toBe(false);
  const lista = await screen.findByLabelText("Retomar una conversación anterior");
  expect(screen.queryByText(/se guarda en ~\/\.claude/)).toBeNull();
  fireEvent.change(lista, {target:{value:guardada}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await waitFor(() => expect(cuerpos(fetcher)).toHaveLength(1));
  expect(cuerpos(fetcher)[0]).toMatchObject({resumeId:guardada});
  expect(cuerpos(fetcher)[0]).not.toHaveProperty("persist");
});
