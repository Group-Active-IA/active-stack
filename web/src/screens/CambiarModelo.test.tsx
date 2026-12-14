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
  await screen.findByRole("button", {name: /^Elegir modelo/});
}

function elegir(selector: string, opcion: string) {
  fireEvent.click(screen.getByRole("button", {name:new RegExp("^Elegir "+selector.toLowerCase())}));
  fireEvent.click(screen.getByRole("menuitemradio", {name:opcion}));
}

const cuerpo = (fetcher: ReturnType<typeof servidor>, ruta: string) => {
  const llamada = fetcher.mock.calls.find(([route]) => String(route).includes(ruta));
  return JSON.parse((llamada?.[1] as RequestInit).body as string);
};

it("starts a Claude chat with the effort the person picked", async () => {
  const fetcher = servidor();
  await abrirChat();
  expect(cuerpo(fetcher, "/chat/start")).toMatchObject({agent:"claude", effort:"high"});
});

it("puts the model and the effort next to the message box and applies each pick at once", async () => {
  const fetcher = servidor();
  await abrirChat();
  const modelo = screen.getByRole("button", {name: /^Elegir modelo/});
  const esfuerzo = screen.getByRole("button", {name: /^Elegir esfuerzo/});
  expect(modelo.textContent).toContain("Opus");
  expect(esfuerzo.textContent).toContain("Bajo");
  expect(modelo.closest("form")?.contains(screen.getByRole("textbox", {name:"Mensaje"}))).toBe(true);
  elegir("Modelo", "Sonnet");
  await waitFor(() => expect(cuerpo(fetcher, "/chat/config")).toEqual({projectId:"project", id:"chat", model:"sonnet"}));
  elegir("Esfuerzo", "Máximo");
  await waitFor(() => expect(fetcher.mock.calls.filter(([route]) => String(route).includes("/chat/config"))).toHaveLength(2));
  expect(JSON.parse((fetcher.mock.calls.filter(([route]) => String(route).includes("/chat/config"))[1][1] as RequestInit).body as string))
    .toEqual({projectId:"project", id:"chat", effort:"max"});
  expect(fetcher.mock.calls.filter(([route]) => String(route).includes("/chat/start"))).toHaveLength(1);
});

it("opens a menu styled like the permissions one, marks the current value and closes with Escape", async () => {
  servidor();
  await abrirChat();
  const esfuerzo = screen.getByRole("button", {name: /^Elegir esfuerzo/});
  fireEvent.click(esfuerzo);
  expect(esfuerzo.getAttribute("aria-expanded")).toBe("true");
  expect(screen.getByRole("menuitemradio", {name:"Bajo"}).getAttribute("aria-checked")).toBe("true");
  expect(screen.getByRole("menuitemradio", {name:"Alto"}).getAttribute("aria-checked")).toBe("false");
  fireEvent.keyDown(screen.getByRole("menu"), {key:"Escape"});
  expect(screen.queryByRole("menu")).toBeNull();
});

it("does not repeat the picker in the context strip for a chat", async () => {
  servidor();
  await abrirChat();
  expect(screen.queryByText("Cambiar modelo o esfuerzo")).toBeNull();
});

it("says so when the agent is busy and keeps the shown value", async () => {
  servidor(new Response(null, {status:409}));
  await abrirChat();
  elegir("Modelo", "Sonnet");
  await screen.findByText("El agente está respondiendo. Probá cuando termine.");
  expect(screen.getByRole("button", {name: /^Elegir modelo/}).textContent).toContain("Opus");
});
