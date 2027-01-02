import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { cambiarModo } from "../shell/modo";
import { ChatAgente } from "./ChatAgente";
import { MAX_IMAGEN } from "./adjuntos";
import type { EventoChat, SolicitudPendiente } from "./chatApi";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it.each([
  { provider: "Proveedor del modelo", etiqueta: "Proveedor del modelo" },
  { provider: undefined, etiqueta: "No informado por el agente" },
])("identifica el destino antes de enviar (proveedor: $etiqueta)", async ({provider, etiqueta}) => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false, details: {provider}});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true, authProvider: "Cuenta de autenticación"}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/isolated", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const datos = (await screen.findByText("Qué datos recibe el agente")).closest("details")!;
  const composer = within(datos);
  expect(composer.getByText("Agente de prueba")).toBeDefined();
  expect(composer.getByText(etiqueta)).toBeDefined();
  expect(composer.getByText("/project/isolated")).toBeDefined();
  expect(composer.getByText(/pasa el texto de este mensaje/)).toBeDefined();
  expect(composer.getByText(/puede leer archivos según sus permisos/)).toBeDefined();
  expect(composer.queryByText(/Cuenta de autenticación/)).toBeNull();
  expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/send"))).toHaveLength(0);

  fireEvent.change(screen.getByRole("textbox", {name: "Mensaje"}), {target: {value: "Texto elegido"}});
  fireEvent.click(screen.getByRole("button", {name: "Enviar"}));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
  expect(JSON.parse(String(request?.body))).toEqual({projectId: "project", id: "chat", text: "Texto elegido"});
});

it("deja plegado el aviso de datos y se abre con un clic sin perder el cuadro de mensaje", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false, details: {provider: "Proveedor"}})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/isolated", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const resumen = await screen.findByText("Qué datos recibe el agente");
  const datos = resumen.closest("details")!;
  expect(datos.open).toBe(false);
  fireEvent.click(resumen);
  datos.open = true;
  expect(within(datos).getAllByText("Proveedor").length).toBeGreaterThan(0);
  expect(screen.getByRole("textbox", {name: "Mensaje"})).toBeDefined();
});

it("muestra el permiso pendiente dentro de la conversación y envía una sola decisión", async () => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/decision")) return new Response(null, {status: 204});
    return Response.json({
      events: [], running: true, dropped: false,
      pending: {id: "review", operation: "edit", path: "work.md", before: "Antes", after: "Después",
        expiresAt: new Date(Date.now() + 60_000).toISOString()},
    });
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/branch", branch: "feature/work", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const conversacion = await screen.findByRole("log", {name: "Conversación"});
  expect(within(conversacion).getByLabelText("Cambios solicitados").textContent).toContain("- Antes\n+ Después");
  const approve = within(conversacion).getByRole("button", {name: "Aprobar"});
  fireEvent.click(approve);
  fireEvent.click(approve);
  expect((approve as HTMLButtonElement).disabled).toBe(true);
  expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/decision"))).toHaveLength(1);
});

it.each([
  { rules: {file: "CLAUDE.md", present: true, bytes: 12288}, texto: "CLAUDE.md · 12 KB · en uso (se envía al proveedor)" },
  { rules: {file: "CLAUDE.md", present: true, bytes: 65536, truncated: true}, texto: /recortado al tope/ },
  { rules: {file: "CLAUDE.md", present: false}, texto: "Sin CLAUDE.md en esta carpeta" },
])("dice si las reglas del proyecto llegan al agente ($texto)", async ({rules, texto}) => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false, rules})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude Code",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  const datos = (await screen.findByText("Qué datos recibe el agente")).closest("details")!;
  expect(await within(datos).findByText(texto)).toBeDefined();
});

it.each([
  { niveles: ["ask", "read"], visible: true },
  { niveles: undefined, visible: false },
])("muestra los permisos solo si el agente los ofrece ($niveles)", async ({niveles, visible}) => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/permissions")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false, permissionLevels: niveles});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/isolated", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  await screen.findByRole("textbox", {name: "Mensaje"});
  const selector = visible ? await screen.findByRole("button", {name: /^Permisos del chat/}) : screen.queryByRole("button", {name: /^Permisos del chat/});
  expect(Boolean(selector)).toBe(visible);
  if (!visible) return;
  fireEvent.click(selector!);
  fireEvent.click(screen.getByRole("menuitemradio", {name: /Solo leer/}));
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/permissions"))).toBe(true));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/permissions"))!;
  expect(JSON.parse(String(request?.body))).toEqual({projectId: "project", id: "chat", level: "read", confirm: false});
});

it("ofrece los modos propios del agente y pide confirmar antes de omitir permisos", async () => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/permissions")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false, permissionMode: "manual",
      permissionLevels: ["manual", "plan", "acceptEdits", "auto", "bypassPermissions"]});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const selector = await screen.findByRole("button", {name: /^Permisos del chat/});
  fireEvent.click(selector);
  const menu = screen.getByRole("menu", {name: "Permisos del chat"});
  expect(within(menu).getAllByRole("menuitemradio").map(o => o.querySelector("strong")?.textContent)).toEqual([
    "Manual", "Planificación", "Aceptar ediciones", "Automático", "Omitir permisos"]);
  expect(within(menu).getByText("Te muestro cada cambio y vos decidís.")).toBeDefined();

  fireEvent.click(within(menu).getByRole("menuitemradio", {name: /Omitir permisos/}));
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/permissions"))).toBe(false);
  fireEvent.click(await screen.findByRole("button", {name: "Activar"}));
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/permissions"))).toBe(true));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/permissions"))!;
  expect(JSON.parse(String(request?.body))).toMatchObject({level: "bypassPermissions", confirm: true});
});

