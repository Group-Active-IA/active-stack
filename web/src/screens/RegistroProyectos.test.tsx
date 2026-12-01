import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { proyectoActivoClave } from "./proyectosApi";
import { ListaProyectos, RegistroProyectos } from "./RegistroProyectos";

const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
const close = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "close");

beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value(this: HTMLDialogElement) { this.open = false; } },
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
      .mockResolvedValueOnce(Response.json({ git: true, openSpec: false, foundation: false }))
      .mockResolvedValueOnce(Response.json({ id: "demo-id", name: "demo", path: "/home/demo" }));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
    fireEvent.click(screen.getByRole("button", { name: "Elegir carpeta" }));
    fireEvent.click(await screen.findByRole("button", { name: "demo" }));
    await screen.findByText("/home/demo");
    fireEvent.click(screen.getByRole("button", { name: "Usar esta carpeta" }));
    expect(await screen.findByText("Detectado")).toBeDefined();
    expect(enviar).toHaveBeenCalledTimes(3);
    fireEvent.click(screen.getByRole("button", { name: "Agregar al panel" }));
    expect(enviar.mock.calls[3]?.[0]).toBe("/api/v1/projects");
    expect(JSON.parse(enviar.mock.calls[3]?.[1]?.body)).toEqual({ action: "open", path: "demo" });
    await vi.waitFor(() => expect(sessionStorage.getItem(proyectoActivoClave)).toBe("demo-id"));
  });

  it("espera la confirmación antes de crear y muestra un destino ocupado", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({ path: "", display: "/home", children: [] }))
      .mockResolvedValueOnce(Response.json({ error: "exists" }, { status: 409 }));
    render(<ProveedorIdioma inicial="es"><RegistroProyectos enviar={enviar} /></ProveedorIdioma>);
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
  });

  it("conserva solo el identificador de la selección y navega al resumen", async () => {
    const enviar = vi.fn().mockResolvedValue(Response.json([{ id: "id", name: "demo", path: "/home/demo" }]));
    render(<ProveedorIdioma inicial="en"><ListaProyectos enviar={enviar} /></ProveedorIdioma>);
    const proyecto = await screen.findByRole("link", { name: "demo" });
    expect(proyecto.getAttribute("href")).toBe("#/resumen");
    fireEvent.click(proyecto);
    expect(sessionStorage.getItem(proyectoActivoClave)).toBe("id");
  });
});
