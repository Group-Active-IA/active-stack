import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { SesionesTerminal } from "./SesionesTerminal";

vi.mock("./TerminalViewport", () => ({
  TerminalViewport: () => null,
  TerminalMedicion: () => null,
  medirTerminal: async () => ({columns: 74, rows: 29}),
}));

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

const perfil = {chat:true, approvals:false, diff:false};
const listado = {
  supported:true, programs:[{id:"claude",name:"Claude"}], chatDrivers:{claude:perfil}, sessions:[],
  models:{claude:["opus","sonnet"]}, efforts:{claude:["low","high","max"]},
};
const chat = {id:"chat", running:true, events:[], dropped:false,
  session:{id:"chat", projectId:"project", directory:"/project", agent:"claude", agentName:"Claude", running:true},
  details:{model:"opus", effort:"low"}};

function servidor(configuracion: Response = new Response(null, {status:204})) {
  const fetcher = vi.fn(async (route: string, _init?: RequestInit) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json(listado);
    if (route.includes("/chat/config")) return configuracion;
    if (route.includes("/start") || route.includes("/events?")) return Response.json(chat);
    return new Response(null, {status:204});
  });
  vi.stubGlobal("fetch", fetcher);
  return fetcher;
}

async function abrirChat() {
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  fireEvent.change(screen.getByLabelText("Interfaz de sesión"), {target:{value:"chat"}});
  fireEvent.click(await screen.findByText("Más opciones"));
  fireEvent.change(screen.getByLabelText("Esfuerzo"), {target:{value:"high"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await screen.findByText("Cambiar modelo o esfuerzo");
}

it("starts a Claude chat with the effort the person picked", async () => {
  const fetcher = servidor();
  await abrirChat();
  const inicio = fetcher.mock.calls.find(([route]) => String(route).includes("/chat/start"));
  expect(JSON.parse((inicio?.[1] as RequestInit).body as string)).toMatchObject({agent:"claude", effort:"high"});
});

it("changes the model and the effort of the open chat without starting another one", async () => {
  const fetcher = servidor();
  await abrirChat();
  fireEvent.click(screen.getByText("Cambiar modelo o esfuerzo"));
  const aplicar = screen.getByRole("button", {name:"Aplicar"});
  expect((aplicar as HTMLButtonElement).disabled).toBe(true);
  const [modelo, esfuerzo] = screen.getAllByRole("combobox").slice(-2);
  fireEvent.change(modelo, {target:{value:"sonnet"}});
  fireEvent.change(esfuerzo, {target:{value:"max"}});
  fireEvent.click(aplicar);
  await screen.findByText("Cambio aplicado.");
  const cambio = fetcher.mock.calls.find(([route]) => String(route).includes("/chat/config"));
  expect(JSON.parse((cambio?.[1] as RequestInit).body as string)).toEqual({projectId:"project", id:"chat", model:"sonnet", effort:"max"});
  expect(fetcher.mock.calls.filter(([route]) => String(route).includes("/chat/start"))).toHaveLength(1);
});

it("says so when the agent refuses and keeps the controls usable", async () => {
  servidor(new Response(null, {status:409}));
  await abrirChat();
  fireEvent.click(screen.getByText("Cambiar modelo o esfuerzo"));
  const [modelo] = screen.getAllByRole("combobox").slice(-2);
  fireEvent.change(modelo, {target:{value:"sonnet"}});
  fireEvent.click(screen.getByRole("button", {name:"Aplicar"}));
  await screen.findByText("El agente está respondiendo. Probá cuando termine.");
  await waitFor(() => expect((screen.getByRole("button", {name:"Aplicar"}) as HTMLButtonElement).disabled).toBe(false));
});
