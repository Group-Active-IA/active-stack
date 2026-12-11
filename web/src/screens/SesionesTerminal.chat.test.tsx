import { cambiarModo } from "../shell/modo";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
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
    session:{id:"chat", projectId:"project", directory:"/project/effective", agent:"unfamiliar", agentName:"Agent Fixture", running:true},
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
  const datos = within((await screen.findByText("Qué datos recibe el agente")).closest("details")!);
  expect(datos.getByText("fixture-provider")).toBeDefined();
  expect(datos.getByText("/project/effective")).toBeDefined();
  expect(datos.getByText("fixture-model")).toBeDefined();
  // El aviso de permisos amplios es un indicador permanente de la franja, no un texto escondido en una pestaña.
  expect(within(screen.getByLabelText("Contexto de la sesión")).getByText("Amplios, sin pedir aprobación")).toBeDefined();
  // El protocolo se ve en la pestaña «Sesión» del inspector, que existe en modo Detallado.
  cambiarModo("detallado");
  fireEvent.click(await screen.findByRole("tab", {name:"Sesión"}));
  expect(screen.getByText("ACP 1")).toBeDefined();
  cambiarModo("calmo");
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
    method: "POST", body: JSON.stringify({projectId:"project", agent:"opencode",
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

it("asks before stopping a live chat and again before forgetting it", async () => {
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
      if (route.endsWith("/stop") || route.endsWith("/forget")) return new Response(null, {status:204});
      return Response.json({id:"chat", running:true, events:[], dropped:false});
    });
    vi.stubGlobal("fetch", fetcher);
    await selectChat();
    await screen.findByLabelText("Mensaje");
    fireEvent.click(screen.getByRole("button", {name:"Detener sesión Codex · Chat · 1"}));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", {name:"Cancelar"}));
    expect(fetcher.mock.calls.some(([route]) => route.endsWith("/stop"))).toBe(false);
    fireEvent.click(screen.getByRole("button", {name:"Detener sesión Codex · Chat · 1"}));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", {name:"Detener"}));
    fireEvent.click(await screen.findByRole("button", {name:"Olvidar sesión Codex · Chat · 1"}));
    expect(fetcher).toHaveBeenCalledWith("/api/v1/chat/stop", expect.objectContaining({
      method:"POST", body:JSON.stringify({projectId:"project", id:"chat"}),
    }));
    fireEvent.click(screen.getByRole("button", {name:"Olvidar sesión Codex · Chat · 1"}));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", {name:"Olvidar"}));
    await waitFor(() => expect(screen.queryByLabelText("Mensaje")).toBeNull());
    expect(fetcher).toHaveBeenCalledWith("/api/v1/chat/forget", expect.objectContaining({
      method:"POST", body:JSON.stringify({projectId:"project", id:"chat"}),
    }));
  } finally {
    if (showModal) Object.defineProperty(HTMLDialogElement.prototype, "showModal", showModal);
    else Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
    if (close) Object.defineProperty(HTMLDialogElement.prototype, "close", close);
    else Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
});

const catalogRoute = "/api/v1/chat/drivers?projectId=project&catalog=codex";
const codexVista = {
  supported:true, programs:[{id:"codex",name:"Codex"},{id:"claude",name:"Claude Code"}],
  chatDrivers:{codex:perfil,claude:perfil}, sessions:[],
};
const codexCatalog = {models:[
  {id:"catalog-a",name:"Modelo Alpha",isDefault:true,efforts:[{id:"low"},{id:"high"}],defaultEffort:"low"},
  {id:"catalog-b",name:"Modelo Beta",efforts:[{id:"medium"},{id:"high"}]},
]};
const chatFrame = {id:"chat", running:true, events:[], dropped:false};
const guardadaCodex = {
  id: "01ab2345-6789-7abc-8def-0123456789ab", modified: "2026-12-09T10:00:00Z",
  directory: "/worktrees/feature", branch: "feature/codex", preview: "Conversación de prueba",
};
const guardadasRuta = "/api/v1/chat/transcripts?projectId=project&agent=codex";

