import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ModelosFase } from "./ModelosFase";

const mostrar = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
const cerrar = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "close");

beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value(this: HTMLDialogElement) { this.open = false; } },
  });
});
afterEach(() => {
  cleanup();
  if (mostrar) Object.defineProperty(HTMLDialogElement.prototype, "showModal", mostrar);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  if (cerrar) Object.defineProperty(HTMLDialogElement.prototype, "close", cerrar);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
});

describe("modelos por fase", () => {
  const datos = {
    phases: [{ phase:"explore", defaultModel:"sonnet" }, { phase:"verify", defaultModel:"sonnet" }],
    aliases: ["haiku", "opus", "sonnet"],
    overrides: { explore:"haiku", verify:"opus" },
  };

  it("muestra preferencias, permite restablecer una fase y espera confirmación", async () => {
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json(datos))
      .mockResolvedValueOnce(Response.json({ changed: true, backupId: "snapshot" }));
    render(<ProveedorIdioma inicial="es"><ModelosFase enviar={enviar} /></ProveedorIdioma>);
    const explorar = await screen.findByLabelText("Explorar") as HTMLSelectElement;
    expect(explorar.value).toBe("haiku");
    fireEvent.change(explorar, { target: { value: "" } });
    fireEvent.click(screen.getByRole("button", { name: "Revisar y guardar" }));
    expect(enviar).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("dialog").textContent).toContain("Automático (sonnet)");
    fireEvent.click(screen.getByRole("button", { name: "Guardar selección" }));
    expect(await screen.findByText("Selección guardada.")).toBeDefined();
    expect(JSON.parse(enviar.mock.calls[1]?.[1]?.body)).toEqual({
      confirmed: true,
      reviewed: { explore:"haiku", verify:"opus" },
      overrides: { verify:"opus" },
    });
  });

  it("conserva el borrador si falla el guardado", async () => {
    const enviar = vi.fn().mockResolvedValueOnce(Response.json(datos))
      .mockResolvedValueOnce(Response.json({ error: "unavailable" }, { status: 500 }));
    render(<ProveedorIdioma inicial="en"><ModelosFase enviar={enviar} /></ProveedorIdioma>);
    const verificar = await screen.findByLabelText("Verify") as HTMLSelectElement;
    fireEvent.change(verificar, { target: { value: "haiku" } });
    fireEvent.click(screen.getByRole("button", { name:"Review and save" }));
    fireEvent.click(screen.getByRole("button", { name:"Save selection" }));
    expect(await screen.findByRole("alert")).toBeDefined();
    expect(verificar.value).toBe("haiku");
  });
});