it("avisa de forma fija cuando el chat arranca omitiendo permisos", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false,
    permissionMode: "bypassPermissions", permissionLevels: ["manual", "bypassPermissions"]})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  expect(await screen.findByText(/Omitir permisos está activo/)).toBeDefined();
});

it("guarda en una cola lo que se escribe mientras el agente trabaja y lo envía al terminar", async () => {
  let ocupado = true;
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false, busy: ocupado});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/isolated", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  await screen.findByRole("button", {name: "Interrumpir"});
  fireEvent.change(caja, {target: {value: "Después de esto"}});
  fireEvent.keyDown(caja, {key: "Enter"});
  const cola = await screen.findByRole("list", {name: "Mensajes en espera"});
  expect(within(cola).getByText("Después de esto")).toBeDefined();
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(false);

  ocupado = false;
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(true), {timeout: 5000});
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
  expect(JSON.parse(String(request?.body)).text).toBe("Después de esto");
});

it.each([false, true])("al interrumpir, conserva el orden de los seguimientos (primer POST rechazado: %s)", async (rechazarEnvio) => {
  const events: EventoChat[] = [{sequence: 1, type: "turn.started"}];
  let busy = true;
  let pending: SolicitudPendiente | undefined = {
    id: "review", operation: "edit", path: "work.md", before: "Antes", after: "Después", tool: "apply_patch",
    expiresAt: new Date(Date.now() + 60_000).toISOString(),
  };
  const enviados: {id: string; text: string}[] = [];
  const onStop = vi.fn();
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route.endsWith("/interrupt")) return new Response(null, {status: 204});
    if (route.endsWith("/send")) {
      const {id, text} = JSON.parse(String(init?.body));
      enviados.push({id, text});
      if (rechazarEnvio && enviados.length === 1) return new Response(null, {status: 503});
      return new Response(null, {status: 204});
    }
    const after = Number(new URL(route, "http://localhost").searchParams.get("after"));
    return Response.json({events: events.filter(event => event.sequence > after), running: true, dropped: false, busy, pending});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={onStop} /></ProveedorIdioma>);

  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  expect(screen.getByLabelText("Cambios solicitados").textContent).toContain("- Antes\n+ Después");
  for (const text of ["Primero", "Segundo"]) {
    fireEvent.change(caja, {target: {value: text}});
    fireEvent.keyDown(caja, {key: "Enter"});
  }
  fireEvent.change(caja, {target: {value: "Borrador sin enviar"}});
  fireEvent.click(screen.getByRole("button", {name: "Interrumpir"}));
  expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/interrupt"))).toHaveLength(1);
  expect(screen.getByLabelText("Cambios solicitados")).toBeDefined();
  expect(enviados).toEqual([]);

  events.push({sequence: 2, type: "turn.cancelled"});
  busy = false;
  pending = undefined;
  const primero = {id: "chat", text: "Primero"};
  const intentos = [primero];
  await vi.waitFor(() => expect(enviados).toEqual(intentos));
  if (rechazarEnvio) {
    const reintentar = await screen.findByRole("button", {name: "Reintentar envío"});
    const cola = screen.getByRole("list", {name: "Mensajes en espera"});
    expect(within(cola).getAllByRole("listitem").map(item => item.querySelector("span")?.textContent)).toEqual(["Primero", "Segundo"]);
    expect((caja as HTMLTextAreaElement).value).toBe("Borrador sin enviar");
    expect(enviados).toEqual(intentos);
    fireEvent.click(reintentar);
    intentos.push(primero);
    await vi.waitFor(() => expect(enviados).toEqual(intentos));
  }
  expect(within(screen.getByRole("list", {name: "Mensajes en espera"})).getByText("Segundo")).toBeDefined();

  events.push({sequence: 3, type: "turn.started"});
  busy = true;
  await screen.findByRole("button", {name: "Interrumpir"}, {timeout: 3000});
  expect(enviados).toEqual(intentos);
  expect(screen.queryByLabelText("Cambios solicitados")).toBeNull();

  events.push({sequence: 4, type: "turn.completed"});
  busy = false;
  await vi.waitFor(() => expect(enviados).toEqual([
    ...intentos,
    {id: "chat", text: "Segundo"},
  ]));
  expect((caja as HTMLTextAreaElement).value).toBe("Borrador sin enviar");
  expect(onStop).not.toHaveBeenCalled();
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/decision"))).toBe(false);
});

