import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { SesionesTerminal } from "./SesionesTerminal";

const perfil = {chat:true, approvals:true, diff:true, broadPermissions:true};

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

async function selectChat() {
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  fireEvent.change(screen.getByLabelText("Interfaz de sesión"), {target:{value:"chat"}});
  const start = screen.getByRole("button", {name:"Abrir terminal"});
  fireEvent.click(start);
}

it("shows driver-reported model details without keying chat on the name of the agent", async () => {
  const first = {id:"chat", running:true, events:[], dropped:false,
    details:{provider:"fixture-provider", model:"fixture-model", protocol:"ACP 1"}};
  const fetcher = vi.fn(async (route: string) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({
      supported:true, programs:[{id:"unfamiliar",name:"Agent Fixture"}], chatDrivers:{unfamiliar:perfil}, sessions:[],
    });
    if (route.includes("/start") || route.includes("/events?")) return Response.json(first);
    return new Response(null, {status:204});
  });
  vi.stubGlobal("fetch", fetcher);
  await selectChat();
  expect(await screen.findByText("fixture-provider")).toBeDefined();
  expect(screen.getByText("fixture-model")).toBeDefined();
  expect(screen.getByText("ACP 1")).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith("/api/v1/chat/start", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"unfamiliar",directoryChoice:"current",allowShared:false}),
  }));
});

it("returns to the selected terminal when chat cannot start", async () => {
  const fetcher = vi.fn(async (route: string) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({
      supported:true, programs:[{id:"opencode",name:"OpenCode"}], chatDrivers:{opencode:perfil}, sessions:[],
    });
    return new Response(null,{status:503});
  });
  vi.stubGlobal("fetch", fetcher);
  await selectChat();
  expect(await screen.findByRole("alert")).toBeDefined();
  expect(screen.queryByLabelText("Mensaje")).toBeNull();
  fireEvent.click(screen.getByRole("button",{name:"Abrir en terminal"}));
  expect((screen.getByLabelText("Agente detectado") as HTMLSelectElement).value).toBe("opencode");
  expect((screen.getByLabelText("Interfaz de sesión") as HTMLSelectElement).value).toBe("terminal");
});

it("explains a driver startup rejection without displaying raw driver text", async () => {
  vi.stubGlobal("fetch", vi.fn(async (route: string) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({
      supported:true, programs:[{id:"opencode",name:"OpenCode"}], chatDrivers:{opencode:perfil}, sessions:[],
    });
    return Response.json({code:"unavailable", reason:"agent_protocol", message:"raw driver stderr"}, {status:503});
  }));
  await selectChat();
  expect((await screen.findByRole("alert")).textContent).toContain("protocolo de chat compatible");
  expect(screen.queryByText("raw driver stderr")).toBeNull();
});

it("asks before explicitly closing a live chat", async () => {
  const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
  const close = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "close");
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: {configurable:true, value(this: HTMLDialogElement) { this.open = true; }},
    close: {configurable:true, value(this: HTMLDialogElement) { this.open = false; }},
  });
  try {
    const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
      if (route.startsWith("/api/v1/sessions?")) return Response.json({
        supported:true, programs:[{id:"codex",name:"Codex"}], chatDrivers:{codex:perfil}, sessions:[],
      });
      if (route.endsWith("/close")) return new Response(null, {status:204});
      return Response.json({id:"chat", running:true, events:[], dropped:false});
    });
    vi.stubGlobal("fetch", fetcher);
    await selectChat();
    await screen.findByLabelText("Mensaje");
    fireEvent.click(screen.getByRole("button", {name:"Cerrar chat"}));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", {name:"Cancelar"}));
    expect(fetcher.mock.calls.some(([route]) => route.endsWith("/close"))).toBe(false);
    fireEvent.click(screen.getByRole("button", {name:"Cerrar chat"}));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", {name:"Cerrar y olvidar"}));
    await waitFor(() => expect(screen.queryByLabelText("Mensaje")).toBeNull());
    expect(fetcher).toHaveBeenCalledWith("/api/v1/chat/close", expect.objectContaining({
      method:"POST", body:JSON.stringify({projectId:"project", id:"chat"}),
    }));
  } finally {
    if (showModal) Object.defineProperty(HTMLDialogElement.prototype, "showModal", showModal);
    else Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
    if (close) Object.defineProperty(HTMLDialogElement.prototype, "close", close);
    else Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
});
