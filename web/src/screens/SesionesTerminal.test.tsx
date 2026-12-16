import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { SesionesTerminal } from "./SesionesTerminal";
import type { SesionTerminal } from "./terminalApi";

const { medir } = vi.hoisted(() => ({ medir: vi.fn(async () => ({columns: 74, rows: 29})) }));
vi.mock("./TerminalViewport", () => ({
  TerminalViewport: ({sesion}: {sesion: SesionTerminal}) => <div data-testid={`pty-${sesion.id}`}>PTY</div>,
  TerminalMedicion: () => null,
  medirTerminal: medir,
}));

Object.defineProperties(HTMLDialogElement.prototype, {
  showModal: {configurable:true, value:function(this: HTMLDialogElement) { this.open = true; }},
  close: {configurable:true, value:function(this: HTMLDialogElement) { this.open = false; }},
});

const sesion: SesionTerminal = {
  id:"terminal", projectId:"project", directory:"/fixture", agent:"codex", agentName:"Codex", mode:"ODD", running:true,
};
const vista = {sessions:[sesion], supported:true, programs:[{id:"codex",name:"Codex"}]};

afterEach(() => { cleanup(); sessionStorage.clear(); vi.unstubAllGlobals(); });

it("opens a generic terminal without assigning a delivery mode", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({...vista,sessions:[]}))
    .mockResolvedValueOnce(Response.json({...sesion, mode:undefined}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(screen.queryByLabelText("Modo de trabajo")).toBeNull();
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"codex",columns:74,rows:29}),
  })));
});

it("resolves the assigned item and uses the mode supplied by Trabajo", async () => {
  const workItem = {id:"R-01",title:"Revisar sesiones",mode:"ODD"};
  sessionStorage.setItem("active-stack.work.identity.project", "member-1");
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route.startsWith("/api/v1/projects/work?")) {
      return Response.json({identity:{ok:true,team_mode:true,me:"member-1",fichas:[workItem]}});
    }
    if (init?.method === "POST") return Response.json({...sesion, mode:undefined, workItem});
    return Response.json({...vista,sessions:[]});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" fichaId="R-01" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Preparar sesión · Codex"}));
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"codex",workItem,columns:74,rows:29}),
  })));
  expect(fetcher).toHaveBeenCalledWith("/api/v1/projects/work?id=project&confirmed=member-1", expect.anything());
});

it("leaves generic creation available when the requested item is unassigned", async () => {
  vi.stubGlobal("fetch", vi.fn(async (route: string) => Response.json(route.startsWith("/api/v1/projects/work?")
    ? {identity:{ok:true,team_mode:true,me:"member-1",fichas:[]}}
    : {...vista,sessions:[]})));
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" fichaId="R-99" /></ProveedorIdioma>);
  expect(await screen.findByText("No se pudo vincular la ficha R-99. Revisá la asignación en Trabajo.")).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Nueva sesión"}));
  expect(screen.getByRole("button", {name:"Abrir terminal"})).toBeDefined();
});

it("uses the model selected for an agent only for the new session", async () => {
  const fetcher = vi.fn(async (_route: string, init?: RequestInit) => init?.method === "POST"
    ? Response.json({...sesion, agent:"claude", agentName:"Claude Code", mode:undefined, model:"opus"})
    : Response.json({...vista,sessions:[], programs:[{id:"claude",name:"Claude Code"},...vista.programs],
        models:{claude:["sonnet","opus"]},defaultAgent:"claude",defaultModel:"sonnet"}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(screen.getByRole("option", {name:"Predeterminado · Sonnet"})).toBeDefined();
  fireEvent.change(screen.getByLabelText("Modelo"), {target:{value:"opus"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"claude",model:"opus",columns:74,rows:29}),
  })));
  expect(await screen.findByText("opus")).toBeDefined();
});