it.each([false, true])("distingue redirigir de encolar y conserva el borrador si cambia el turno (%s)", async (cambiaTurno) => {
  let busy = true;
  const mensajes: {text: string; expectedTurnId?: string}[] = [];
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route.endsWith("/send")) {
      const {text, expectedTurnId} = JSON.parse(String(init?.body));
      mensajes.push({text, expectedTurnId});
      if (expectedTurnId && cambiaTurno) return Response.json({code: "turn_changed"}, {status: 409});
      return new Response(null, {status: 204});
    }
    const pending = busy ? {id: "review", operation: "edit", path: "work.md", before: "Antes", after: "Después",
      expiresAt: new Date(Date.now() + 60_000).toISOString()} : undefined;
    return Response.json({events: [], running: true, busy, activeTurnId: busy ? "turn-active" : undefined, pending});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const caja = await screen.findByRole("textbox", {name: "Mensaje"}) as HTMLTextAreaElement;
  expect(screen.getByLabelText("Cambios solicitados")).toBeDefined();
  fireEvent.change(caja, {target: {value: "Redirección"}});
  fireEvent.click(await screen.findByRole("button", {name: "Redirigir turno"}));
  if (cambiaTurno) {
    expect(await screen.findByText(/El turno terminó o cambió/)).toBeDefined();
    expect(caja.value).toBe("Redirección");
  } else await vi.waitFor(() => expect(caja.value).toBe(""));
  expect(mensajes).toEqual([{text: "Redirección", expectedTurnId: "turn-active"}]);

  fireEvent.change(caja, {target: {value: "Seguimiento en cola"}});
  fireEvent.click(screen.getByRole("button", {name: "Enviar a la cola"}));
  expect(within(await screen.findByRole("list", {name: "Mensajes en espera"})).getByText("Seguimiento en cola")).toBeDefined();
  expect(mensajes).toHaveLength(1);
  busy = false;
  await vi.waitFor(() => expect(mensajes).toEqual([
    {text: "Redirección", expectedTurnId: "turn-active"},
    {text: "Seguimiento en cola", expectedTurnId: undefined},
  ]));
});

it("al escribir «/» muestra solo los comandos del agente, con los de Active Stack aparte", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false, commands: [
    {name: "sdd-orchestrator", kind: "skill", stack: true},
    {name: "compact", kind: "command", stack: false},
    {name: "clear", kind: "command", stack: false},
  ]})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(caja, {target: {value: "/"}});
  const menu = await screen.findByRole("listbox", {name: "Comandos disponibles"});
  expect(within(menu).getAllByRole("option")).toHaveLength(3);
  expect(within(within(menu).getByRole("group", {name: "Active Stack"})).getByText("/sdd-orchestrator")).toBeDefined();
  expect(within(within(menu).getByRole("group", {name: "Otros"})).getByText("/compact")).toBeDefined();

  fireEvent.change(caja, {target: {value: "/cl"}});
  expect(within(screen.getByRole("listbox")).getAllByRole("option")).toHaveLength(1);
  fireEvent.keyDown(caja, {key: "Enter"});
  expect((caja as HTMLTextAreaElement).value).toBe("/clear ");
  expect(screen.queryByRole("listbox")).toBeNull();

  fireEvent.change(caja, {target: {value: "/inventado"}});
  expect(screen.queryByRole("listbox")).toBeNull();
});

it("al escribir «$» en medio del mensaje ofrece las skills y deja el cursor tras la elegida", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false, commands: [
    {name: "revisar", kind: "skill", stack: false, trigger: "$"},
    {name: "otra", kind: "skill", stack: false, trigger: "$"},
    {name: "compact", kind: "command", stack: false},
  ]})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const caja = await screen.findByRole("textbox", {name: "Mensaje"}) as HTMLTextAreaElement;
  await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(caja, {target: {value: "usá $re para el cambio"}});
  caja.setSelectionRange(7, 7);
  fireEvent.select(caja);
  const menu = await screen.findByRole("listbox", {name: "Comandos disponibles"});
  expect(within(menu).getAllByRole("option")).toHaveLength(1);
  fireEvent.keyDown(caja, {key: "Enter"});
  expect(caja.value).toBe("usá $revisar para el cambio");
  expect(caja.selectionStart).toBe("usá $revisar ".length);
  expect(screen.queryByRole("listbox")).toBeNull();
});

it("adjunta archivos de texto con aviso, rechaza los secretos y envía su contenido en el mensaje", async () => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false, details: {provider: "Proveedor X"}});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  const formulario = caja.closest("form")!;
  const archivos = [new File(["contenido del plan"], "plan.md"), new File(["CLAVE=1"], ".env")];
  fireEvent.drop(formulario, {dataTransfer: {files: archivos, types: ["Files"]}});

  expect(await screen.findByText("plan.md")).toBeDefined();
  expect(screen.getByText(/se envía junto con tu mensaje a: Proveedor X/)).toBeDefined();
  expect(await screen.findByText(/«\.env» parece contener datos secretos/)).toBeDefined();

  fireEvent.change(caja, {target: {value: "Resumilo"}});
  fireEvent.keyDown(caja, {key: "Enter"});
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(true));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
  const texto = JSON.parse(String(request?.body)).text as string;
  expect(texto).toContain("Resumilo");
  expect(texto).toContain("[Archivo adjunto: plan.md]");
  expect(texto).toContain("contenido del plan");
  expect(texto).not.toContain("CLAVE=1");
});

it("el inspector con sus pestañas aparece solo en modo Detallado", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false})));
  cambiarModo("calmo");
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  await screen.findByRole("textbox", {name: "Mensaje"});
  expect(screen.queryByRole("complementary", {name: "Inspector"})).toBeNull();
  cambiarModo("detallado");
  const inspector = await screen.findByRole("complementary", {name: "Inspector"});
  for (const nombre of ["Cambios", "Todo", "Agentes", "Jobs", "Revisión", "Sesión", "Anteriores"]) expect(within(inspector).getByRole("tab", {name: nombre})).toBeDefined();
  cambiarModo("calmo");
});