function prepararGuardadoCodex(iniciar: (n: number) => Response, chatSessions: object[] = []) {
  let arranques = 0;
  const fetcher = vi.fn(async (route: string, _init?: RequestInit) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({...codexVista, chatSessions,
      chatDrivers:{...codexVista.chatDrivers, codex:{...perfil, resume:true}},
      workspace:{directory:"/project", branch:"main", shared:1, createAllowed:true}});
    if (route === catalogRoute) return Response.json(codexCatalog);
    if (route.startsWith("/api/v1/chat/transcripts?")) {
      const params = new URLSearchParams(route.split("?")[1]);
      expect(params.get("agent")).toBe("codex");
      if (params.get("id") === guardadaCodex.id) return Response.json({id:guardadaCodex.id, messages:[{role:"user", text:"Texto del hilo guardado"}]});
      return Response.json({transcripts:[guardadaCodex]});
    }
    if (route === "/api/v1/chat/start") return iniciar(++arranques);
    if (route.includes("/events?")) return Response.json(chatFrame);
    return new Response(null, {status:204});
  });
  vi.stubGlobal("fetch", fetcher);
  return fetcher;
}

async function openCodexOptions() {
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Nueva sesión"}));
  fireEvent.change(screen.getByLabelText("Interfaz de sesión"), {target:{value:"chat"}});
}

it("only persists a new Codex chat when the user opts in for that chat", async () => {
  const fetcher = prepararGuardadoCodex(n => Response.json({...chatFrame, id: `codex-chat-${n}`}));
  await openCodexOptions();
  const consent = screen.getByLabelText(/Guardar la conversación/) as HTMLInputElement;
  expect(consent.checked).toBe(false);
  expect(fetcher.mock.calls.some(([route]) => route.includes("/transcripts"))).toBe(false);
  fireEvent.click(consent);
  expect(fetcher.mock.calls.some(([route]) => route.includes("/transcripts"))).toBe(false);
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await screen.findByLabelText("Mensaje");
  fireEvent.click(screen.getByRole("button", {name:"Nueva sesión"}));
  expect((screen.getByLabelText(/Guardar la conversación/) as HTMLInputElement).checked).toBe(false);
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await waitFor(() => {
    const bodies = fetcher.mock.calls.filter(([route]) => route === "/api/v1/chat/start").map(([, init]) => JSON.parse(String(init?.body)));
    expect(bodies).toHaveLength(2);
    expect(bodies[0]).toMatchObject({ agent:"codex", persist:true });
    expect(bodies[1]).not.toHaveProperty("persist");
    expect(bodies[1]).not.toHaveProperty("resumeId");
  });
});

it("keeps the selected saved Codex thread and its worktree when resume is rejected", async () => {
  const fetcher = prepararGuardadoCodex(() => new Response(null, {status:404}));
  await openCodexOptions();
  expect((screen.getByLabelText(/Guardar la conversación/) as HTMLInputElement).checked).toBe(false);
  fireEvent.click(screen.getByRole("button", {name:"Ver conversaciones guardadas"}));
  const search = screen.getByRole("searchbox", {name:"Buscar por texto o rama"});
  fireEvent.change(search, {target:{value:"feature/codex"}});
  fireEvent.click(screen.getByRole("button", {name:"Buscar"}));
  fireEvent.click(await screen.findByRole("button", {name:guardadaCodex.preview}));
  expect(await screen.findByText("Texto del hilo guardado")).toBeDefined();
  expect(fetcher).toHaveBeenCalledWith(`${guardadasRuta}&query=feature%2Fcodex`, expect.anything());
  fireEvent.click(screen.getByRole("button", {name:"Retomar conversación guardada"}));
  expect((await screen.findByRole("alert")).textContent).toContain("La conversación guardada ya no está disponible");
  expect(screen.queryByRole("button", {name:"Abrir en terminal"})).toBeNull();
  fireEvent.click(screen.getByRole("button", {name:"Cambiar opciones"}));
  expect(await screen.findByText(guardadaCodex.preview)).toBeDefined();
  expect(screen.getByText(guardadaCodex.directory)).toBeDefined();
  expect(screen.getByText(guardadaCodex.branch)).toBeDefined();
  const start = fetcher.mock.calls.find(([route]) => route === "/api/v1/chat/start");
  expect(JSON.parse(String(start?.[1]?.body))).toMatchObject({agent:"codex", resumeId:guardadaCodex.id,
    directoryChoice:"current", allowShared:false});
});

