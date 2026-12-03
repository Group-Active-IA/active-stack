import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DICCIONARIOS, esClaveTexto, idiomaInicial, ProveedorIdioma, useIdioma } from "./idioma";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function faltantes(a: Record<string, unknown>, b: Record<string, unknown>): string[] {
  return Object.keys(a).filter((k) => !Object.hasOwn(b, k));
}
function vacios(d: Record<string, unknown>): string[] {
  return Object.entries(d).filter(([, v]) => typeof v === "string" && v.trim() === "").map(([k]) => k);
}

describe("diccionarios", () => {
  it("es y en tienen exactamente las mismas claves", () => {
    expect(faltantes(DICCIONARIOS.es, DICCIONARIOS.en)).toEqual([]);
    expect(faltantes(DICCIONARIOS.en, DICCIONARIOS.es)).toEqual([]);
  });

  it("ningún valor está vacío", () => {
    expect(vacios(DICCIONARIOS.es)).toEqual([]);
    expect(vacios(DICCIONARIOS.en)).toEqual([]);
  });

  it("la comprobación detecta una clave faltante y un valor vacío", () => {
    expect(faltantes({ a: "x", b: "y" }, { a: "x" })).toEqual(["b"]);
    expect(vacios({ a: "x", b: "  " })).toEqual(["b"]);
  });

  it("solo reconoce textos estáticos propios al comprobar una clave dinámica", () => {
    expect(esClaveTexto("fundacion.phases.kb")).toBe(true);
    expect(esClaveTexto("fundacion.phases.inexistente")).toBe(false);
    expect(esClaveTexto("documentos.progress")).toBe(false);
    expect(esClaveTexto("toString")).toBe(false);
  });
});

describe("idioma inicial", () => {
  it("inglés si el navegador lo pide; español en cualquier otro caso", () => {
    expect(idiomaInicial("en-US")).toBe("en");
    expect(idiomaInicial("es-AR")).toBe("es");
    expect(idiomaInicial("fr-FR")).toBe("es");
    expect(idiomaInicial(undefined)).toBe("es");
  });
});

function Muestra() {
  const { t, cambiar, idioma } = useIdioma();
  return (
    <div>
      <p data-testid="texto">{t("ruta.sesiones")}</p>
      <p data-testid="progreso">{t("documentos.progress", 2, 3)}</p>
      <p data-testid="idioma">{idioma}</p>
      <button onClick={() => cambiar("en")}>en</button>
      <button onClick={() => cambiar("es")}>es</button>
    </div>
  );
}

describe("cambio de idioma", () => {
  it("cambia todos los textos sin recargar y actualiza lang del documento", () => {
    render(
      <ProveedorIdioma inicial="es">
        <Muestra />
      </ProveedorIdioma>,
    );
    expect(screen.getByTestId("texto").textContent).toBe("Sesiones");
    expect(screen.getByTestId("progreso").textContent).toBe("2 de 3 tareas completas");
    fireEvent.click(screen.getByRole("button", { name: "en" }));
    expect(screen.getByTestId("texto").textContent).toBe("Sessions");
    expect(screen.getByTestId("progreso").textContent).toBe("2 of 3 tasks complete");
    expect(document.documentElement.lang).toBe("en");
    fireEvent.click(screen.getByRole("button", { name: "es" }));
    expect(screen.getByTestId("texto").textContent).toBe("Sesiones");
  });

  it("funciona con el almacenamiento del navegador bloqueado y no lo toca", () => {
    const accesos = vi.fn();
    const bloqueado = () => {
      accesos();
      throw new Error("almacenamiento bloqueado");
    };
    vi.spyOn(window, "localStorage", "get").mockImplementation(bloqueado);
    vi.spyOn(window, "sessionStorage", "get").mockImplementation(bloqueado);
    render(
      <ProveedorIdioma>
        <Muestra />
      </ProveedorIdioma>,
    );
    act(() => {
      fireEvent.click(screen.getByRole("button", { name: "en" }));
    });
    expect(screen.getByTestId("idioma").textContent).toBe("en");
    expect(accesos).not.toHaveBeenCalled();
  });
});
