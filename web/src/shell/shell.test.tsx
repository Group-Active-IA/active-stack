import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "../App";
import { DICCIONARIOS } from "../i18n/idioma";
import { RUTAS, RUTA_INICIAL } from "./rutas";
import { rutaDeHash } from "./useRutaHash";

beforeEach(() => {
  window.location.hash = "";
  // jsdom declara en-US; estas pruebas parten de un navegador en español.
  vi.spyOn(navigator, "language", "get").mockReturnValue("es-AR");
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

// Rutas del spec gui-web-shell: Proyectos (con Agregar o crear), Catálogo, Esta máquina;
// dentro de un proyecto, Resumen..Documentos; dentro de Esta máquina, Agentes..Uso.
const RUTAS_DEL_SPEC = [
  "proyectos", "proyectos/nuevo", "proyectos/intencion", "catalogo",
  "resumen", "trabajo", "sesiones", "fundacion", "arneses", "documentos",
  "maquina/agentes", "maquina/actualizaciones", "maquina/operaciones", "maquina/backups", "maquina/configuracion", "maquina/configuracion/modelos", "maquina/verificacion", "maquina/uso",
];

describe("tabla de rutas", () => {
  it("contiene exactamente las rutas del spec", () => {
    expect(RUTAS.map((r) => r.ruta).sort()).toEqual([...RUTAS_DEL_SPEC].sort());
  });

  it("rutaDeHash normaliza el hash", () => {
    expect(rutaDeHash("")).toBe(RUTA_INICIAL);
    expect(rutaDeHash("#/")).toBe(RUTA_INICIAL);
    expect(rutaDeHash("#/maquina/backups")).toBe("maquina/backups");
    expect(rutaDeHash("#maquina/backups/")).toBe("maquina/backups");
  });
});

describe("recorrido de la navegación", () => {
  for (const r of RUTAS_DEL_SPEC) {
    it(`abre ${r}: título, entrada actual y contenido`, async () => {
      window.location.hash = `#/${r}`;
      render(<App />);
      const ruta = RUTAS.find((x) => x.ruta === r)!;
      const titulo = DICCIONARIOS.es[ruta.texto];
      expect(screen.getByRole("heading", { level: 1, name: titulo })).toBeDefined();
      if (r === "maquina/configuracion") {
        expect(screen.getByRole("link", { name: "Modelos por fase" })).toBeDefined();
      } else if (r === "maquina/configuracion/modelos") {
        expect(screen.getByRole("status", { name: "Cargando modelos" })).toBeDefined();
      } else if (ruta.grupo === "proyecto") {
        expect(screen.getByRole("link", { name: "Ver proyectos" })).toBeDefined();
      } else if (r === "catalogo") {
        expect(screen.getByText(DICCIONARIOS.es["catalogo.descripcion"])).toBeDefined();
      } else if (r === "maquina/agentes" || r === "maquina/backups") {
        expect(screen.getByRole("status", { name: DICCIONARIOS.es["maquina.cargando"] })).toBeDefined();
      } else if (r === "maquina/operaciones" || r === "maquina/actualizaciones") {
        expect(screen.getByText(DICCIONARIOS.es[r === "maquina/operaciones" ? "operacion.descripcion" : "actualizacion.descripcion"])).toBeDefined();
      } else if (r === "proyectos") {
        expect(screen.getByRole("link", { name: "Agregar proyecto" })).toBeDefined();
      } else if (r === "proyectos/intencion") {
        expect(screen.getByLabelText("Describí el problema")).toBeDefined();
      } else if (r === "proyectos/nuevo") {
        expect(screen.getByRole("group", { name: "Origen del proyecto" })).toBeDefined();
      } else if (r === "maquina/uso") {
        expect(screen.getByRole("heading", {name: "Consumo por sesión"})).toBeDefined();
      } else if (r === "maquina/verificacion") {
        expect(screen.getByRole("button", { name: DICCIONARIOS.es["actualizacion.verificar"] })).toBeDefined();
      }
      const principal = within(screen.getByRole("navigation", { name: "Navegación principal" }));
      if (r.startsWith("maquina/")) {
        expect(principal.getByRole("link", { name: "Esta máquina", current: "location" })).toBeDefined();
        const maquina = within(screen.getByRole("navigation", { name: "Secciones de Esta máquina" }));
        if (r === "maquina/configuracion/modelos") {
          expect(maquina.getByRole("link", { name: "Configuración", current: "location" })).toBeDefined();
        } else {
          expect(maquina.getByRole("link", { name: titulo, current: "page" })).toBeDefined();
        }
      } else if (ruta.grupo === "interfaz") {
        expect(principal.getByRole("link", { name: titulo, current: "page" })).toBeDefined();
      } else {
        expect(principal.queryByRole("link", { current: "page" })).toBeNull();
      }
    });
  }

  it("navegar por hash cambia de pantalla sin recargar y mueve el foco al título", async () => {
    render(<App />);
    expect(screen.getByRole("heading", { level: 1, name: "Proyectos" })).toBeDefined();
    act(() => {
      window.location.hash = "#/catalogo";
    });
    await waitFor(() => expect(screen.getByRole("heading", { level: 1, name: "Catálogo" })).toBeDefined());
    expect(document.activeElement?.textContent).toBe("Catálogo");
  });

  it("al cargar la página el foco no se mueve (el primer Tab llega a la navegación)", () => {
    window.location.hash = "#/sesiones";
    render(<App />);
    expect(document.activeElement).toBe(document.body);
  });

  it("Proyectos ofrece el enlace a Agregar proyecto", () => {
    render(<App />);
    const enlace = screen.getByRole("link", { name: "Agregar proyecto" });
    expect(enlace.getAttribute("href")).toBe("#/proyectos/nuevo");
  });

  it("entra a Esta máquina y navega a sus cuatro secciones y enlaces secundarios", async () => {
    render(<App />);
    const principal = within(screen.getByRole("navigation", { name: "Navegación principal" }));
    const entrada = principal.getByRole("link", { name: "Esta máquina" });
    expect(entrada.getAttribute("href")).toBe("#/maquina/agentes");
    expect(principal.queryByRole("link", { name: "Backups" })).toBeNull();
    fireEvent.click(entrada);
    const nav = await screen.findByRole("navigation", { name: "Secciones de Esta máquina" });
    const maquina = within(nav);
    const destinos = [
      ["Agentes", "agentes"], ["Backups", "backups"], ["Configuración", "configuracion"],
      ["Verificación", "verificacion"], ["Operaciones", "operaciones"],
      ["Actualizaciones", "actualizaciones"], ["Uso", "uso"],
    ];
    for (const [nombre, slug] of destinos) {
      const enlace = maquina.getByRole("link", { name: nombre });
      expect(enlace.getAttribute("href")).toBe("#/maquina/" + slug);
      fireEvent.click(enlace);
      expect(await maquina.findByRole("link", { name: nombre, current: "page" })).toBeDefined();
    }
    act(() => history.back());
    expect(await maquina.findByRole("link", { name: "Actualizaciones", current: "page" })).toBeDefined();
  });
});

describe("ruta inexistente", () => {
  it("avisa que no se encontró y ofrece volver al inicio", () => {
    window.location.hash = "#/no-existe";
    render(<App />);
    expect(screen.getByRole("heading", { level: 1, name: "No se encontró la página" })).toBeDefined();
    expect(screen.getByRole("alert")).toBeDefined();
    expect(screen.getByRole("link", { name: "Volver al inicio" }).getAttribute("href")).toBe("#/proyectos");
  });
});

describe("recarga", () => {
  it("recargar en Esta máquina, Backups vuelve a mostrar Backups", () => {
    window.location.hash = "#/maquina/backups";
    const primera = render(<App />);
    expect(screen.getByRole("heading", { level: 1, name: "Backups" })).toBeDefined();
    primera.unmount(); // «recargar»: se destruye la aplicación y se monta de nuevo
    render(<App />);
    expect(screen.getByRole("heading", { level: 1, name: "Backups" })).toBeDefined();
    expect(window.location.hash).toBe("#/maquina/backups");
  });
});

describe("idioma en la navegación", () => {
  it("al elegir inglés cambian la navegación y la pantalla sin recargar", () => {
    window.location.hash = "#/sesiones";
    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "Preferencias" }));
    fireEvent.click(screen.getByRole("button", { name: "EN" }));
    expect(screen.getByRole("heading", { level: 1, name: "Sessions" })).toBeDefined();
    expect(screen.getByRole("navigation", { name: "Main navigation" })).toBeDefined();
    expect(screen.getByRole("link", { name: "This machine" })).toBeDefined();
  });
});
