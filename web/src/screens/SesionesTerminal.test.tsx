import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { SesionesTerminal } from "./SesionesTerminal";
import type { SesionTerminal } from "./terminalApi";

vi.mock("./TerminalViewport", () => ({TerminalViewport: () => <div>PTY</div>}));

const sesion: SesionTerminal = {
  id:"terminal", projectId:"project", directory:"/fixture", agent:"codex", agentName:"Codex", mode:"ODD", running:true,
};
const vista = {sessions:[sesion], supported:true, programs:[{id:"codex",name:"Codex"}]};

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

it("opens ODD without showing OpenSpec", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({...vista,sessions:[]}))
    .mockResolvedValueOnce(Response.json(sesion));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  fireEvent.change(screen.getByLabelText("Modo de trabajo"), {target:{value:"ODD"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  expect(await screen.findByText("Criterios de entrega")).toBeDefined();
  expect(screen.queryByText("OpenSpec")).toBeNull();
  expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"codex",mode:"ODD"}),
  }));
});

it("shows the selected SDD context and closes the session", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({...vista,sessions:[{...sesion,mode:"SDD"}]}))
    .mockResolvedValueOnce(new Response(null,{status:204}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect(await screen.findByText("OpenSpec")).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Cerrar terminal"}));
  expect(await screen.findByText("Todavía no hay sesiones abiertas.")).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions/close", expect.objectContaining({
    method:"POST",body:JSON.stringify({id:"terminal"}),
  }));
});

it("preserves last selected terminal on a fresh mount and defaults recording to off", async () => {
  sessionStorage.setItem("active-stack.terminal-selection.project","later");
  const fetcher = vi.fn().mockImplementation(async () => Response.json({...vista, sessions:[
    {...sesion,id:"first",agentName:"First"},
    {...sesion,id:"later",agentName:"Later"},
  ]}));
  vi.stubGlobal("fetch",fetcher);
  const componente = render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect((await screen.findByRole("button",{name:"Later · 2"})).getAttribute("aria-pressed")).toBe("true");
  expect((screen.getByRole("checkbox") as HTMLInputElement).checked).toBe(false);
  componente.unmount();
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect((await screen.findByRole("button",{name:"Later · 2"})).getAttribute("aria-pressed")).toBe("true");
  sessionStorage.removeItem("active-stack.terminal-selection.project");
});

it("writes opt-in only in response to user action", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({...vista,captureEnabled:false}))
    .mockResolvedValueOnce(new Response(null,{status:204}));
  vi.stubGlobal("fetch",fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  const registro = await screen.findByRole("checkbox") as HTMLInputElement;
  expect(registro.checked).toBe(false);
  expect(fetcher).toHaveBeenCalledTimes(1);
  fireEvent.click(registro);
  await waitFor(() => expect(registro.checked).toBe(true));
  expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions/content",expect.objectContaining({
    method:"POST",body:JSON.stringify({projectId:"project",enabled:true}),
  }));
});

it("warns about a shared folder and confirms an isolated worktree without changing the original", async () => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: {configurable:true, value:function(this: HTMLDialogElement) { this.open = true; }},
    close: {configurable:true, value:function(this: HTMLDialogElement) { this.open = false; }},
  });
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({
    ...vista, workspace:{directory:"/fixture", branch:"main", shared:1, createAllowed:true},
  })).mockResolvedValueOnce(Response.json({
    ...sesion, id:"isolated", branch:"active-stack/gui-fixture", directory:"/worktrees/fixture", isolated:true,
  }));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(screen.getByText("La carpeta actual ya tiene una sesión abierta.")).toBeDefined();
  expect((screen.getByRole("radio", {name:"Crear un worktree separado"}) as HTMLInputElement).checked).toBe(true);
  fireEvent.click(screen.getByRole("button", {name:"Revisar y continuar"}));
  expect(screen.getByRole("dialog")).toBeDefined();
  expect(fetcher).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("button", {name:"Abrir sesión"}));
  expect(await screen.findByText(/\/worktrees\/fixture · active-stack\/gui-fixture/)).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({
      projectId:"project", agent:"codex", mode:"SDD", directoryChoice:"isolated", allowShared:false,
    }),
  }));
});
