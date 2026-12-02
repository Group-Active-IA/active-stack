import { cleanup, fireEvent, render, screen } from "@testing-library/react";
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