it("resumes a stopped saved Codex chat and explains why an ephemeral one is unavailable", async () => {
  const chat = {projectId:"project", agent:"codex", agentName:"Codex", running:false, directory:"/project"};
  const fetcher = prepararGuardadoCodex(() => Response.json(chatFrame), [
    {...chat, id:"ephemeral-codex"},
    {...chat, id:"saved-codex", persisted:true, agentSessionId:guardadaCodex.id},
  ]);
  render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="project" chatId="ephemeral-codex" /></ProveedorIdioma>);
  expect(await screen.findByText(/Esta conversación no se guardó/)).toBeDefined();
  expect(screen.queryByRole("button", {name:"Retomar conversación guardada"})).toBeNull();
  fireEvent.click(screen.getByRole("button", {name:"Codex · Chat · 2"}));
  fireEvent.click(await screen.findByRole("button", {name:"Retomar conversación guardada"}));
  await waitFor(() => {
    const start = fetcher.mock.calls.find(([route]) => route === "/api/v1/chat/start");
    expect(start).toBeDefined();
    expect(JSON.parse(String(start?.[1]?.body))).toMatchObject({agent:"codex", resumeId:guardadaCodex.id, directoryChoice:"current"});
  });
});

it("queries the Codex catalog and applies a listed model and its effort only to chat", async () => {
  const fetcher = vi.fn(async (route: string, _init?: RequestInit) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json(codexVista);
    if (route === catalogRoute) return Response.json(codexCatalog);
    return Response.json({...chatFrame, details:{model:"effective-model", effort:"high"}});
  });
  vi.stubGlobal("fetch", fetcher);
  await openCodexOptions();
  const model = await screen.findByLabelText("Modelo") as HTMLSelectElement;
  expect(model.value).toBe("");
  expect(screen.queryByLabelText("Esfuerzo de razonamiento")).toBeNull();
  fireEvent.change(model, {target:{value:"catalog-a"}});
  const effort = screen.getByLabelText("Esfuerzo de razonamiento") as HTMLSelectElement;
  fireEvent.change(effort, {target:{value:"low"}});
  fireEvent.change(model, {target:{value:"catalog-b"}});
  expect(effort.value).toBe("");
  expect(within(effort).queryByRole("option", {name:"Bajo"})).toBeNull();
  fireEvent.change(effort, {target:{value:"high"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await screen.findByLabelText("Mensaje");
  cambiarModo("detallado");
  fireEvent.click(await screen.findByRole("tab", {name:"Sesión"}));
  expect(screen.getByText("Esfuerzo actual")).toBeDefined();
  expect(screen.getAllByText("effective-model").length).toBeGreaterThan(0);
  expect(within(screen.getByRole("tabpanel", {name:"Sesión"})).getByText("Alto")).toBeDefined();
  cambiarModo("calmo");
  expect(fetcher).toHaveBeenCalledWith("/api/v1/chat/start", expect.objectContaining({
    method:"POST", body: JSON.stringify({
      projectId:"project", agent:"codex", directoryChoice:"current", allowShared:false, model:"catalog-b", effort:"high",
    }),
  }));
});

it("can retry the catalog and leave both Codex settings at the agent defaults", async () => {
  let lookups = 0;
  const fetcher = vi.fn(async (route: string, _init?: RequestInit) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json(codexVista);
    if (route === catalogRoute) {
      lookups++;
      return lookups === 1 ? Response.json({message:"raw driver stderr"}, {status:503}) : Response.json(codexCatalog);
    }
    return Response.json(chatFrame);
  });
  vi.stubGlobal("fetch", fetcher);
  await openCodexOptions();
  expect((await screen.findByRole("alert")).textContent).toContain("No se pudieron consultar los modelos de Codex");
  expect(screen.queryByText("raw driver stderr")).toBeNull();
  expect(screen.getByRole("button", {name:"Abrir chat"}).hasAttribute("disabled")).toBe(false);
  fireEvent.click(screen.getByRole("button", {name:"Volver a consultar modelos"}));
  await screen.findByRole("option", {name:"Modelo Alpha"});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  await screen.findByLabelText("Mensaje");
  expect(fetcher).toHaveBeenCalledWith("/api/v1/chat/start", expect.objectContaining({
    method:"POST", body: JSON.stringify({projectId:"project",agent:"codex",directoryChoice:"current",allowShared:false}),
  }));
  expect(lookups).toBe(3);
});

it("cancels a pending Codex catalog lookup when the agent changes", async () => {
  let signal: AbortSignal | null | undefined;
  let respond: ((value: Response) => void) | undefined;
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route === catalogRoute) {
      signal = init?.signal;
      return new Promise<Response>(resolve => {respond=resolve;});
    }
    return Response.json(codexVista);
  });
  vi.stubGlobal("fetch", fetcher);
  await openCodexOptions();
  await screen.findByText("Cargando modelos de Codex");
  expect(signal?.aborted).toBe(false);
  fireEvent.change(screen.getByLabelText("Agente detectado"), {target:{value:"claude"}});
  expect(signal?.aborted).toBe(true);
  await act(async () => respond?.(Response.json(codexCatalog)));
  expect(screen.queryByRole("option", {name:"Modelo Alpha"})).toBeNull();
});

