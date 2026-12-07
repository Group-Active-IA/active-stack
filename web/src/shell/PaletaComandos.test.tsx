import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { PaletaComandos } from "./PaletaComandos";

describe("PaletaComandos", () => {
  it("filtra y navega con el teclado", () => {
    HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) { this.setAttribute("open", ""); };
    HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) { this.removeAttribute("open"); };
    render(<ProveedorIdioma inicial="es"><PaletaComandos proyecto={null} /></ProveedorIdioma>);
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const campo = screen.getByRole("combobox", { hidden: true });
    fireEvent.change(campo, { target: { value: "catál" } });
    expect(screen.getAllByRole("option", { hidden: true }).length).toBe(1);
    fireEvent.keyDown(campo, { key: "Enter" });
    expect(window.location.hash).toBe("#/catalogo");
  });
});