it("muestra cada intento de un subagente de Codex y permite volver al chat padre", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false, jobs: [
    {id: "intento-1", kind: "agent", description: "Revisar criterio", subagent: {attempt: 1, name: "Volta", status: "failed"}},
    {id: "intento-2", kind: "agent", description: "Revisar criterio", subagent: {attempt: 2, name: "Hume", status: "completed", transcript: ["Observación inicial", "Criterio verificado"], openable: true}},
  ]})));
  cambiarModo("detallado");
  try {
    render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
      perfil={{chat: true, approvals: true, diff: true, subagents: true}}
      sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
        directory: "/project", running: true}}
      onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
    fireEvent.click(await screen.findByRole("tab", {name: "Agentes"}));
    const panel = within(screen.getByRole("tabpanel", {name: "Agentes"}));
    expect(await panel.findByText("Falló")).toBeDefined();
    expect(panel.getByText("Ejecución 1")).toBeDefined();
    expect(panel.getAllByText("Revisar criterio")).toHaveLength(2);
    expect(panel.queryByRole("button", {name: "Abrir hilo de Volta"})).toBeNull();
    fireEvent.click(panel.getByRole("button", {name: "Abrir hilo de Hume, ejecución 2"}));
    expect(panel.getByText("Observación inicial")).toBeDefined();
    expect(panel.getByText("Criterio verificado")).toBeDefined();
    expect(document.activeElement).toBe(panel.getByRole("heading", {name: "Hume"}));
    fireEvent.click(panel.getByRole("button", {name: "Volver a Agentes"}));
    expect(document.activeElement).toBe(panel.getByRole("button", {name: "Abrir hilo de Hume, ejecución 2"}));
    expect(screen.getByRole("textbox", {name: "Mensaje"})).toBeDefined();
  } finally {
    cambiarModo("calmo");
  }
});

it("manda solo, una vez, el mensaje inicial ya confirmado (fase de la fundación)", async () => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false});
  });
  vi.stubGlobal("fetch", fetcher);
  const alEnviar = vi.fn();
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false} initialMessage="/active-orchestrator kb" enviarAlAbrir
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project", running: true}}
    onSendInitial={alEnviar} onStop={() => {}} /></ProveedorIdioma>);
  await vi.waitFor(() => expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/send"))).toHaveLength(1));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
  expect(JSON.parse(String(request?.body)).text).toBe("/active-orchestrator kb");
  await vi.waitFor(() => expect(alEnviar).toHaveBeenCalledTimes(1));
  expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/send"))).toHaveLength(1);
});

function chatClaude() {
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    opciones={{modelos: ["sonnet"], esfuerzos: []}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
}

it("trae a la vista el comando marcado al recorrer la lista con las flechas", async () => {
  const mover = vi.fn();
  Element.prototype.scrollIntoView = mover;
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false,
    commands: ["a", "b", "c"].map(name => ({name, kind: "command", stack: false}))})));
  chatClaude();

  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(caja, {target: {value: "/"}});
  await screen.findByRole("listbox");
  mover.mockClear();
  fireEvent.keyDown(caja, {key: "ArrowDown"});
  expect(mover).toHaveBeenCalledWith({block: "nearest"});
  expect(mover.mock.contexts.at(-1)).toBe(screen.getByRole("option", {selected: true}));
  delete (Element.prototype as {scrollIntoView?: unknown}).scrollIntoView;
});

it("ofrece los modelos que informa el agente, con su nombre", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false,
    models: [{id: "sonnet", name: "Sonnet 5.5"}, {id: "fable", name: "Fable 5.2"}]})));
  chatClaude();

  fireEvent.click(await screen.findByRole("button", {name: /modelo/i}));
  expect(await screen.findByText("Fable 5.2")).toBeDefined();
  expect(screen.getByText("Sonnet 5.5")).toBeDefined();
});

it("permite cerrar el aviso de un adjunto rechazado", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false})));
  chatClaude();

  await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [new File(["x"], ".env")]}});
  const cerrar = await screen.findByRole("button", {name: "Cerrar el aviso"});
  fireEvent.click(cerrar);
  expect(screen.queryByRole("button", {name: "Cerrar el aviso"})).toBeNull();
});

it("adjunta una imagen pegada y la manda aparte del texto, aun sin escribir nada", async () => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true, attachments: ["image/png"]}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  const captura = new File(["png"], "captura.png", {type: "image/png"});
  // Con texto en el portapapeles (celdas de Excel) no se adjunta la imagen que lo acompaña.
  fireEvent.paste(caja, {clipboardData: {files: [captura], getData: () => "a1	b1"}});
  expect(screen.queryByRole("button", {name: "Quitar captura.png"})).toBeNull();
  fireEvent.paste(caja, {clipboardData: {files: [captura], getData: () => ""}});
  await screen.findByRole("button", {name: "Quitar captura.png"});
  fireEvent.click(screen.getByRole("button", {name: "Enviar"}));
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(true));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
  expect(JSON.parse(String(request?.body))).toEqual({projectId: "project", id: "chat", text: "",
    attachments: [{name: "captura.png", data: "cG5n"}]});
});

