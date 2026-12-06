import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { SelectorIdioma } from "../shell/SelectorIdioma";
import { ListaProyectos, RegistroProyectos } from "./RegistroProyectos";

const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
const close = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "close");

beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value(this: HTMLDialogElement) {
      if (!this.open) return;
      this.open = false;
      this.dispatchEvent(new Event("close"));
    } },
  });
});
afterEach(() => {
  cleanup();
  if (showModal) Object.defineProperty(HTMLDialogElement.prototype, "showModal", showModal);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  if (close) Object.defineProperty(HTMLDialogElement.prototype, "close", close);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  sessionStorage.clear();
  window.location.hash = "";
});

describe("registro de proyectos", () => {
  it("elige una carpeta del servidor y muestra los indicadores antes de registrar", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({ path: "", display: "/home", children: ["demo"] }))
      .mockResolvedValueOnce(Response.json({ path: "demo", display: "/home/demo", children: [] }))
      .mockResolvedValueOnce(Response.json({ git: true, openSpec: false, foundation: false,
        gitInfo: { available: true, branch: "feature/demo", detached: false, worktrees: 1 }, checks: [
          { id: "git", status: "present", source: ".git" },
          { id: "foundation", status: "missing", source: ".active-orchestrator-state.json" },
          { id: "roadmap", status: "missing", source: "CHANGES.md" },
          { id: "design", status: "missing", source: "design-system/README.md" },
          { id: "openSpec", status: "missing", source: "openspec" },
          { id: "agentRules", status: "unreadable", source: "AGENTS.md" },
        ],
      }))
      .mockResolvedValueOnce(Response.json({ id: "demo-id", name: "demo", path: "/home/demo" }));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", { name: "Elegir carpeta" }));
    fireEvent.click(await screen.findByRole("button", { name: "demo" }));
    await screen.findByText("/home/demo");
    fireEvent.click(screen.getByRole("button", { name: "Usar esta carpeta" }));
    expect(await screen.findByText("Detectado")).toBeDefined();
    expect(screen.getByText("feature/demo")).toBeDefined();
    expect(screen.getByText(".git").closest("dl")?.querySelectorAll("dt")).toHaveLength(6);
    expect(screen.getByText("CHANGES.md").closest("div")?.textContent).toContain("Sin detectar");
    expect(screen.getByText("AGENTS.md").closest("div")?.textContent).toContain("No se pudo leer");
    expect(enviar).toHaveBeenCalledTimes(3);
    fireEvent.click(screen.getByRole("button", { name: "Agregar al panel" }));
    expect(enviar.mock.calls[3]?.[0]).toBe("/api/v1/projects");
    expect(JSON.parse(enviar.mock.calls[3]?.[1]?.body)).toEqual({ action: "open", path: "demo" });
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/demo-id/resumen"));
  });

  it("espera la confirmación antes de crear y muestra un destino ocupado", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({ path: "", display: "/home", children: [] }))
      .mockResolvedValueOnce(Response.json({ error: "exists" }, { status: 409 }));
    render(<ProveedorIdioma inicial="es"><SelectorIdioma /><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", { name: /Crear carpeta nueva/ }));
    fireEvent.change(screen.getByLabelText("Nombre del proyecto"), { target: { value: "demo" } });
    fireEvent.click(screen.getByRole("button", { name: "Elegir carpeta" }));
    await screen.findByText("/home");
    fireEvent.click(screen.getByRole("button", { name: "Usar esta carpeta" }));
    fireEvent.click(screen.getByRole("button", { name: "Continuar" }));
    expect(enviar).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Confirmar" }));
    expect((await screen.findByRole("alert")).textContent).toContain("La carpeta de destino ya existe.");
    expect(JSON.parse(enviar.mock.calls[1]?.[1]?.body)).toEqual({ action: "create", path: "", name: "demo", confirmed: true });
    fireEvent.click(screen.getByRole("button", { name: "EN" }));
    expect(screen.getByRole("alert").textContent).toContain("The destination folder already exists.");
    expect(enviar).toHaveBeenCalledTimes(2);
  });

  it("inspecciona y registra una carpeta nativa con el identificador y nunca con la ruta mostrada", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({path:"D:\\trabajo\\demo", selection:"permiso-de-prueba"}))
      .mockResolvedValueOnce(Response.json({git:true, openSpec:false, foundation:false,
        gitInfo:{available:true, branch:"nativa", detached:false, worktrees:1},
        checks:[{id:"git", status:"present", source:".git"}],
      }))
      .mockResolvedValueOnce(Response.json({id:"native-id", name:"demo", path:"D:\\trabajo\\demo"}));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta del sistema"}));
    expect(await screen.findByText("nativa")).toBeDefined();
    expect(enviar.mock.calls.map(([route, options]) => [route, options.method, JSON.parse(options.body)])).toEqual([
      ["/api/v1/projects/native-directory","POST",{action:"open"}],
      ["/api/v1/projects/inspect","POST",{selection:"permiso-de-prueba"}],
    ]);
    fireEvent.click(screen.getByRole("button", {name:"Agregar al panel"}));
    expect(JSON.parse(enviar.mock.calls[2]?.[1].body)).toEqual({action:"open", selection:"permiso-de-prueba", confirmed:true});
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/native-id/resumen"));
  });

  it("trata la cancelación nativa como neutra y explica cuándo usar el selector del panel", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({cancelled:true}))
      .mockResolvedValueOnce(Response.json({error:"native_picker_unavailable"}, {status:503}))
      .mockResolvedValueOnce(Response.json({path:"", display:"/home", children:[]}));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta del sistema"}));
    await vi.waitFor(() => expect(screen.queryByRole("button", {name:"Cancelar selección"})).toBeNull());
    expect(screen.queryByRole("alert")).toBeNull();
    fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta del sistema"}));
    expect((await screen.findByRole("alert")).textContent).toContain("Usá «Elegir carpeta» para buscar dentro de tu carpeta personal.");
    fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta"}));
    expect(await screen.findByText("/home")).toBeDefined();
  });

  it("revoca el permiso nativo al cambiar la operación antes de confirmar", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({path:"/destino", selection:"permiso-de-clon"}))
      .mockResolvedValueOnce(new Response(null,{status:204}));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", {name:/Clonar repositorio/}));
    fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta del sistema"}));
    expect(await screen.findByDisplayValue("/destino")).toBeDefined();
    fireEvent.click(screen.getByRole("button", {name:/Crear carpeta nueva/}));
    expect(enviar.mock.calls.map(([route, options]) => [route, options.method, JSON.parse(options.body)])).toEqual([
      ["/api/v1/projects/native-directory","POST",{action:"clone"}],
      ["/api/v1/projects/native-directory/revoke","POST",{selection:"permiso-de-clon"}],
    ]);
    expect(screen.queryByDisplayValue("/destino")).toBeNull();
  });

  it("cancela el selector del sistema y descarta un permiso recibido tarde", async () => {
    let responder: (response: Response) => void = () => {};
    const enviar = vi.fn()
      .mockImplementationOnce(() => new Promise<Response>(resolve => { responder = resolve; }))
      .mockResolvedValueOnce(new Response(null,{status:204}));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta del sistema"}));
    fireEvent.click(await screen.findByRole("button",{name:"Cancelar selección"}));
    expect(enviar.mock.calls[0]?.[1].signal.aborted).toBe(true);
    responder(Response.json({path:"/externa", selection:"permiso-tardio"}));
    await vi.waitFor(() => expect(enviar.mock.calls[1]?.[0]).toBe("/api/v1/projects/native-directory/revoke"));
    expect(screen.queryByDisplayValue("/externa")).toBeNull();
    expect(screen.getByRole("button", {name:"Elegir carpeta del sistema"})).toBe(document.activeElement);
  });

  it("mantiene la confirmación de clonación y conserva el selector personal si el destino externo no se puede anclar", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({path:"/destino", selection:"permiso-de-clon"}))
      .mockResolvedValueOnce(Response.json({error:"native_write_unavailable"}, {status:422}))
      .mockResolvedValueOnce(new Response(null,{status:204}));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", {name:/Clonar repositorio/}));
    fireEvent.change(screen.getByLabelText("URL del repositorio"),{target:{value:"https://example.test/local.git"}});
    fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta del sistema"}));
    expect(await screen.findByDisplayValue("/destino")).toBeDefined();
    fireEvent.click(screen.getByRole("button", {name:"Continuar"}));
    expect(enviar).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button",{name:"Confirmar"}));
    expect(JSON.parse(enviar.mock.calls[1]?.[1].body)).toEqual({
      action:"clone", selection:"permiso-de-clon", url:"https://example.test/local.git", confirmed:true,
    });
    expect((await screen.findByRole("alert")).textContent).toContain("dentro de tu carpeta personal para crear o clonar");
    expect(screen.getByRole("button",{name:"Elegir carpeta"})).toBeDefined();
  });

  it("expone un enlace compartible al resumen del proyecto", async () => {
    const enviar = vi.fn().mockResolvedValue(Response.json({ installedAgents: 0, projects: [
      { id: "id", name: "demo", path: "/home/demo", available: true, team: false,
        git: { available: false }, foundation: { status: "missing", complete: false }, sessions: [] },
    ] }));
    render(<ProveedorIdioma inicial="en"><ListaProyectos enviar={enviar} /></ProveedorIdioma>);
    const proyecto = await screen.findByRole("link", { name: "demo" });
    expect(proyecto.getAttribute("href")).toBe("#/proyectos/id/resumen");
    fireEvent.click(proyecto);
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/id/resumen"));
  });

  it("quita un proyecto del panel solo tras confirmar y vuelve a leer la lista", async () => {
    const tablero = { installedAgents: 0, projects: [
      { id: "id", name: "demo", path: "/home/demo", available: true, team: false,
        git: { available: false }, foundation: { status: "missing", complete: false }, sessions: [] },
    ] };
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json(tablero))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
      .mockResolvedValueOnce(Response.json({ installedAgents: 0, projects: [] }));
    render(<ProveedorIdioma inicial="es"><ListaProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(await screen.findByRole("button", { name: "Quitar el proyecto demo del panel" }));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Cancelar" }));
    expect(enviar).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Quitar el proyecto demo del panel" }));
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Quitar del panel" }));
    await vi.waitFor(() => expect(screen.queryByRole("link", { name: "demo" })).toBeNull());
    expect(enviar.mock.calls[1]?.[0]).toBe("/api/v1/projects/id/remove");
    expect(enviar.mock.calls[1]?.[1]?.method).toBe("POST");
  });

  it("abre el alta desde el tablero y al cerrar con Escape vuelve al disparador y conserva la búsqueda", async () => {
    const enviar = vi.fn().mockResolvedValue(Response.json({ installedAgents: 0, projects: [] }));
    render(<ProveedorIdioma inicial="es"><ListaProyectos enviar={enviar} /></ProveedorIdioma>);
    const busqueda = await screen.findByRole("searchbox", { name: "Buscar proyectos" }) as HTMLInputElement;
    fireEvent.change(busqueda, { target: { value: "demo" } });

    const enlace = screen.getByRole("link", { name: "Agregar proyecto" });
    enlace.focus();
    fireEvent.click(enlace);
    const modal = screen.getByRole<HTMLDialogElement>("dialog", { name: "Agregar proyecto" });
    expect(within(modal).getByRole("heading", { name: "Agregar proyecto" })).toBe(document.activeElement);
    expect(location.hash).toBe("");

    if (fireEvent(modal, new Event("cancel", { cancelable: true }))) modal.close();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(enlace).toBe(document.activeElement);
    expect(busqueda.value).toBe("demo");
    expect(enlace.getAttribute("href")).toBe("#/proyectos/nuevo");
  });

  it("mantiene el alta abierta al cerrar la confirmación anidada y registra al confirmarla", async () => {
    let completarAlta: (respuesta: Response) => void = () => {};
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({ installedAgents: 0, projects: [] }))
      .mockResolvedValueOnce(Response.json({ path: "", display: "/home", children: [] }))
      .mockImplementationOnce(() => new Promise<Response>(resolver => { completarAlta = resolver; }));
    render(<ProveedorIdioma inicial="es"><ListaProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("link", { name: "Agregar proyecto" }));
    const alta = screen.getByRole<HTMLDialogElement>("dialog", { name: "Agregar proyecto" });
    fireEvent.click(within(alta).getByRole("button", { name: /Crear carpeta nueva/ }));
    fireEvent.change(within(alta).getByLabelText("Nombre del proyecto"), { target: { value: "demo" } });
    fireEvent.click(within(alta).getByRole("button", { name: "Elegir carpeta" }));
    const selector = within(alta).getByRole("dialog", { name: "Elegir carpeta" });
    await within(selector).findByText("/home");
    fireEvent.click(within(selector).getByRole("button", { name: "Usar esta carpeta" }));
    expect(alta.open).toBe(true);

    const continuar = within(alta).getByRole("button", { name: "Continuar" });
    fireEvent.click(continuar);
    const confirmacion = within(alta).getByRole<HTMLDialogElement>("dialog", { name: "Crear carpeta" });
    if (fireEvent(confirmacion, new Event("cancel", { cancelable: true }))) confirmacion.close();
    expect(alta.open).toBe(true);
    expect(enviar).toHaveBeenCalledTimes(2);

    fireEvent.click(continuar);
    fireEvent.click(within(confirmacion).getByRole("button", { name: "Confirmar" }));
    expect(JSON.parse(enviar.mock.calls[2]?.[1]?.body)).toEqual({ action: "create", path: "", name: "demo", confirmed: true });
    expect(fireEvent(confirmacion, new Event("cancel", { cancelable: true }))).toBe(false);
    expect(confirmacion.open).toBe(true);
    completarAlta(Response.json({ id: "demo-id", name: "demo", path: "/home/demo" }));
    await vi.waitFor(() => expect(location.hash).toBe("#/proyectos/demo-id/resumen"));
  });

  it("muestra contadores reales, filtra proyectos y enlaza una revisión al chat que la pidió", async () => {
    const git = { available: true, branch: "feature/demo" };
    const agents = [{ id: "chat1", agent: "claude", agentName: "Claude Code", kind: "chat", needsReview: true }];
    const enviar = vi.fn().mockResolvedValue(Response.json({ installedAgents: 3, projects: [
      { id: "demo", name: "Demo", path: "/home/demo", available: true, team: true, git,
        foundation: { status: "available", step: "done", complete: true }, sessions: agents },
      { id: "otro", name: "Otro", path: "/home/otro", available: true, team: false,
        git: { available: false }, foundation: { status: "missing", complete: false }, sessions: [] },
    ] }));
    render(<ProveedorIdioma inicial="es"><ListaProyectos enviar={enviar} /></ProveedorIdioma>);
    expect(await screen.findByRole("link", { name: "Demo" })).toBeDefined();
    expect(enviar.mock.calls[0]?.[0]).toBe("/api/v1/projects/dashboard");
    const contadores = screen.getByText("Agentes instalados").closest("dl")!;
    expect(within(contadores).getByText("Agentes instalados").nextElementSibling?.textContent).toBe("3");
    expect(within(contadores).getByText("Sesiones abiertas").nextElementSibling?.textContent).toBe("1");
    expect(screen.getByText("feature/demo")).toBeDefined();
    expect(screen.getByText("Fundación completa")).toBeDefined();
    expect(screen.getByRole("link", { name: "Revisar diff" }).getAttribute("href")).toBe("#/proyectos/demo/sesiones?chat=chat1");
    fireEvent.click(screen.getByRole("button", { name: "Equipo" }));
    expect(screen.queryByRole("link", { name: "Otro" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Te necesitan" }));
    expect(screen.getByRole("link", { name: "Demo" })).toBeDefined();
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar proyectos" }), { target: { value: "otro" } });
    expect(screen.getByText("Ningún proyecto coincide con la búsqueda y los filtros.")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "Todos" }));
    expect(screen.getByRole("link", { name: "Otro" })).toBeDefined();
    expect(screen.getByRole("link", { name: "Ver agentes" }).getAttribute("href")).toBe("#/maquina/agentes");
  });

  it("distingue Git ausente de metadatos ilegibles al listar proyectos", async () => {
    const projects = ["missing", "unreadable"].map(status => ({
      id: status, name: status, path: `/home/${status}`, available: true, team: false, sessions: [],
      git: { status, available: false }, foundation: { status: "missing", complete: false },
    }));
    const enviar = vi.fn().mockResolvedValue(Response.json({ installedAgents: 0, projects }));
    render(<ProveedorIdioma inicial="es"><ListaProyectos enviar={enviar} /></ProveedorIdioma>);
    expect(await screen.findByText("Sin repositorio Git")).toBeDefined();
    expect(screen.getByText("No se pudieron leer los metadatos de Git")).toBeDefined();
    expect(screen.queryByText("Rama no disponible")).toBeNull();
  });
});
