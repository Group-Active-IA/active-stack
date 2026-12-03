import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "../App";
import { RUTAS } from "./rutas";
import { violaciones } from "../ui/pruebas/axe";

beforeEach(() => {
  window.location.hash = "#/sesiones";
  vi.spyOn(navigator, "language", "get").mockReturnValue("es-AR");
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("distribución", () => {
  it("tiene un solo main, una navegación con nombre y el selector de idioma", () => {
    render(<App />);
    expect(screen.getAllByRole("main")).toHaveLength(1);
    expect(screen.getByRole("navigation", { name: "Navegación principal" })).toBeDefined();
    expect(screen.getByRole("group", { name: "Idioma" })).toBeDefined();
    expect(screen.getByText("Solo en esta máquina")).toBeDefined();
    expect(screen.getByText("Active Stack")).toBeDefined();
    expect(screen.getByText("Panel local")).toBeDefined();
    expect(screen.getByText(window.location.host)).toBeDefined();
  });

  it("las entradas globales siguen en el DOM cuando se pliega el menú", () => {
    render(<App />);
    const enNav = screen.getByRole("navigation").querySelectorAll("a");
    expect(enNav.length).toBe(RUTAS.filter((r) => r.grupo !== null && r.grupo !== "proyecto").length);
  });

  it("el botón de menú abre y cierra la navegación y expone aria-expanded", () => {
    render(<App />);
    const menu = screen.getByRole("button", { name: "Menú" });
    const nav = screen.getByRole("navigation");
    expect(menu.getAttribute("aria-expanded")).toBe("false");
    expect(menu.getAttribute("aria-controls")).toBe(nav.id);
    fireEvent.click(menu);
    expect(menu.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(menu);
    expect(menu.getAttribute("aria-expanded")).toBe("false");
  });

  it("cada enlace conserva su nombre accesible aunque el texto se oculte visualmente", () => {
    render(<App />);
    for (const r of RUTAS.filter((x) => x.grupo !== null && x.grupo !== "proyecto")) {
      const enlace = document.querySelector(`nav a[href="#/${r.ruta}"]`)!;
      expect(enlace.textContent?.trim()).not.toBe("");
      expect(enlace.getAttribute("title")).toBe(enlace.textContent);
    }
  });

  it("elegir la pantalla actual cierra el menú y le devuelve el foco", () => {
    window.location.hash = "#/proyectos";
    render(<App />);
    const menu = screen.getByRole("button", { name: "Menú" });
    fireEvent.click(menu);
    const enlace = screen.getByRole("link", { name: "Proyectos", current: "page" });
    enlace.focus();
    fireEvent.click(enlace);
    expect(menu.getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement).toBe(menu);
    expect(window.location.hash).toBe("#/proyectos");
  });

  it("sin violaciones de accesibilidad en la pantalla y en el 404", async () => {
    const { container, unmount } = render(<App />);
    expect(await violaciones(container)).toEqual([]);
    unmount();
    window.location.hash = "#/no-existe";
    const otra = render(<App />);
    expect(await violaciones(otra.container)).toEqual([]);
  });
});
