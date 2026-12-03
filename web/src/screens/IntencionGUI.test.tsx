import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ConfiguracionGUI } from "./ConfiguracionGUI";
import { IntencionGUI } from "./IntencionGUI";
import { leerObjetivo } from "./preferenciasGUI";

const agents = [
  { id:"claude", name:"Claude Code", available:true, models:["haiku", "sonnet", "opus"] },
  { id:"codex", name:"Codex", available:true, models:[] },
];

const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
const close = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "close");

beforeEach(() => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({ values:{agent:"claude", model:""}, agents })));
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable:true, value(this:HTMLDialogElement) { this.open = true; } },
    close: { configurable:true, value(this:HTMLDialogElement) { this.open = false; } },
  });
});
afterEach(() => {
  cleanup();
  if (showModal) Object.defineProperty(HTMLDialogElement.prototype,"showModal",showModal);
  else Reflect.deleteProperty(HTMLDialogElement.prototype,"showModal");
  if (close) Object.defineProperty(HTMLDialogElement.prototype,"close",close);
  else Reflect.deleteProperty(HTMLDialogElement.prototype,"close");
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  sessionStorage.clear();
  location.hash = "";
});

it("informa de ajustes no soportados y conserva el enlace a modelos por fase", async () => {
  render(<ProveedorIdioma inicial="es"><ConfiguracionGUI /></ProveedorIdioma>);
  const agent = await screen.findByLabelText("Agente predeterminado");
  fireEvent.change(agent, {target:{value:"codex"}});
  expect(screen.getByText(/Elegí modelo y esfuerzo cuando abras un chat de Codex/)).toBeDefined();
  expect((screen.getByLabelText("Modelo inicial") as HTMLSelectElement).disabled).toBe(true);
  expect(screen.getByRole("link", {name:"Modelos por fase"}).getAttribute("href")).toBe("#/maquina/configuracion/modelos");
  fireEvent.click(screen.getByRole("button", {name:"Guardar preferencias"}));
  await waitFor(() => expect(vi.mocked(fetch)).toHaveBeenLastCalledWith("/api/v1/machine/gui-preferences",
    expect.objectContaining({body:JSON.stringify({agent:"codex",model:"",confirmed:true})})));
});

it("guarda el objetivo sólo al confirmar una creación cuyo proyecto existe", async () => {
  const request = vi.fn(async (url: string, init?: RequestInit) => {
    if (url.includes("gui-preferences")) return Response.json({values:{agent:"claude",model:""},agents});
    if (url.includes("/directories")) return Response.json({path:".",display:"/home",children:[]});
    expect(JSON.parse(String(init?.body))).toEqual({action:"create", path:".", name:"demo", confirmed:true});
    return Response.json({id:"demo-id",name:"demo",path:"/home/demo"});
  });
  vi.stubGlobal("fetch", request);
  render(<ProveedorIdioma inicial="es"><IntencionGUI /></ProveedorIdioma>);
  expect(screen.queryByLabelText("Nombre del proyecto")).toBeNull();
  expect(screen.getByRole("link", {name:"Abrir una carpeta o clonar un repositorio"})).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Revisar copias de seguridad"}));
  fireEvent.click(screen.getByRole("button", {name:"Empezar"}));
  expect(document.activeElement).toBe(screen.getByRole("heading", {name:"Agregar proyecto"}));
  await screen.findByRole("option", {name:"Claude Code"});
  fireEvent.change(screen.getByLabelText("Nombre del proyecto"), {target:{value:"demo"}});
  fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta"}));
  await screen.findByText("/home");
  fireEvent.click(screen.getByRole("button", {name:"Usar esta carpeta"}));
  fireEvent.click(screen.getByRole("button", {name:"Continuar"}));
  expect(request).toHaveBeenCalledTimes(2);
  expect(leerObjetivo("demo-id")).toBeNull();
  fireEvent.click(screen.getByRole("button", {name:"Confirmar"}));
  await waitFor(() => expect(leerObjetivo("demo-id")?.agente).toBe("claude"));
  expect(leerObjetivo("demo-id")?.problema).toContain("copias de seguridad");
  expect(location.hash).toBe("#/proyectos/demo-id/sesiones");
});

it("recupera la consigna propia al salir de un ejemplo y conserva las ediciones al alternar", () => {
  render(<ProveedorIdioma inicial="es"><IntencionGUI /></ProveedorIdioma>);
  const consigna = screen.getByLabelText("Describí el problema") as HTMLTextAreaElement;
  const tarjetas = screen.getByRole("group", {name:"Elegir un ejemplo"});
  const backups = screen.getByRole("button", {name:"Revisar copias de seguridad"});
  const primeraVersion = screen.getByRole("button", {name:"Preparar una primera versión"});
  const documentos = screen.getByRole("button", {name:"Ordenar la documentación"});
  expect(tarjetas.contains(backups) && tarjetas.contains(primeraVersion) && tarjetas.contains(documentos)).toBe(true);
  fireEvent.change(consigna, {target:{value:"Mi borrador"}});
  fireEvent.click(backups);
  expect(backups.getAttribute("aria-pressed")).toBe("true");
  expect(consigna.value).toContain("copias de seguridad");
  fireEvent.change(consigna, {target:{value:"Ejemplo editado"}});
  fireEvent.click(primeraVersion);
  expect(backups.getAttribute("aria-pressed")).toBe("false");
  fireEvent.click(screen.getByRole("button", {name:"Volver a mi consigna"}));
  expect(consigna.value).toBe("Mi borrador");
  expect(document.activeElement).toBe(consigna);
  fireEvent.click(backups);
  expect(consigna.value).toBe("Ejemplo editado");
});

it("conserva el objetivo y confirma que el proyecto existe si el navegador rechaza el borrador", async () => {
  const setItem = Storage.prototype.setItem;
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(function (this: Storage, key, value) {
    if (key.startsWith("active-stack.gui.intent.")) throw new DOMException("Storage unavailable", "QuotaExceededError");
    setItem.call(this, key, value);
  });
  const request = vi.fn(async (url: string) => {
    if (url.includes("gui-preferences")) return Response.json({values:{agent:"claude",model:""},agents});
    if (url.includes("/directories")) return Response.json({path:".",display:"/home",children:[]});
    return Response.json({id:"demo-id",name:"demo",path:"/home/demo"});
  });
  vi.stubGlobal("fetch", request);
  render(<ProveedorIdioma inicial="es"><IntencionGUI /></ProveedorIdioma>);
  fireEvent.change(screen.getByLabelText("Describí el problema"), {target:{value:"Conservar objetivo"}});
  fireEvent.click(screen.getByRole("button", {name:"Empezar"}));
  await screen.findByRole("option", {name:"Claude Code"});
  fireEvent.change(screen.getByLabelText("Nombre del proyecto"), {target:{value:"demo"}});
  fireEvent.click(screen.getByRole("button", {name:"Elegir carpeta"}));
  await screen.findByText("/home");
  fireEvent.click(screen.getByRole("button", {name:"Usar esta carpeta"}));
  fireEvent.click(screen.getByRole("button", {name:"Continuar"}));
  fireEvent.click(screen.getByRole("button", {name:"Confirmar"}));
  await screen.findByText(/El proyecto se creó/);
  expect((screen.getByLabelText("Describí el problema") as HTMLTextAreaElement).value).toBe("Conservar objetivo");
  expect(screen.getByRole("link", {name:"Abrir Sesiones"}).getAttribute("href")).toBe("#/proyectos/demo-id/sesiones");
  expect(location.hash).toBe("");
  expect(request).toHaveBeenCalledTimes(3);
});
