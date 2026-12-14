import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { FundacionProyecto } from "./FundacionProyecto";

vi.mock("./TerminalViewport", () => ({ TerminalMedicion: () => null, medirTerminal: async () => ({columns:74, rows:29}) }));

const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
const close = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "close");
beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value(this: HTMLDialogElement) { this.open = false; } },
  });
});
afterEach(() => {
  cleanup();
  if (showModal) Object.defineProperty(HTMLDialogElement.prototype, "showModal", showModal);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  if (close) Object.defineProperty(HTMLDialogElement.prototype, "close", close);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  sessionStorage.clear();
  location.hash = "";
});

const proyecto = { id: "demo", name: "Proyecto de ejemplo", path: "/proyectos/demo" };
const plan = {
  status: "available", version: 5, step: "team-mode",
  phases: [
    {id:"team-mode",status:"in_progress",display:"in_progress",requestable:true,action:"team",required:true,skill:"active-orchestrator",
      purpose:"Define the team",requirements:"Local roadmap",variants:["new","reuse"],variant:"new",
      artifacts:[{path:".active-stack/team.json",present:false}],blockedBy:[]},
    {id:"memory-policy",status:"deferred",display:"skipped",requestable:true,action:"memory",blockedBy:[],artifacts:[]},
    {id:"roadmap",status:"pending",display:"missing",action:null,requestable:false,blockedBy:[],artifacts:[]},
    {id:"agents",status:"pending",display:"blocked",action:"rules",requestable:false,blockedBy:["kb","roadmap"],artifacts:[]},
  ],
  route:"foundation", progress:{requiredPresent:1,requiredTotal:4,optionalPresent:0,optionalTotal:6},
  agents: [
    {id:"codex",name:"Codex",launchable:true},
    {id:"antigravity",name:"Antigravity",launchable:false},
  ],
};