it("preserves Codex selections when retrying a chat and drops them when opening its terminal", async () => {
  const fetcher = vi.fn(async (route: string, _init?: RequestInit) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json(codexVista);
    if (route === catalogRoute) return Response.json(codexCatalog);
    if (route === "/api/v1/chat/start") return Response.json({code:"unavailable",reason:"agent_protocol"},{status:503});
    if (route === "/api/v1/sessions") return Response.json({id:"terminal", projectId:"project", directory:"/project",
      agent:"codex", agentName:"Codex", running:true});
    throw Error(route);
  });
  vi.stubGlobal("fetch", fetcher);
  await openCodexOptions();
  fireEvent.change(await screen.findByLabelText("Modelo"), {target:{value:"catalog-a"}});
  fireEvent.change(screen.getByLabelText("Esfuerzo de razonamiento"), {target:{value:"high"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));
  fireEvent.click(await screen.findByRole("button", {name:"Reintentar chat"}));
  await screen.findByRole("alert");
  const starts = fetcher.mock.calls.filter(([route]) => route === "/api/v1/chat/start").map(([,init])=>JSON.parse(String(init?.body)));
  expect(starts).toHaveLength(2);
  for (const start of starts) expect(start).toMatchObject({model:"catalog-a",effort:"high"});
  fireEvent.click(screen.getByRole("button", {name:"Abrir en terminal"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith("/api/v1/sessions", expect.objectContaining({
    method:"POST", body:JSON.stringify({projectId:"project",agent:"codex",directoryChoice:"current",allowShared:false,columns:74,rows:29}),
  })));
});

it("refreshes unavailable Codex options after a rejected start", async () => {
  let lookups = 0;
  let starts = 0;
  const fetcher = vi.fn(async (route: string, _init?: RequestInit) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json(codexVista);
    if (route === catalogRoute) {
      lookups++;
      return Response.json(lookups === 1 ? codexCatalog : {models:[codexCatalog.models[1]]});
    }
    if (route === "/api/v1/chat/start" && ++starts === 1) return Response.json({code:"invalid_model"}, {status:400});
    return Response.json(chatFrame);
  });
  vi.stubGlobal("fetch", fetcher);
  await openCodexOptions();
  fireEvent.change(await screen.findByLabelText("Modelo"), {target:{value:"catalog-a"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));

  expect((await screen.findByRole("alert")).textContent).toContain("El modelo o el esfuerzo elegido ya no está disponible");
  expect(screen.queryByRole("button", {name:"Reintentar chat"})).toBeNull();
  fireEvent.click(screen.getByRole("button", {name:"Cambiar opciones"}));

  await screen.findByText(/La opción que habías elegido ya no está disponible/);
  const model = screen.getByLabelText("Modelo") as HTMLSelectElement;
  expect(model.value).toBe("");
  fireEvent.change(model, {target:{value:"catalog-b"}});
  fireEvent.click(screen.getByRole("button", {name:"Abrir chat"}));

  await screen.findByLabelText("Mensaje");
  expect(lookups).toBe(3);
  const bodies = fetcher.mock.calls.filter(([route]) => route === "/api/v1/chat/start").map(([, init]) => JSON.parse(String(init?.body)));
  expect(bodies.map(body => body.model)).toEqual(["catalog-a","catalog-b"]);
});

it("previews the Codex calendar in the selected project and clears stale results", async () => {
  const fetcher = vi.fn(async (route: string) => {
    if (route.startsWith("/api/v1/sessions?")) return Response.json({
      supported:true, programs:[{id:"codex",name:"Codex"}], chatDrivers:{codex:perfil}, sessions:[],
    });
    if (route.startsWith("/api/v1/chat/calendar-preview?")) {
      const query = new URLSearchParams(route.split("?")[1]);
      if (query.get("zone") === "Invalid") return new Response(null, {status:400});
      if (query.get("frequency") === "once") return Response.json({nextAt:null});
      return Response.json({nextAt:"2027-01-08T12:30:00Z", date:"2027-01-08", time:"09:30", zone:"America/Argentina/Mendoza"});
    }
    return new Response(null, {status:204});
  });
  vi.stubGlobal("fetch", fetcher);
  const view = render(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="current" /></ProveedorIdioma>);
  const panel = (await screen.findByText("Calendario de Codex")).closest("details")!;
  panel.open = true;
  const calendario = within(panel);
  fireEvent.change(calendario.getByLabelText("Frecuencia"), {target:{value:"weekly"}});
  fireEvent.change(calendario.getByLabelText("Fecha inicial"), {target:{value:"2027-01-08"}});
  fireEvent.change(calendario.getByLabelText("Hora local"), {target:{value:"09:30"}});
  fireEvent.change(calendario.getByLabelText("Zona horaria IANA"), {target:{value:"America/Argentina/Mendoza"}});
  const calcular = calendario.getByRole("button", {name:"Calcular próxima ocurrencia"});
  fireEvent.click(calcular);

  const proxima = await calendario.findByText("2027-01-08T12:30:00Z");
  expect(proxima.closest("p")?.textContent).toContain("2027-01-08 a las 09:30 (America/Argentina/Mendoza)");
  expect(fetcher).toHaveBeenCalledWith(
    "/api/v1/chat/calendar-preview?projectId=current&frequency=weekly&date=2027-01-08&time=09%3A30&zone=America%2FArgentina%2FMendoza",
    expect.not.objectContaining({method:"POST"}),
  );
  fireEvent.change(calendario.getByLabelText("Frecuencia"), {target:{value:"once"}});
  expect(calendario.queryByText("2027-01-08T12:30:00Z")).toBeNull();
  fireEvent.click(calcular);
  await calendario.findByText("No hay una ocurrencia futura para esta regla.");

  fireEvent.change(calendario.getByLabelText("Zona horaria IANA"), {target:{value:"Invalid"}});
  fireEvent.click(calcular);
  expect((await calendario.findByRole("alert")).textContent).toContain("Revisá la fecha");
  expect(calendario.queryByText("No hay una ocurrencia futura para esta regla.")).toBeNull();

  view.rerender(<ProveedorIdioma inicial="es"><SesionesTerminal projectId="other" /></ProveedorIdioma>);
  const otroPanel = (await screen.findByText("Calendario de Codex")).closest("details")!;
  expect(otroPanel).not.toBe(panel);
  expect(otroPanel.open).toBe(false);
  expect(within(otroPanel).queryByRole("alert")).toBeNull();
});