it("shows what Claude will use in «Predeterminado», from its configuration", async () => {
  const fetcher = vi.fn(async (route: string) => route.includes("defaults=claude")
    ? Response.json({model:"Opus 5.5", effort:"medium"})
    : Response.json({...vista,sessions:[], programs:[{id:"claude",name:"Claude Code"}],
        models:{claude:["sonnet","opus"]},efforts:{claude:["low","medium","high"]},defaultAgent:"claude"}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(await screen.findByRole("option", {name:"Predeterminado (Opus 5.5)"})).toBeDefined();
  expect(screen.getByRole("option", {name:"Predeterminado (Medio)"})).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith(expect.stringContaining("/api/v1/chat/drivers?projectId=project&defaults=claude&hooks=true"), expect.anything());
});

it("shows the effort the configuration gives the model picked, and none for a model without effort", async () => {
  const fetcher = vi.fn(async (route: string) => route.includes("defaults=claude")
    ? Response.json({model:"Sonnet 5.5", effort:"medium", models:{
        sonnet:{default:"medium", levels:["low","medium","high"]},
        "claude-opus-4-8":{default:"high", levels:["low","medium","high"]},
        haiku:{levels:[]}}})
    : Response.json({...vista,sessions:[], programs:[{id:"claude",name:"Claude Code"}],
        models:{claude:["sonnet","claude-opus-4-8","haiku"]},efforts:{claude:["low","medium","high"]},defaultAgent:"claude"}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(await screen.findByRole("option", {name:"Predeterminado (Medio)"})).toBeDefined();
  const modelo = screen.getByRole("combobox", {name:"Modelo"});
  fireEvent.change(modelo, {target:{value:"claude-opus-4-8"}});
  expect(await screen.findByRole("option", {name:"Predeterminado (Alto)"})).toBeDefined();
  fireEvent.change(modelo, {target:{value:"haiku"}});
  await waitFor(() => expect(screen.queryByRole("combobox", {name:"Esfuerzo"})).toBeNull());
});

it("offers no effort when the configured model takes none", async () => {
  const fetcher = vi.fn(async (route: string) => route.includes("defaults=claude")
    ? Response.json({model:"Haiku 4.5", effort:"", modelId:"haiku", models:{sonnet:{default:"medium", levels:["low","medium"]}, haiku:{levels:[]}}})
    : Response.json({...vista,sessions:[], programs:[{id:"claude",name:"Claude Code"}],
        models:{claude:["sonnet","haiku"]},efforts:{claude:["low","medium","high"]},defaultAgent:"claude"}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(await screen.findByRole("option", {name:"Predeterminado (Haiku 4.5)"})).toBeDefined();
  expect(screen.queryByRole("combobox", {name:"Esfuerzo"})).toBeNull();
  fireEvent.change(screen.getByRole("combobox", {name:"Modelo"}), {target:{value:"sonnet"}});
  expect(await screen.findByRole("option", {name:"Predeterminado (Medio)"})).toBeDefined();
});

it.each([
  {source: "project", texto: "Este proyecto tiene su propio modelo (Opus 5.5) en su configuración de Claude, y manda sobre el de esta máquina."},
  {source: "local", texto: "Este proyecto tiene su propio modelo (Opus 5.5) en su configuración de Claude, y manda sobre el de esta máquina."},
  {source: "env", texto: "La variable ANTHROPIC_MODEL fija el modelo (Opus 5.5) y manda sobre el de esta máquina."},
  {source: "user", texto: undefined},
])("says what overrides this machine's model ($source)", async ({source, texto}) => {
  const fetcher = vi.fn(async (route: string) => route.includes("defaults=claude")
    ? Response.json({model:"Opus 5.5", effort:"medium", source})
    : Response.json({...vista,sessions:[], programs:[{id:"claude",name:"Claude Code"}],
        models:{claude:["sonnet","opus"]},efforts:{claude:["low","medium","high"]},defaultAgent:"claude"}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  await screen.findByRole("option", {name:"Predeterminado (Opus 5.5)"});
  if (texto) expect(screen.getByText(texto)).toBeDefined();
  else expect(screen.queryByText(/manda sobre el de esta máquina/)).toBeNull();
});

it.each([false, true])("requires explicit Claude terminal quota consent (%s)", async (allow) => {
  const fetcher = vi.fn(async (_route: string, init?: RequestInit) => init?.method === "POST"
    ? Response.json({...sesion, agent:"claude", agentName:"Claude Code"})
    : Response.json({...vista,sessions:[], programs:[{id:"claude",name:"Claude Code"}],
        models:{claude:["sonnet","opus"]},defaultAgent:"claude",claudeQuotaCapture:true}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  const consentimiento = screen.getByRole("checkbox",{name:"Compartir cupo con el panel"}) as HTMLInputElement;
  expect(consentimiento.checked).toBe(false);
  if (allow) fireEvent.click(consentimiento);
  fireEvent.change(screen.getByLabelText("Modelo"), {target:{value:"opus"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  await waitFor(() => {
    const request = fetcher.mock.calls.find(([route, options]) => route === "/api/v1/sessions" && options?.method === "POST");
    expect(JSON.parse(String(request?.[1]?.body))).toEqual({
      projectId:"project",agent:"claude",model:"opus",columns:74,rows:29,...(allow ? {shareClaudeQuota:true} : {}),
    });
  });
});

it("stops a live session without removing it, then forgets stopped ones after confirming", async () => {
  const fetcher = vi.fn(async (route: string) => route.includes("?") ? Response.json({...vista,sessions:[
    {...sesion,id:"past",agentName:"Past",running:false,archived:true},
    {...sesion,id:"terminal",agentName:"Middle",mode:"SDD"},
    {...sesion,id:"finished",agentName:"Finished",running:false},
    {...sesion,id:"nearby",agentName:"Nearby"},
  ]}) : new Response(null,{status:204}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Middle · 2"}));
  const instancia = screen.getByTestId("pty-terminal");
  fireEvent.click(screen.getByRole("button", {name:"Past · 1"}));
  fireEvent.click(screen.getByRole("button", {name:"Middle · 2"}));
  expect(screen.getByTestId("pty-terminal")).toBe(instancia);

  fireEvent.click(screen.getByRole("button", {name:"Detener sesión Middle · 2"}));
  expect(screen.getByRole("dialog")).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Cancelar"}));
  expect(fetcher.mock.calls.some(([url]) => url.endsWith("/stop"))).toBe(false);
  fireEvent.click(screen.getByRole("button", {name:"Detener sesión Middle · 2"}));
  fireEvent.click(screen.getByRole("button", {name:"Detener"}));
  expect(await screen.findByRole("button", {name:"Olvidar sesión Middle · 2"})).toBeDefined();
  expect(screen.getByRole("button", {name:"Middle · 2"}).getAttribute("aria-pressed")).toBe("true");

  for (const nombre of ["Past · 1", "Finished · 2"]) {
    fireEvent.click(screen.getByRole("button", {name:`Olvidar sesión ${nombre}`}));
    fireEvent.click(screen.getByRole("button", {name:"Olvidar"}));
    await waitFor(() => expect(screen.queryByRole("button", {name:nombre})).toBeNull());
  }
  fireEvent.click(screen.getByRole("button", {name:"Olvidar sesión Middle · 1"}));
  fireEvent.click(screen.getByRole("button", {name:"Olvidar"}));
  expect((await screen.findByRole("button", {name:"Nearby · 1"})).getAttribute("aria-pressed")).toBe("true");
  fireEvent.click(screen.getByRole("button", {name:"Detener sesión Nearby · 1"}));
  fireEvent.click(screen.getByRole("button", {name:"Detener"}));
  fireEvent.click(await screen.findByRole("button", {name:"Olvidar sesión Nearby · 1"}));
  fireEvent.click(screen.getByRole("button", {name:"Olvidar"}));
  expect(await screen.findByText("Todavía no hay sesiones abiertas.")).toBeDefined();
  expect(fetcher.mock.calls.filter(([url]) => url.endsWith("/stop"))).toHaveLength(2);
  expect(fetcher.mock.calls.filter(([url]) => url.endsWith("/forget"))).toHaveLength(4);
});

it("confirms forgetting even when a background process had exited, and clears tabs already removed elsewhere", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({...vista,sessions:[
    {...sesion,id:"first",agentName:"First"},
    {...sesion,id:"other",agentName:"Other"},
  ]})).mockResolvedValueOnce(Response.json({...vista,sessions:[{...sesion,id:"first",agentName:"First"}]}))
    .mockResolvedValueOnce(new Response(null,{status:404}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Detener sesión Other · 2"}));
  fireEvent.click(await screen.findByRole("button", {name:"Olvidar"}));
  await waitFor(() => expect(screen.queryByRole("button", {name:"Other · 2"})).toBeNull());
  expect(screen.getByRole("button", {name:"First · 1"}).getAttribute("aria-pressed")).toBe("true");
});

it("checks which nearby tabs are still active before moving the selection after forgetting", async () => {
  const nearby = {...sesion,id:"nearby",agentName:"Nearby"};
  const active = {...sesion,id:"active",agentName:"Active"};
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({...vista,sessions:[sesion,nearby,active]}))
    .mockResolvedValueOnce(new Response(null,{status:204}))
    .mockResolvedValueOnce(new Response(null,{status:204}))
    .mockResolvedValueOnce(Response.json({...vista,sessions:[{...nearby,running:false},active]}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Detener sesión Codex · 1"}));
  fireEvent.click(screen.getByRole("button", {name:"Detener"}));
  fireEvent.click(await screen.findByRole("button", {name:"Olvidar sesión Codex · 1"}));
  fireEvent.click(screen.getByRole("button", {name:"Olvidar"}));
  expect((await screen.findByRole("button", {name:"Active · 2"})).getAttribute("aria-pressed")).toBe("true");
});

it("shows the context strip and does not repeat the project folder when the session runs in it", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(Response.json({
    ...vista, workspace:{directory:"/fixture", branch:"main", shared:1, createAllowed:true},
    sessions:[{...sesion, directory:"/fixture", branch:"main"}],
  })));
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  const contexto = await screen.findByLabelText("Contexto de la sesión");
  expect(contexto.textContent).toContain("Rama" + "main");
  expect(contexto.textContent).toContain("Carpeta del proyecto");
  expect(contexto.textContent).toContain("Modo de trabajoODD");
  expect(screen.queryByText((_, nodo) => nodo?.tagName === "P" && nodo.textContent?.startsWith("Carpeta") === true)).toBeNull();
});

it("abre en un worktree separado, sin pedir elegir, cuando la carpeta ya tiene una sesión", async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(Response.json({
    ...vista, workspace:{directory:"/fixture", branch:"main", shared:1, createAllowed:true},
  })).mockResolvedValueOnce(Response.json({
    ...sesion, id:"isolated", branch:"active-stack/gui-fixture", directory:"/worktrees/fixture", isolated:true,
  }));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(screen.getByText(/ya tiene una sesión: esta se abrirá en un worktree separado/)).toBeDefined();
  expect(screen.queryByRole("button", {name:"Revisar y continuar"})).toBeNull();
  expect(fetcher).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  expect((await screen.findAllByText("/worktrees/fixture")).length).toBeGreaterThan(0);
  expect(screen.getByLabelText("Contexto de la sesión").textContent).toContain("active-stack/gui-fixture");
  expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({
      projectId:"project", agent:"codex", directoryChoice:"isolated", allowShared:false, columns:74, rows:29,
    }),
  }));
});

it("abre en la carpeta del proyecto cuando está libre y deja elegir el worktree en «Más opciones»", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(Response.json({
    ...vista, workspace:{directory:"/fixture", branch:"main", shared:0, createAllowed:true},
  })));
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect((screen.getByRole("radio", {name:"Usar la carpeta actual"}) as HTMLInputElement).checked).toBe(true);
  expect(screen.queryByText(/se abrirá en un worktree separado/)).toBeNull();
  fireEvent.click(screen.getByRole("radio", {name:"Crear un worktree separado"}));
  expect(screen.getByText(/Se abrirá en un worktree separado/)).toBeDefined();
});

it("sin git y con la carpeta ocupada, la confirmación a mano se conserva", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(Response.json({
    ...vista, workspace:{directory:"/fixture", branch:"", shared:1, createAllowed:false},
  })));
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(screen.getByRole("button", {name:"Revisar y continuar"})).toBeDefined();
  expect(screen.getByText("La carpeta actual ya tiene una sesión abierta.")).toBeDefined();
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
  expect(((await screen.findByRole("checkbox")) as HTMLInputElement).checked).toBe(false);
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

it("muestra el modo observado del handoff con su fuente, y avisa si todavía no se decidió", async () => {
  const fetcher = vi.fn(async (route: string) => {
    if (route.includes("/delivery")) return Response.json({mode:"SDD", source:"handoff", handoffPath:"knowledge-base/entrega/R-07.md"});
    return Response.json({...vista, sessions:[{...sesion, workItem:{id:"R-07", title:"Algo"}}]});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect(await screen.findByText("SDD")).toBeDefined();
  expect(screen.getByText(/confirmado en knowledge-base\/entrega\/R-07.md/)).toBeDefined();
  expect(fetcher.mock.calls.some(([url]) => String(url).includes("/delivery?"))).toBe(true);
});

it("sin modo confirmado dice que se decide durante el trabajo", async () => {
  vi.stubGlobal("fetch", vi.fn(async (route: string) => route.includes("/delivery") ? Response.json({})
    : Response.json({...vista, sessions:[{...sesion, mode:undefined, workItem:{id:"R-08", title:"Otro"}}]})));
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect(await screen.findByText("Se decide durante el trabajo (active-delivery)")).toBeDefined();
});

it("reanuda una conversación de Claude detenida y reemplaza su pestaña", async () => {
  const vieja = {...sesion, id:"vieja", agent:"claude", agentName:"Claude Code", running:false, agentSessionId:"11111111-2222-4333-8444-555555555555", seq:3};
  const nueva = {...vieja, id:"nueva", running:true};
  const fetcher = vi.fn(async (route: string, _opciones?: RequestInit) => {
    if (route.endsWith("/resume")) return Response.json(nueva);
    return Response.json({...vista, sessions:[vieja]});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Reanudar la conversación de esta sesión"}));
  expect(await screen.findByRole("button", {name:"Claude Code · 3"})).toBeDefined();
  expect(screen.queryByRole("button", {name:"Reanudar la conversación de esta sesión"})).toBeNull();
  const llamada = fetcher.mock.calls.find(([ruta]) => String(ruta).endsWith("/resume"))!;
  expect(JSON.parse(String(llamada[1]?.body))).toMatchObject({projectId:"project", id:"vieja"});
  expect(screen.getAllByRole("button", {name:/^Claude Code · 3$/})).toHaveLength(1);
});

it("muestra el nivel de permisos instalado de una terminal, con BYPASS en tono de peligro y su fuente", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({...vista, permissionTiers:{codex:"bypass"}, sessions:[sesion]})));
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect(await screen.findByText("BYPASS: sin pedir aprobación")).toBeDefined();
  expect(screen.getByText(/según la instalación/)).toBeDefined();
});

it("reanuda aunque no haya terminal que medir (sin formulario abierto) y deja que el backend use su tamaño", async () => {
  medir.mockRejectedValueOnce(new Error("Terminal viewport unavailable"));
  const vieja = {...sesion, id:"vieja", agent:"claude", agentName:"Claude Code", running:false, agentSessionId:"11111111-2222-4333-8444-555555555555", seq:1};
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => route.endsWith("/resume")
    ? Response.json({...vieja, id:"nueva", running:true}) : Response.json({...vista, sessions:[vieja]}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Reanudar la conversación de esta sesión"}));
  expect((await screen.findAllByText("Activa")).length).toBeGreaterThan(0);
  const llamada = fetcher.mock.calls.find(([ruta]) => String(ruta).endsWith("/resume"))!;
  expect(JSON.parse(String(llamada[1]?.body))).toEqual({projectId:"project", id:"vieja"});
  expect(screen.queryByText("No se pudo completar la operación de terminal.")).toBeNull();
});

const vistaConCatalogo = {sessions:[], supported:true, programs:[{id:"herramienta",name:"Herramienta"}], catalogs:["herramienta"]};

it("offers the agents, models and saved conversations the program reports", async () => {
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route.includes("/catalog?")) return Response.json({models:["a/uno"], agents:["build","plan"]});
    if (route.includes("/conversations?")) return Response.json({conversations:[{id:"ses_1",title:"Arreglo",updated:1}], truncated:true});
    if (init?.method === "POST") return Response.json({...sesion, agent:"herramienta", agentName:"Herramienta"});
    return Response.json(vistaConCatalogo);
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  fireEvent.change(await screen.findByLabelText("Agente dentro del programa"), {target:{value:"plan"}});
  fireEvent.change(screen.getByLabelText("Modelo"), {target:{value:"a/uno"}});
  fireEvent.change(await screen.findByLabelText("Continuar una conversación"), {target:{value:"ses_1"}});
  expect(screen.getByText("Puede haber conversaciones más antiguas que no se muestran.")).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"herramienta",model:"a/uno",columns:74,rows:29,profile:"plan",conversation:"ses_1"}),
  })));
});

it("still opens a terminal when the program does not report its options", async () => {
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route.includes("/catalog?") || route.includes("/conversations?")) return new Response(null, {status:503});
    if (init?.method === "POST") return Response.json({...sesion, agent:"herramienta", agentName:"Herramienta"});
    return Response.json(vistaConCatalogo);
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  expect(await screen.findByText(/no informó todas sus opciones/)).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Abrir terminal"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"herramienta",columns:74,rows:29}),
  })));
});

it("offers to resume any stopped terminal whose conversation the server can reopen", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({...vistaConCatalogo,
    sessions:[{...sesion, agent:"herramienta", agentName:"Herramienta", running:false, agentSessionId:"ses_1"}]})));
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  expect(await screen.findByRole("button", {name:"Reanudar la conversación de esta sesión"})).toBeDefined();
});
