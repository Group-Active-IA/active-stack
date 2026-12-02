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
    {id:"team-mode",status:"in_progress",action:"team",required:true,skill:"active-orchestrator",
      purpose:"Define the team",requirements:"Local roadmap",variants:["new","reuse"]},
    {id:"memory-policy",status:"deferred",action:"memory"},
    {id:"roadmap",status:"pending",action:null},
  ],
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
    expect(await screen.findByText("En curso")).toBeDefined();
    expect(screen.getByText("Diferida")).toBeDefined();
    const equipo = screen.getByRole("region", {name:"Modo de equipo"});
    expect(within(equipo).getByText("Define the team")).toBeDefined();
    expect(within(equipo).getByText("Local roadmap")).toBeDefined();
    expect(within(equipo).getByText("Obligatoria")).toBeDefined();
    expect(within(equipo).getByText("active-orchestrator")).toBeDefined();
    expect(within(equipo).getByText("reuse")).toBeDefined();
    const roadmap = screen.getByRole("region", {name:"Roadmap"});
    expect(within(roadmap).queryByRole("button")).toBeNull();
    expect(within(roadmap).getByText(/no tiene un pedido individual/)).toBeDefined();
    fireEvent.click(within(equipo).getByRole("button", {name:"Revisar pedido"}));
    expect(await screen.findByText("$active-orchestrator team")).toBeDefined();
    const pedido = within(screen.getByRole("dialog"));
    expect(pedido.getByText(proyecto.name)).toBeDefined();
    expect(pedido.getByText(proyecto.path)).toBeDefined();
    expect(pedir).toHaveBeenCalledTimes(2);
    expect(JSON.parse(pedir.mock.calls[1]?.[1]?.body)).toEqual({ phase:"team-mode",agent:"codex",confirmed:false });
    fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/demo/sesiones"));
    expect(sessionStorage.getItem("active-stack.terminal-selection.demo")).toBe("session-id");
    expect(JSON.parse(pedir.mock.calls[2]?.[1]?.body)).toEqual({ phase:"team-mode",agent:"codex",confirmed:true,columns:74,rows:29 });
  });

  it("deja visible el pedido en clientes sin terminal", async () => {
    const pedir = vi.fn().mockResolvedValueOnce(Response.json(plan))
      .mockResolvedValueOnce(Response.json({command:"/active-orchestrator:team",launchable:false}));
    render(<ProveedorIdioma inicial="es"><FundacionProyecto proyecto={proyecto} enviar={pedir}/></ProveedorIdioma>);
    fireEvent.change(await screen.findByLabelText("Agente para las fases"),{target:{value:"antigravity"}});
    const memoria = screen.getByRole("region", {name:"Política de memoria"});
    fireEvent.click(within(memoria).getByRole("button",{name:"Revisar pedido"}));
    expect(await screen.findByText("/active-orchestrator:team")).toBeDefined();
    expect(screen.queryByRole("button",{name:"Abrir terminal"})).toBeNull();
    fireEvent.click(screen.getByRole("button",{name:"Volver"}));
    expect(pedir).toHaveBeenCalledTimes(2);
    expect(JSON.parse(pedir.mock.calls[1]?.[1]?.body)).toEqual({ phase:"memory-policy",agent:"antigravity",confirmed:false });
  });
});