it("con «$» ofrece las skills que el agente llama así y las escribe con su signo", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false, commands: [
    {name: "sdd-apply", kind: "skill", stack: true, trigger: "$"},
    {name: "compact", kind: "command", stack: false},
  ]})));
  chatClaude();

  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(caja, {target: {value: "$"}});
  expect(within(await screen.findByRole("listbox")).getAllByRole("option")).toHaveLength(1);
  fireEvent.keyDown(caja, {key: "Enter"});
  expect((caja as HTMLTextAreaElement).value).toBe("$sdd-apply ");
});

it("muestra el porcentaje de contexto usado y las insignias de guardado y hooks", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false,
    context: {used: 50000, window: 200000}, persisted: true, hooks: true})));
  cambiarModo("detallado");
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  const dato = await screen.findByText("Contexto: 25 % usado");
  // El tooltip describe el valor que se muestra, no la falta de dato.
  expect(dato.getAttribute("title")).not.toContain("todavía no informó");
  expect(dato.getAttribute("title")).toContain("50.000");
  expect(screen.getByText("Conversación guardada en ~/.claude")).toBeDefined();
  expect(screen.getByText("Hooks y reglas locales activos")).toBeDefined();
  cambiarModo("calmo");
});

it("marca los modelos anteriores en el selector", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false,
    models: [{id: "a", name: "Actual"}, {id: "b", name: "Viejo", overflow: true}]})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: /^Elegir modelo/}));
  expect(await screen.findByText("Viejo (anterior)")).toBeDefined();
});

it("muestra una imagen guardada aunque el mensaje no tenga texto", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [
    {sequence: 1, type: "user.message", id: "image", history: true, historyImage: true},
    {sequence: 2, type: "assistant.completed", id: "response", text: "Respuesta conservada", history: true},
  ], running: true, dropped: false})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  expect(await screen.findByText(/Adjunto en esta conversación/)).toBeDefined();
  expect(screen.getByText("Respuesta conservada")).toBeDefined();
  expect(screen.queryByRole("img")).toBeNull();
});