describe("Fundación", () => {
  it("muestra las decisiones registradas y abre la sesión solamente tras la confirmación", async () => {
    const pedir = vi.fn()
      .mockResolvedValueOnce(Response.json(plan))
      .mockResolvedValueOnce(Response.json({command:"$active-orchestrator team",launchable:true}))
      .mockResolvedValueOnce(Response.json({command:"$active-orchestrator team",launchable:true,session:{id:"session-id"}}));
    render(<ProveedorIdioma inicial="es"><FundacionProyecto proyecto={proyecto} enviar={pedir}/></ProveedorIdioma>);
    expect((await screen.findAllByText("En curso")).length).toBeGreaterThan(0);
    expect(screen.getByText("Omitida")).toBeDefined();
    expect(screen.getByText("1 de 4 obligatorias")).toBeDefined();
    const equipo = screen.getByRole("region", {name:"Modo de equipo"});
    expect(within(equipo).getByText(/Define el equipo y el reparto/)).toBeDefined();
    expect(within(equipo).getByText("Necesita el roadmap.")).toBeDefined();
    expect(within(equipo).getByLabelText("Archivos de la fase").textContent).toContain(".active-stack/team.json");
    expect(within(equipo).getByText("falta")).toBeDefined();
    expect(within(equipo).getByText("Obligatoria")).toBeDefined();
    expect(within(equipo).getByText("active-orchestrator")).toBeDefined();
    expect(within(equipo).getByText("reuse")).toBeDefined();
    const roadmap = screen.getByRole("region", {name:"Roadmap"});
    expect(within(roadmap).queryByRole("button")).toBeNull();
    expect(within(roadmap).getByText(/no tiene un pedido individual/)).toBeDefined();
    const agentes = screen.getByRole("region", {name:"Instrucciones de agentes"});
    expect(within(agentes).getByText("Bloqueada")).toBeDefined();
    expect(within(agentes).getByText("Necesita primero: Base de conocimiento, Roadmap")).toBeDefined();
    expect((within(agentes).getByRole("button", {name:"Pedir esta fase"}) as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(within(equipo).getByRole("button", {name:"Retomar"}));
    expect(await screen.findByText("$active-orchestrator team")).toBeDefined();
    const pedido = within(screen.getByRole("dialog"));
    expect(pedido.getByText(proyecto.name)).toBeDefined();
    expect(pedido.getByText(proyecto.path)).toBeDefined();
    expect(pedir).toHaveBeenCalledTimes(2);
    expect(JSON.parse(pedir.mock.calls[1]?.[1]?.body)).toEqual({ phase:"team-mode",agent:"codex",confirmed:false });
    fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/demo/sesiones"));
    expect(sessionStorage.getItem("active-stack.terminal-selection.demo")).toBe("session-id");
    expect(sessionStorage.getItem("active-stack.fundacion.pedidos.demo")).toBe('{"team-mode":"session-id"}');
    expect(JSON.parse(pedir.mock.calls[2]?.[1]?.body)).toEqual({ phase:"team-mode",agent:"codex",confirmed:true,columns:74,rows:29 });
  });

  it("deja visible el pedido en clientes sin terminal", async () => {
    const pedir = vi.fn().mockResolvedValueOnce(Response.json(plan))
      .mockResolvedValueOnce(Response.json({command:"/active-orchestrator:team",launchable:false}));
    render(<ProveedorIdioma inicial="es"><FundacionProyecto proyecto={proyecto} enviar={pedir}/></ProveedorIdioma>);
    fireEvent.change(await screen.findByLabelText("Agente para las fases"),{target:{value:"antigravity"}});
    const memoria = screen.getByRole("region", {name:"Política de memoria"});
    fireEvent.click(within(memoria).getByRole("button",{name:"Pedir igual"}));
    expect(await screen.findByText("/active-orchestrator:team")).toBeDefined();
    expect(screen.queryByRole("button",{name:"Abrir terminal"})).toBeNull();
    fireEvent.click(screen.getByRole("button",{name:"Volver"}));
    expect(pedir).toHaveBeenCalledTimes(2);
    expect(JSON.parse(pedir.mock.calls[1]?.[1]?.body)).toEqual({ phase:"memory-policy",agent:"antigravity",confirmed:false });
  });

  it("sin fundación registrada ofrece ruta directa y montar, sin acciones por fase", async () => {
    const pedir = vi.fn().mockResolvedValueOnce(Response.json({
      status:"unavailable", route:"none", agents:plan.agents,
      phases:[{id:"kb",status:"unrecorded",display:"missing",action:"kb",required:true,requestable:false,blockedBy:[],artifacts:[]}],
    })).mockResolvedValueOnce(Response.json({command:"$active-orchestrator init",launchable:true}));
    render(<ProveedorIdioma inicial="es"><FundacionProyecto proyecto={proyecto} enviar={pedir}/></ProveedorIdioma>);
    expect((await screen.findAllByText("Sin fundación registrada")).length).toBeGreaterThan(0);
    expect(screen.getByText("Ruta directa")).toBeDefined();
    expect(within(screen.getByRole("region", {name:"Base de conocimiento"})).queryByRole("button")).toBeNull();
    fireEvent.click(screen.getByRole("button", {name:"Pedir montar la fundación"}));
    expect(await screen.findByText("$active-orchestrator init")).toBeDefined();
    expect(JSON.parse(pedir.mock.calls[1]?.[1]?.body)).toEqual({ phase:"init",agent:"codex",confirmed:false });
  });
});

describe("Fundación: abrir el pedido en el chat", () => {
  const sesiones = () => Response.json({sessions:[], chatDrivers:{claude:{chat:true}}});
  const inicio = {...plan, agents:[{id:"claude",name:"Claude Code",launchable:true}]};
  const cuerpos = (fetcher: ReturnType<typeof vi.fn>) => fetcher.mock.calls
    .filter(([ruta, init]) => String(ruta).includes("/chat") && init?.method === "POST")
    .map(([, init]) => JSON.parse(String(init?.body)));

  async function abrirPedido(respuestas: (intento: number) => Response) {
    let intento = 0;
    const fetcher = vi.fn(async (ruta: RequestInfo | URL, init?: RequestInit) => {
      if (String(ruta).includes("/chat") && init?.method === "POST") return respuestas(++intento);
      return sesiones();
    });
    vi.stubGlobal("fetch", fetcher);
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json(inicio))
      .mockResolvedValueOnce(Response.json({command:"/active-orchestrator init",launchable:true}));
    render(<ProveedorIdioma inicial="es"><FundacionProyecto proyecto={proyecto} enviar={enviar}/></ProveedorIdioma>);
    const equipo = await screen.findByRole("region", {name:"Modo de equipo"});
    fireEvent.click(within(equipo).getByRole("button", {name:"Retomar"}));
    fireEvent.click(await screen.findByRole("button", {name:"Abrir en chat"}));
    expect(await screen.findByText(/ejecuta hooks del repo y reglas locales/)).toBeDefined();
    return fetcher;
  }
  const abierto = () => Response.json({id:"chat-id", agent:"claude"});
  const sinConfirmar = (intento: number) => intento === 1 ? Response.json({code:"confirm_hooks"}, {status:409}) : abierto();

  afterEach(() => vi.unstubAllGlobals());

  it("pide confirmar los hooks y abre el chat con la confirmación", async () => {
    const fetcher = await abrirPedido(sinConfirmar);
    fireEvent.click(screen.getByRole("button", {name:"Confirmar y abrir"}));
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/demo/sesiones?chat=chat-id"));
    expect(cuerpos(fetcher)[1]).toMatchObject({confirmHooks:true});
    expect(JSON.parse(sessionStorage.getItem("active-stack.chat-inicial.demo")!)).toEqual({id:"chat-id", texto:"/active-orchestrator init"});
  });

  it("permite abrir el chat sin hooks", async () => {
    const fetcher = await abrirPedido(sinConfirmar);
    fireEvent.click(screen.getByRole("button", {name:"Abrir sin hooks"}));
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/demo/sesiones?chat=chat-id"));
    expect(cuerpos(fetcher)[1]).toMatchObject({hooks:false});
  });
});
