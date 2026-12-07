import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";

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

  const datos = await screen.findByRole("region", {name: "Qué datos recibe el agente"});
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

it("closes and reopens the data disclosure without losing the composer", async () => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false, details: {provider: "Proveedor"}});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/isolated", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  await screen.findByRole("region", {name: "Qué datos recibe el agente"});
  fireEvent.click(screen.getByRole("button", {name: "Ocultar qué datos recibe el agente"}));
  expect(screen.queryByRole("region", {name: "Qué datos recibe el agente"})).toBeNull();
  expect(screen.getByRole("textbox", {name: "Mensaje"})).toBeDefined();

  fireEvent.click(screen.getByRole("button", {name: "Qué datos recibe el agente"}));
  expect(await screen.findByRole("region", {name: "Qué datos recibe el agente"})).toBeDefined();
});

it("opens the existing approval in Action from Details and sends only one decision", async () => {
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

  const review = await screen.findByRole("button", {name: "Revisar permiso pendiente"});
  const action = screen.getByRole("tab", {name: "Acción"});
  const details = screen.getByRole("tab", {name: "Detalles"});
  fireEvent.click(details);
  // La rama vive en la franja de contexto; el panel de detalles no la repite.
  expect(within(screen.getByRole("tabpanel", {name: "Detalles"})).queryByText("feature/work")).toBeNull();
  expect(screen.queryByRole("button", {name: "Aprobar"})).toBeNull();

  fireEvent.click(review);
  expect(document.activeElement).toBe(action);
  const panel = screen.getByRole("tabpanel", {name: "Acción"});
  expect(within(panel).getByLabelText("Cambios solicitados").textContent).toContain("- Antes\n+ Después");
  fireEvent.click(within(panel).getByRole("button", {name: "Aprobar"}));
  fireEvent.click(details);
  fireEvent.click(review);
  const approve = within(panel).getByRole("button", {name: "Aprobar"});
  expect((approve as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(approve);
  expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/decision"))).toHaveLength(1);
});

it("keeps the session panel in view while an approval is pending, even if it was hidden", async () => {
  localStorage.setItem("active-stack.grilla.chat.project", JSON.stringify({
    layout: [{i: "conversacion", x: 0, y: 0, w: 8, h: 14}, {i: "sesion", x: 8, y: 0, w: 4, h: 14}], ocultos: ["sesion"],
  }));
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({
    events: [], running: true, dropped: false,
    pending: {id: "review", operation: "edit", path: "work.md", before: "Antes", after: "Después",
      expiresAt: new Date(Date.now() + 60_000).toISOString()},
  })));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/branch", branch: "feature/work", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  await screen.findByRole("button", {name: "Revisar permiso pendiente"});
  expect(await screen.findByRole("region", {name: "Información de la sesión"})).toBeDefined();
  expect(screen.queryByRole("button", {name: "Ocultar Información de la sesión"})).toBeNull();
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
  const datos = await screen.findByRole("region", {name: "Qué datos recibe el agente"});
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
  const selector = visible ? await screen.findByRole("combobox", {name: "Permisos del chat"}) : screen.queryByRole("combobox", {name: "Permisos del chat"});
  expect(Boolean(selector)).toBe(visible);
  if (!visible) return;
  fireEvent.change(selector!, {target: {value: "read"}});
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

  const selector = await screen.findByRole("combobox", {name: "Permisos del chat"});
  expect(within(selector).getAllByRole("option").map(o => o.textContent)).toEqual([
    "Manual (pedir permiso)", "Planificación (solo analiza)", "Aceptar ediciones", "Automático", "Omitir permisos"]);

  fireEvent.change(selector, {target: {value: "bypassPermissions"}});
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/permissions"))).toBe(false);
  fireEvent.click(await screen.findByRole("button", {name: "Activar"}));
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/permissions"))).toBe(true));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/permissions"))!;
  expect(JSON.parse(String(request?.body))).toMatchObject({level: "bypassPermissions", confirm: true});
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

it("deja cambiar entre calmo y detallado sin salir de la sesión", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({events: [], running: true, dropped: false})));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  await screen.findByRole("textbox", {name: "Mensaje"});
  const grupo = screen.getByRole("group", {name: "Nivel de detalle"});
  fireEvent.click(within(grupo).getByRole("button", {name: "Detallado"}));
  expect(within(grupo).getByRole("button", {name: "Detallado"}).getAttribute("aria-pressed")).toBe("true");
  expect(document.documentElement.dataset.modo).toBe("detallado");
  fireEvent.click(within(grupo).getByRole("button", {name: "Calmo"}));
});
