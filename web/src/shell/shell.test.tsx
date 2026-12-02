import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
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
  "maquina/agentes", "maquina/actualizaciones", "maquina/operaciones", "maquina/backups", "maquina/configuracion", "maquina/configuracion/modelos", "maquina/uso",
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
      const fichaMaquina = r === "maquina/agentes" || r === "maquina/backups" || r === "maquina/operaciones" || r === "maquina/actualizaciones";
      expect(screen.getByRole("heading", { level: 1, name: fichaMaquina ? DICCIONARIOS.es["nav.grupo.maquina"] : titulo })).toBeDefined();
      if (r === "maquina/configuracion") {
        expect(screen.getByRole("link", { name: "Modelos por fase" })).toBeDefined();
      } else if (r === "maquina/configuracion/modelos") {
        expect(screen.getByRole("status", { name: "Cargando modelos" })).toBeDefined();
      } else if (r === "documentos" || r === "fundacion") {
        expect(screen.getByRole("link", { name: "Ir a Proyectos" })).toBeDefined();
      } else if (r === "catalogo") {
        expect(screen.getByText(DICCIONARIOS.es["catalogo.descripcion"])).toBeDefined();
      } else if (fichaMaquina) {
        expect(screen.getByText(DICCIONARIOS.es[r === "maquina/operaciones" ? "operacion.descripcion" : r === "maquina/actualizaciones" ? "actualizacion.descripcion" : "maquina.descripcion"])).toBeDefined();
      } else if (r === "proyectos") {
        expect(screen.getByRole("link", { name: "Agregar proyecto" })).toBeDefined();
      } else if (r === "proyectos/intencion") {
        expect(screen.getByLabelText("Describí el problema")).toBeDefined();
      } else if (r === "proyectos/nuevo") {
        expect(screen.getByRole("group", { name: "Origen del proyecto" })).toBeDefined();
      } else if (r === "resumen" || r === "arneses" || r === "sesiones" || r === "trabajo") {
        expect(screen.getByRole("link", {name: "Ver proyectos"})).toBeDefined();
      } else if (r === "maquina/uso") {
        expect(screen.getByRole("heading", {name: "Consumo por sesión"})).toBeDefined();
      } else {
        expect(screen.getByRole("status").textContent).toContain(DICCIONARIOS.es["pantalla.pendiente.titulo"]);
      }
      const actual = document.querySelector('nav [aria-current="page"]');
      if (ruta.grupo) expect(actual?.textContent).toBe(titulo);
      else expect(actual).toBeNull();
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
    expect(screen.getByRole("heading", { level: 1, name: "Esta máquina" })).toBeDefined();
    primera.unmount(); // «recargar»: se destruye la aplicación y se monta de nuevo
    render(<App />);
    expect(screen.getByRole("heading", { level: 1, name: "Esta máquina" })).toBeDefined();
    expect(window.location.hash).toBe("#/maquina/backups");
  });
});

describe("idioma en la navegación", () => {
  it("al elegir inglés cambian la navegación y la pantalla sin recargar", () => {
    window.location.hash = "#/sesiones";
    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "EN" }));
    expect(screen.getByRole("heading", { level: 1, name: "Sessions" })).toBeDefined();
    expect(screen.getByRole("navigation", { name: "Main navigation" })).toBeDefined();
    expect(screen.getByRole("link", { name: "Backups" })).toBeDefined();
  });
});
