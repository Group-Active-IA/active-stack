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
  expect(within(screen.getByRole("tabpanel", {name: "Detalles"})).getByText("feature/work")).toBeDefined();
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

it("keeps the conversation reduced while an approval is pending so the decision stays reachable", async () => {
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
  const ampliar = screen.getByRole("button", {name: "Ampliar conversación"});
  fireEvent.click(ampliar);
  // The side panel holding Approve/Reject is hidden while expanded, so expansion must not stick.
  expect(screen.getByRole("button", {name: "Ampliar conversación"}).getAttribute("aria-expanded")).toBe("false");
});

it.each([
  {tier: "estricto", fallback: true, broadPermissions: false, label: "Estricto"},
  {tier: "balanceado", fallback: false, broadPermissions: true, label: "Balanceado"},
  {tier: "bypass", fallback: false, broadPermissions: true, label: "Bypass (con sandbox)"},
])("presents the effective profile $tier and its permissions", async ({tier, fallback, broadPermissions, label}) => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({
    events: [], running: true, dropped: false,
    details: {permissionTier: tier, permissionFallback: fallback, broadPermissions},
    // A Bypass session must never offer a confirmation, even if there is a stale pending frame.
    pending: tier === "bypass" ? {
      id: "stale", operation: "edit", path: "work.md", before: "Antes", after: "Después",
      expiresAt: new Date(Date.now() + 60_000).toISOString(),
    } : undefined,
  })));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project/worktree", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const heading = screen.getByRole("heading", {name: "Conversación"}).closest("header")!;
  expect(await within(heading).findByText(label)).toBeDefined();
  expect(Boolean(screen.queryByText(/se aplicó Estricto porque/i))).toBe(fallback);
  expect(Boolean(screen.queryByText(/puede escribir en la carpeta de esta sesión sin pedir confirmación/i))).toBe(broadPermissions);
  expect(screen.queryByRole("button", {name: "Aprobar"})).toBeNull();
  expect(screen.queryByRole("button", {name: "Revisar permiso pendiente"})).toBeNull();
  fireEvent.click(screen.getByRole("tab", {name: "Detalles"}));
  const details = within(screen.getByRole("tabpanel", {name: "Detalles"}));
  expect(details.getByText(label)).toBeDefined();
  expect(details.getByText("/project/worktree")).toBeDefined();
});

it("updates one command entry with its actual output, exit code and blocked reason", async () => {
  const command = {id: "git", command: "git status", directory: "/project/worktree"};
  let finishCommand = () => {};
  const completion = new Promise<void>(resolve => { finishCommand = resolve; });
  vi.stubGlobal("fetch", vi.fn(async (route: string) => {
    if (route.includes("after=1")) await completion;
    return Response.json({
      running: true, dropped: false,
      hasMore: route.includes("after=0"),
      events: route.includes("after=0") ? [
        {sequence: 1, type: "command.started", command: {...command, status: "inProgress"}},
      ] : route.includes("after=1") ? [
        {sequence: 2, type: "command.completed", command: {
          ...command, status: "completed", exitCode: 0, output: "<img src=fixture>\nOn branch feature", truncated: true,
        }},
        {sequence: 3, type: "command.completed", command: {
          ...command, id: "blocked", command: "git fetch", status: "declined", reason: "sandbox",
        }},
      ] : [],
    });
  }));
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project/worktree", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const log = within(await screen.findByRole("log", {name: "Conversación"}));
  expect(await log.findByText("En ejecución")).toBeDefined();
  finishCommand();
  expect(await log.findByText("Código de salida 0")).toBeDefined();
  expect(log.getAllByText("git status")).toHaveLength(1);
  expect(log.getByText("Salida truncada")).toBeDefined();
  expect(log.getByText(/<img src=fixture>/)).toBeDefined();
  expect(log.queryByRole("img")).toBeNull();
  expect(log.getByText("git fetch")).toBeDefined();
  expect(log.getByText(/El comando requería salir del sandbox/i)).toBeDefined();
  expect(log.queryByText("En ejecución")).toBeNull();
});
