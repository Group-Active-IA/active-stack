import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "../App";
import { violaciones } from "../ui/pruebas/axe";

beforeEach(() => {
  localStorage.clear();
  window.location.hash = "#/sesiones";
  vi.spyOn(navigator, "language", "get").mockReturnValue("es-AR");
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("distribución", () => {
  it("tiene un solo main, una navegación con nombre y las preferencias en un solo botón", () => {
    render(<App />);
    expect(screen.getAllByRole("main")).toHaveLength(1);
    expect(screen.getByRole("navigation", { name: "Navegación principal" })).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "Preferencias" }));
    const preferencias = within(screen.getByRole("dialog", { name: "Preferencias" }));
    expect(preferencias.getByRole("group", { name: "Idioma" })).toBeDefined();
    expect(preferencias.getByRole("group", { name: "Tema" })).toBeDefined();
    expect(preferencias.getByRole("group", { name: "Nivel de detalle" })).toBeDefined();
    fireEvent.keyDown(preferencias.getByRole("group", { name: "Idioma" }), { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: "Preferencias" })).toBeNull();
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "Preferencias" }));
    expect(screen.getByText("Solo en esta máquina")).toBeDefined();
    expect(screen.getByText("Active Stack")).toBeDefined();
    expect(screen.getByText("Panel local")).toBeDefined();
    expect(screen.getByText(window.location.host)).toBeDefined();
  });

  it("las entradas globales siguen en el DOM cuando se pliega el menú", () => {
    render(<App />);
    const nav = within(screen.getByRole("navigation", { name: "Navegación principal" }));
    expect(nav.getAllByRole("link").map(enlace => enlace.textContent)).toEqual([
      "Proyectos", "Catálogo", "Esta máquina",
    ]);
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

  it("Escape cierra el menú móvil y devuelve el foco desde un enlace", () => {
    render(<App />);
    const menu = screen.getByRole("button", { name: "Menú" });
    fireEvent.click(menu);
    const enlace = screen.getByRole("link", { name: "Proyectos" });
    enlace.focus();
    fireEvent.keyDown(enlace, { key: "Escape" });
    expect(menu.getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement).toBe(menu);
  });

  it.each(["nuevo", "intencion"])("marca Proyectos al abrir /proyectos/%s", subruta => {
    window.location.hash = "#/proyectos/" + subruta;
    render(<App />);
    expect(screen.getByRole("link", { name: "Proyectos", current: "location" })).toBeDefined();
  });

  it("cada enlace conserva su nombre accesible aunque el texto se oculte visualmente", () => {
    render(<App />);
    const nav = within(screen.getByRole("navigation", { name: "Navegación principal" }));
    for (const nombre of ["Proyectos", "Catálogo", "Esta máquina"]) {
      // Plegada, el nombre sale como globo al pasar el mouse o enfocar; no hace falta un title que lo duplique.
      const enlace = nav.getByRole("link", { name: nombre });
      expect(enlace.textContent).toBe(nombre);
      expect(enlace.getAttribute("title")).toBeNull();
    }
  });

  it("arranca plegada, se expande sin perder foco ni la ubicación de máquina y recuerda la elección", () => {
    window.location.hash = "#/maquina/backups";
    render(<App />);
    const navegacion = screen.getByRole("navigation", { name: "Navegación principal" });
    const control = screen.getByRole("button", { name: "Expandir barra lateral" });
    const maquina = within(navegacion).getByRole("link", { name: "Esta máquina", current: "location" });
    expect(control.getAttribute("aria-controls")).toBe(navegacion.id);
    expect(control.getAttribute("aria-expanded")).toBe("false");
    control.focus();
    fireEvent.click(control);
    expect(screen.getByRole("button", { name: "Contraer barra lateral" })).toBe(control);
    expect(control.getAttribute("aria-expanded")).toBe("true");
    expect(document.activeElement).toBe(control);
    expect(localStorage.getItem("active-stack.barra")).toBe("abierta");
    expect(within(navegacion).getByRole("link", { name: "Esta máquina", current: "location" })).toBe(maquina);
    cleanup();
    render(<App />);
    expect(screen.getByRole("button", { name: "Contraer barra lateral" }).getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Contraer barra lateral" }));
    expect(localStorage.getItem("active-stack.barra")).toBe("plegada");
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
