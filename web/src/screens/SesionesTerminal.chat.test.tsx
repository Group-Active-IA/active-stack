import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { SesionesTerminal } from "./SesionesTerminal";

const perfil = {chat:true, approvals:true, diff:true, broadPermissions:true};

vi.mock("./TerminalViewport", () => ({
  TerminalViewport: () => null,
  TerminalMedicion: () => null,
  medirTerminal: async () => ({columns: 74, rows: 29}),
}));

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

async function selectChat() {
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  fireEvent.change(screen.getByLabelText("Interfaz de sesión"), {target:{value:"chat"}});
  const start = screen.getByRole("button", {name:"Abrir chat"});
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
    if (route === "/api/v1/sessions") return Response.json({id:"terminal", projectId:"project", directory:"/project",
      agent:"opencode", agentName:"OpenCode", mode:"SDD", running:true});
    return new Response(null,{status:409});
  });
  vi.stubGlobal("fetch", fetcher);
  await selectChat();
  expect((await screen.findByRole("alert")).textContent).toContain("conflicto");
  expect(screen.queryByLabelText("Mensaje")).toBeNull();
  expect(fetcher.mock.calls.some(([route]) => route === "/api/v1/sessions")).toBe(false);
  fireEvent.click(screen.getByRole("button",{name:"Abrir en terminal"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method: "POST", body: JSON.stringify({projectId:"project", agent:"opencode", mode:"SDD",
      directoryChoice:"current", allowShared:false, columns:74, rows:29}),
  })));
  expect(screen.queryByLabelText("Agente detectado")).toBeNull();
});

it("returns to an existing chat and its draft without restarting or recounting the transcript", async () => {
  const chat = {id:"live-chat", projectId:"project", directory:"/project", agent:"codex", agentName:"Codex", running:true};
  const fetcher = vi.fn(async (route: string) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({
      supported:true, programs:[{id:"codex",name:"Codex"}], chatDrivers:{codex:perfil}, sessions:[],
      chatSessions:[chat, {...chat, id:"other-chat"}],
    });
    if (route.includes("after=0")) return Response.json({id:chat.id, running:true, dropped:false,
      events:[{sequence:1, type:"assistant.completed", text:"**Respuesta guardada**"}]});
    return Response.json({id:chat.id, running:true, dropped:false, events:[]});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect((await screen.findByText("Respuesta guardada")).tagName).toBe("STRONG");
  fireEvent.change(screen.getByRole("textbox", {name:"Mensaje"}), {target:{value:"Borrador"}});
  fireEvent.click(screen.getByRole("button", {name:"Codex · Chat · 2"}));
  expect((await screen.findByRole("textbox", {name:"Mensaje"}) as HTMLTextAreaElement).value).toBe("");
  fireEvent.click(screen.getByRole("button", {name:"Codex · Chat · 1"}));
  expect((screen.getByRole("textbox", {name:"Mensaje"}) as HTMLTextAreaElement).value).toBe("Borrador");
  await waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.includes("id=live-chat&after=1"))).toBe(true));
  expect(fetcher.mock.calls.some(([route]) => /chat\/(start|close)/.test(route))).toBe(false);
});

it("explains a driver startup rejection without displaying raw driver text", async () => {
  vi.stubGlobal("fetch", vi.fn(async (route: string) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({
      supported:true, programs:[{id:"opencode",name:"OpenCode"}], chatDrivers:{opencode:perfil}, sessions:[],
    });
    return Response.json({code:"unavailable", reason:"agent_protocol", message:"raw driver stderr"}, {status:503});
  }));
  await selectChat();
  expect((await screen.findByRole("alert")).textContent).toContain("protocolo compatible");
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
    fireEvent.click(screen.getByRole("button", {name:"Cerrar sesión Codex · Chat · 1"}));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", {name:"Cancelar"}));
    expect(fetcher.mock.calls.some(([route]) => route.endsWith("/close"))).toBe(false);
    fireEvent.click(screen.getByRole("button", {name:"Cerrar sesión Codex · Chat · 1"}));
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