it("Codex resuelve los cuatro comandos de inspección sin enviar otro turno", async () => {
  let memoriaDisponible = false;
  const fetcher = vi.fn(async (route: string) => {
    if (route.includes("/review?")) return Response.json({available: true, diff: ""});
    if (route.includes("/catalog?") && route.includes("kind=mcp")) {
      return Response.json({servers: [{name: "engram", status: "ready", tools: ["search"]},
        {name: "figma", status: "authenticationRequired"}, {name: "drive", status: "failed"}]});
    }
    if (route.includes("/catalog?") && route.includes("kind=memories")) {
      return Response.json(memoriaDisponible ? {ready: true, consolidatedThreads: 20} : {status: "unsupported"});
    }
    return Response.json({events: [], running: true, dropped: false, details: {provider: "Proveedor sintético"},
      permissionMode: "read-only", commands: [{name: "compact", kind: "command", stack: false}]});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project/isolated", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  const editor = await screen.findByRole("textbox", {name: "Mensaje"});
  const ejecutar = (comando: string) => {
    fireEvent.change(editor, {target: {value: comando}});
    fireEvent.keyDown(editor, {key: "Enter"});
  };
  ejecutar("/mcp");
  const mcp = await screen.findByRole("region", {name: "Servidores MCP observados"});
  expect(await within(mcp).findByText("engram")).toBeDefined();
  expect(within(mcp).getByText("Herramientas observadas: search")).toBeDefined();
  expect(within(mcp).getByText("Requiere conexión de la cuenta")).toBeDefined();
  expect(within(mcp).getByText("Error")).toBeDefined();
  expect(editor).toHaveProperty("value", "");
  fireEvent.click(within(mcp).getByRole("button", {name: "Cerrar inspección"}));
  expect(document.activeElement).toBe(editor);

  ejecutar("/status");
  const status = await screen.findByRole("region", {name: "Estado de la sesión"});
  expect(within(status).getByText("Proveedor sintético")).toBeDefined();
  expect(within(status).getByText("Solo lectura")).toBeDefined();

  ejecutar("/review");
  const review = await screen.findByRole("region", {name: "Revisar cambios locales"});
  expect(await within(review).findByText(/Compara la carpeta de la sesión con el último commit/)).toBeDefined();

  ejecutar("/memories");
  const memories = await screen.findByRole("region", {name: "Preparación de memoria v2"});
  expect(await within(memories).findByText("El App Server no ofrece esta operación.")).toBeDefined();
  fireEvent.click(within(memories).getByRole("button", {name: "Cerrar inspección"}));
  memoriaDisponible = true;
  ejecutar("/memories");
  const memoria = await screen.findByRole("region", {name: "Preparación de memoria v2"});
  expect(await within(memoria).findByText("Codex alcanzó el umbral de preparación de memoria v2.")).toBeDefined();
  expect(within(memoria).getByText("Hilos consolidados: 20")).toBeDefined();
  expect(within(memoria).getByText(/La activación de la función se configura por separado/)).toBeDefined();
  expect(fetcher.mock.calls.map(([route]) => route).some(route => route.endsWith("/send"))).toBe(false);
});

it.each([0, 128])("pide una revisión por cada diagnóstico Git y muestra el resultado autorizado (salida %i)", async exitCode => {
  const fetcher = vi.fn(async (route: string, request?: RequestInit) => {
    if (route === "/api/v1/chat/git-diagnostic?projectId=project&id=chat") {
      return Response.json({challenge: "solo-para-esta-operacion"});
    }
    if (route === "/api/v1/chat/git-diagnostic" && request?.method === "POST") {
      return Response.json({ordinary: 7, renamed: 2, unmerged: 3, exitCode, output: "texto privado", paths: ["archivo privado"]});
    }
    return Response.json({events: [], running: true, dropped: false});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project/worktree", running: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  const editor = await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(editor, {target: {value: "/status"}});
  fireEvent.keyDown(editor, {key: "Enter"});
  const panel = within(await screen.findByRole("region", {name: "Estado de la sesión"}));
  const preparar = () => fireEvent.click(panel.getByRole("button", {name: "Revisar diagnóstico Git"}));
  const llamadas = () => fetcher.mock.calls.filter(([route]) => route.includes("/git-diagnostic"));
  const publicar = () => llamadas().filter(([, request]) => request?.method === "POST");
  expect(llamadas()).toHaveLength(0);

  preparar();
  await panel.findByRole("button", {name: "Autorizar y resumir cambios preparados"});
  const nota = panel.getByText(/solo lectura al proyecto y sus metadatos Git locales, sin red/);
  expect(document.activeElement).toBe(nota);
  expect(llamadas()).toHaveLength(1);
  expect(publicar()).toHaveLength(0);
  fireEvent.click(panel.getByRole("button", {name: "Cancelar"}));
  expect(publicar()).toHaveLength(0);
  expect(document.activeElement).toBe(panel.getByRole("button", {name: "Revisar diagnóstico Git"}));

  preparar();
  const autorizar = await panel.findByRole("button", {name: "Autorizar y resumir cambios preparados"});
  fireEvent.click(autorizar);
  fireEvent.click(autorizar);
  expect(await panel.findByText("Código de salida")).toBeDefined();
  expect(panel.getByRole("status").textContent).toBe(exitCode === 0
    ? "Cambios ordinarios7Renombres2Conflictos3Código de salida0" : "Código de salida128");
  expect(panel.queryByText(/texto privado|archivo privado|solo-para-esta-operacion/)).toBeNull();
  expect(llamadas()).toHaveLength(3);
  expect(publicar()).toHaveLength(1);
  expect(JSON.parse(String(publicar()[0]?.[1]?.body))).toEqual({projectId: "project", id: "chat", challenge: "solo-para-esta-operacion"});
  expect(panel.queryByRole("button", {name: "Autorizar y resumir cambios preparados"})).toBeNull();
});

it.each([
  {confirmado: false, status: 503, aviso: "El diagnóstico Git no está disponible para esta sesión."},
  {confirmado: true, status: 503, aviso: "El diagnóstico Git no está disponible para esta sesión."},
  {confirmado: true, status: 422, aviso: "La salida alcanzó el límite de 4 KiB. Prepará menos archivos y volvé a intentar el diagnóstico."},
])("muestra el aviso del diagnóstico Git (HTTP $status, confirmado: $confirmado)", async ({confirmado, status, aviso}) => {
  vi.stubGlobal("fetch", vi.fn(async (route: string) => {
    if (!route.includes("/git-diagnostic")) return Response.json({events: [], running: true, dropped: false});
    if (confirmado && route.includes("/git-diagnostic?")) return Response.json({challenge: "fixture"});
    return new Response("Información interna", {status});
  }));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  const editor = await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(editor, {target: {value: "/status"}});
  fireEvent.keyDown(editor, {key: "Enter"});
  const panel = within(await screen.findByRole("region", {name: "Estado de la sesión"}));
  fireEvent.click(panel.getByRole("button", {name: "Revisar diagnóstico Git"}));
  if (confirmado) fireEvent.click(await panel.findByRole("button", {name: "Autorizar y resumir cambios preparados"}));
  expect(await panel.findByText(aviso)).toBeDefined();
  expect(panel.queryByRole("button", {name: "Autorizar y resumir cambios preparados"})).toBeNull();
  expect(panel.queryByText("Información interna")).toBeNull();
});

it("muestra el estado y retorno de comandos de Codex sin texto de salida", async () => {
  const events: EventoChat[] = [
    {sequence: 1, type: "tool.used", id: "ok", text: "Bash"},
    {sequence: 2, type: "tool.result", id: "ok", commandStatus: "completed", exitCode: 0},
    {sequence: 3, type: "tool.used", id: "declined", text: "Bash"},
    {sequence: 4, type: "tool.result", id: "declined", commandStatus: "declined"},
  ];
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events, running: true, dropped: false})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  expect(await screen.findByText("Comando finalizado · Código de salida 0")).toBeDefined();
  expect(await screen.findByText("Comando rechazado")).toBeDefined();
  expect(screen.queryByText(/Está ejecutando un comando/)).toBeNull();
});

it("muestra fuentes informadas por Codex y separa las búsquedas sin fuentes de una falla MCP", async () => {
  const events: EventoChat[] = [
    {sequence: 1, type: "tool.used", id: "web", text: "WebSearch"},
    {sequence: 2, type: "tool.result", id: "web", webSearch: {sources: [
      {url: "https://docs.example.org/reference", host: "docs.example.org", title: "<Referencia>"},
      {url: "javascript:alert(1)", host: "ejemplo.org"},
      {host: "youtube.com"},
      {host: "youtube.com"},
    ]}},
    {sequence: 3, type: "tool.used", id: "no-sources", text: "WebSearch"},
    {sequence: 4, type: "tool.result", id: "no-sources", webSearch: {}},
    {sequence: 5, type: "tool.used", id: "mcp", text: "browser.inspect"},
    {sequence: 6, type: "tool.result", id: "mcp", failed: true},
    {sequence: 7, type: "approval.decision", decision: "deny"},
  ];
  const fetcher = vi.fn(async (_: string) => Response.json({events, running: true, dropped: false}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const list = await screen.findByLabelText("Fuentes informadas por Codex");
  expect(list.closest("details")?.open).toBe(false);
  expect(await screen.findByText("Codex no informó fuentes disponibles.")).toBeDefined();
  expect(await screen.findByText("Falló la herramienta")).toBeDefined();
  expect(await screen.findByText("Se rechazó el cambio.")).toBeDefined();
  const source = within(list).getByText("<Referencia>");
  expect(source.tagName).toBe("A");
  expect(source.getAttribute("href")).toBe("https://docs.example.org/reference");
  expect(source.getAttribute("rel")).toBe("noreferrer");
  expect(source.getAttribute("target")).toBe("_blank");
  expect(within(list).getByText("ejemplo.org").tagName).toBe("SPAN");
  expect(within(list).getAllByText("youtube.com").every(source => source.tagName === "SPAN")).toBe(true);
  expect(within(list).getAllByText("Dirección completa omitida por privacidad.")).toHaveLength(2);
  expect(list.querySelectorAll("a")).toHaveLength(1);
  expect(fetcher.mock.calls.every(([route]) => route.startsWith("/api/v1/"))).toBe(true);
});

it("muestra y amplía una imagen de Codex y abre recursos embebidos como texto plano", async () => {
  const crear = vi.fn((blob: Blob) => blob.type.startsWith("text/") ? "blob:texto" : "blob:imagen");
  const revocar = vi.fn();
  vi.stubGlobal("URL", class extends URL {
    static createObjectURL = crear;
    static revokeObjectURL = revocar;
  });
  const fetcher = vi.fn(async (route: string) => {
    if (route.includes("/media?")) return new Response(new Uint8Array([1, 2, 3]), {headers: {"Content-Type": "image/png"}});
    return Response.json({events: [
      {sequence: 1, type: "tool.used", id: "result", text: "fixture.capture"},
      {sequence: 2, type: "tool.result", id: "result", images: [{id: "pic", mime: "image/png"}],
        textArtifacts: [{name: "informe.csv", text: "<script>no ejecutar</script>"}], artifactUnavailable: true},
    ], running: true, dropped: false});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  const recurso = (await screen.findByText("Usó una herramienta")).closest("details")!;
  expect(recurso.open).toBe(false);
  expect(crear).not.toHaveBeenCalled();
  expect(fetcher.mock.calls.some(([route]) => route.includes("/media?"))).toBe(false);
  recurso.open = true;
  fireEvent(recurso, new Event("toggle"));
  await within(recurso).findByText("informe.csv");
  expect(within(recurso).getByText("<script>no ejecutar</script>")).toBeDefined();
  expect(recurso.querySelector("script")).toBeNull();
  const abrir = await within(recurso).findByRole("link", {name: "Abrir informe.csv como texto"});
  expect(abrir.getAttribute("href")).toBe("blob:texto");
  expect(abrir.getAttribute("rel")).toBe("noreferrer");
  expect(crear.mock.calls.some(([blob]) => blob?.type === "text/plain;charset=utf-8")).toBe(true);
  const ampliar = await within(recurso).findByRole("button", {name: /ampliar/i});
  expect(ampliar.getAttribute("aria-pressed")).toBe("false");
  fireEvent.click(ampliar);
  expect(ampliar.getAttribute("aria-pressed")).toBe("true");
  expect(within(recurso).getByText("Hay un artefacto que esta sesión no puede mostrar.")).toBeDefined();
  const consultas = fetcher.mock.calls.map(([route]) => route).filter(route => route.includes("/media?"));
  expect(consultas).toEqual(["/api/v1/chat/media?projectId=project&chat=chat&id=pic"]);
  recurso.open = false;
  fireEvent(recurso, new Event("toggle"));
  await vi.waitFor(() => expect(revocar.mock.calls.map(([url]) => url).sort()).toEqual(["blob:imagen", "blob:texto"]));
});

it.each(["disponible", "vencida", "grande", "actualizar", "enviar", "escape"])("protege el borrador al anotar (%s)", async caso => {
  let consultas = 0;
  let liberarMedio = (_respuesta: Response) => {};
  const medioPendiente = new Promise<Response>(resolve => { liberarMedio = resolve; });
  const respuestaPNG = () => new Response(new Uint8Array([1, 2]), {headers: {"Content-Type": "image/png"}});
  const demora = caso === "actualizar" || caso === "enviar" || caso === "escape";
  const fetcher = vi.fn(async (route: string) => {
    if (route.includes("/media?")) {
      consultas++;
      if (consultas === 2) {
        if (caso === "vencida") return new Response(null, {status: 404});
        if (demora) return medioPendiente;
      }
      return respuestaPNG();
    }
    if (route.endsWith("/send") || route.endsWith("/interrupt")) return new Response(null, {status: 204});
    return Response.json({events: [
      {sequence: 1, type: "tool.used", id: "item", text: "fixture.capture"},
      {sequence: 2, type: "tool.result", id: "item", images: [{id: "input", mime: "image/png"}]},
    ], running: true, busy: caso === "escape", dropped: false});
  });
  const trazos = {drawImage: vi.fn(), strokeRect: vi.fn(), fillRect: vi.fn(), fillText: vi.fn()};
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(trazos as unknown as CanvasRenderingContext2D);
  vi.spyOn(HTMLCanvasElement.prototype, "toBlob").mockImplementation(callback => {
    callback(new Blob([caso === "grande" ? new Uint8Array(MAX_IMAGEN + 1) : "png"], {type: "image/png"}));
  });
  vi.spyOn(HTMLImageElement.prototype, "naturalWidth", "get").mockReturnValue(320);
  vi.spyOn(HTMLImageElement.prototype, "naturalHeight", "get").mockReturnValue(180);
  vi.stubGlobal("fetch", fetcher);
  vi.stubGlobal("URL", class extends URL {
    static createObjectURL = () => "blob:captura";
    static revokeObjectURL = () => {};
  });
  try {
    render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
      perfil={{chat: true, approvals: true, diff: true, attachments: ["image/png"]}}
      sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
        directory: "/project", running: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
    const herramienta = (await screen.findByText("Usó una herramienta")).closest("details")!;
    herramienta.open = true;
    fireEvent(herramienta, new Event("toggle"));
    function agregarPNG(nombre: string) {
      fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [new File(["png"], nombre, {type: "image/png"})]}});
      return screen.findByRole("button", {name: `Quitar ${nombre}`});
    }
    const anterior = caso === "actualizar" || caso === "enviar" ? await agregarPNG("anterior.png") : undefined;
    fireEvent.click(await within(herramienta).findByRole("button", {name: "Anotar imagen"}));
    const region = screen.getByRole("group", {name: "Área de la anotación"});
    fireEvent.keyDown(region, {key:"ArrowRight"});
    fireEvent.change(screen.getByRole("textbox", {name: "Nota opcional"}), {target: {value:"Revisar área"}});
    fireEvent.click(screen.getByRole("button", {name: "Adjuntar al borrador"}));
    if (caso === "actualizar") {
      fireEvent.click(anterior!);
      await agregarPNG("actual.png");
    } else if (caso === "enviar") {
      fireEvent.click(screen.getByRole("button", {name:"Enviar"}));
      await vi.waitFor(() => expect(screen.queryByText("anterior.png")).toBeNull());
    } else if (caso === "escape") {
      fireEvent.keyDown(region, {key:"Escape"});
      expect(screen.queryByRole("textbox", {name:"Nota opcional"})).toBeNull();
    }
    if (demora) await act(async () => liberarMedio(respuestaPNG()));

    if (caso === "vencida" || caso === "grande") {
      const mensaje = caso === "vencida" ? "La captura puede haber dejado de estar disponible" : "máximo 3,7 MB por imagen";
      expect((await screen.findByRole("alert")).textContent).toContain(mensaje);
      expect(screen.getByRole("textbox", {name:"Nota opcional"})).toBeDefined();
      expect(screen.queryByText("captura-anotada.png")).toBeNull();
    } else if (caso === "escape") {
      expect(screen.queryByText("captura-anotada.png")).toBeNull();
      expect(trazos.drawImage).not.toHaveBeenCalled();
    } else {
      expect(await screen.findByText("captura-anotada.png")).toBeDefined();
      expect(screen.queryByText("anterior.png")).toBeNull();
      if (caso === "actualizar") expect(screen.getByText("actual.png")).toBeDefined();
      const [x] = trazos.strokeRect.mock.calls[0]!;
      expect(x).toBeCloseTo(70.4);
      expect(trazos.fillText).toHaveBeenCalledWith("Revisar área", expect.any(Number), expect.any(Number), expect.any(Number));
    }
    expect(consultas).toBe(2);
    expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/send"))).toHaveLength(caso === "enviar" ? 1 : 0);
    expect(fetcher.mock.calls.some(([route]) => route.endsWith("/interrupt"))).toBe(false);
  } finally {
    cleanup();
    vi.restoreAllMocks();
  }
});

it("deja en la conversación el aviso de una edición rechazada sin mostrarla, aunque termine el turno", async () => {
  const events = [
    {sequence: 1, type: "turn.started"},
    {sequence: 2, type: "edit.declined", detail: "src/app.txt"},
    {sequence: 3, type: "edit.declined"},
    {sequence: 4, type: "turn.completed"},
  ];
  vi.stubGlobal("fetch", vi.fn(async (_: string) => Response.json({events, running: true, dropped: false})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}} onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  expect(await screen.findByText("Se rechazó una edición de src/app.txt sin mostrártela. No se aplicó.")).toBeDefined();
  expect(screen.getByText("Se rechazó una edición sin mostrártela. No se aplicó.")).toBeDefined();
});
