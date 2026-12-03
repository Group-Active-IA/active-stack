import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Insignia, Pestanas } from ".";
import { violaciones } from "./pruebas/axe";

afterEach(cleanup);

describe("Boton", () => {
  it("normal: activa con clic", () => {
    const alClic = vi.fn();
    render(<Boton onClick={alClic}>Guardar</Boton>);
    fireEvent.click(screen.getByRole("button", { name: "Guardar" }));
    expect(alClic).toHaveBeenCalledTimes(1);
  });

  it("deshabilitado: no se activa y el navegador lo omite del foco", () => {
    const alClic = vi.fn();
    render(
      <Boton disabled onClick={alClic}>
        Guardar
      </Boton>,
    );
    const b = screen.getByRole("button", { name: "Guardar" }) as HTMLButtonElement;
    expect(b.disabled).toBe(true);
    fireEvent.click(b);
    expect(alClic).not.toHaveBeenCalled();
  });

  it("en curso: no acepta otra activación y lo comunica a los lectores de pantalla", () => {
    const alClic = vi.fn();
    render(
      <Boton enCurso onClick={alClic}>
        Guardando
      </Boton>,
    );
    const b = screen.getByRole("button", { name: "Guardando" });
    expect(b.getAttribute("aria-busy")).toBe("true");
    expect(b.getAttribute("aria-disabled")).toBe("true");
    fireEvent.click(b);
    fireEvent.click(b);
    expect(alClic).not.toHaveBeenCalled();
  });

  it("en curso sigue pudiendo recibir el foco (no usa disabled)", () => {
    render(<Boton enCurso>Guardando</Boton>);
    const b = screen.getByRole("button", { name: "Guardando" }) as HTMLButtonElement;
    b.focus();
    expect(document.activeElement).toBe(b);
  });

  it("sin violaciones de accesibilidad en ningún estado", async () => {
    const { container } = render(
      <div>
        <Boton variante="primario">Normal</Boton>
        <Boton disabled>Deshabilitado</Boton>
        <Boton enCurso>En curso</Boton>
      </div>,
    );
    expect(await violaciones(container)).toEqual([]);
  });
});

describe("Insignia", () => {
  it("siempre lleva texto, además del color", async () => {
    const { container } = render(
      <div>
        <Insignia tono="ok">Listo</Insignia>
        <Insignia tono="atencion">Atención</Insignia>
        <Insignia tono="error">Error</Insignia>
        <Insignia tono="info">SDD</Insignia>
        <Insignia tono="info">ODD</Insignia>
        <Insignia tono="neutro">No disponible</Insignia>
      </div>,
    );
    for (const texto of ["Listo", "Atención", "Error", "SDD", "ODD", "No disponible"]) expect(screen.getByText(texto)).toBeDefined();
    expect(await violaciones(container)).toEqual([]);
  });
});

describe("Aviso", () => {
  it("el error se anuncia como alerta; los demás como estado", async () => {
    const { container } = render(
      <div>
        <Aviso tono="info" titulo="Información">
          Datos de ejemplo.
        </Aviso>
        <Aviso tono="atencion" titulo="Atención">
          El cupo está por agotarse.
        </Aviso>
        <Aviso tono="error" titulo="Error">
          No se pudo leer.
        </Aviso>
        <Aviso tono="neutro">Sin sesiones.</Aviso>
      </div>,
    );
    expect(screen.getAllByRole("status")).toHaveLength(3);
    expect(screen.getByRole("alert").querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
    expect(await violaciones(container)).toEqual([]);
  });
});

describe("EstadoVacio y EstadoCarga", () => {
  it("el vacío dice qué falta y la carga tiene nombre accesible", async () => {
    const { container } = render(
      <div>
        <EstadoVacio titulo="Todavía no hay sesiones" descripcion="Cuando inicies una, aparece acá." />
        <EstadoCarga etiqueta="Cargando" />
      </div>,
    );
    expect(screen.getByText("Todavía no hay sesiones")).toBeDefined();
    expect(screen.getByRole("status", { name: "Cargando" })).toBeDefined();
    expect(await violaciones(container)).toEqual([]);
  });
});

describe("Pestanas", () => {
  const pestanas = [
    { id: "accion", etiqueta: "Acción", contenido: <p>Panel acción</p> },
    { id: "detalles", etiqueta: "Detalles", contenido: <p>Panel detalles</p> },
    { id: "otro", etiqueta: "Otro", contenido: <p>Panel otro</p> },
  ];

  it("muestra solo el panel activo y enlaza pestaña y panel", async () => {
    const { container } = render(<Pestanas etiqueta="Ejemplo" pestanas={pestanas} />);
    const tab = screen.getByRole("tab", { name: "Acción" });
    expect(tab.getAttribute("aria-selected")).toBe("true");
    expect(screen.getByRole("tabpanel").textContent).toBe("Panel acción");
    expect(screen.getByRole("tabpanel").getAttribute("aria-labelledby")).toBe(tab.id);
    expect(await violaciones(container)).toEqual([]);
  });

  it("una sola parada de Tab: solo la pestaña activa es alcanzable", () => {
    render(<Pestanas etiqueta="Ejemplo" pestanas={pestanas} />);
    expect(screen.getByRole("tab", { name: "Acción" }).getAttribute("tabindex")).toBe("0");
    expect(screen.getByRole("tab", { name: "Detalles" }).getAttribute("tabindex")).toBe("-1");
  });

  it("flechas, Inicio y Fin mueven la selección y el foco", () => {
    render(<Pestanas etiqueta="Ejemplo" pestanas={pestanas} />);
    const primera = screen.getByRole("tab", { name: "Acción" });
    primera.focus();
    fireEvent.keyDown(primera, { key: "ArrowRight" });
    expect(screen.getByRole("tab", { name: "Detalles" }).getAttribute("aria-selected")).toBe("true");
    expect(document.activeElement).toBe(screen.getByRole("tab", { name: "Detalles" }));
    fireEvent.keyDown(document.activeElement!, { key: "End" });
    expect(screen.getByRole("tab", { name: "Otro" }).getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(document.activeElement!, { key: "ArrowRight" });
    expect(screen.getByRole("tab", { name: "Acción" }).getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(document.activeElement!, { key: "ArrowLeft" });
    expect(screen.getByRole("tab", { name: "Otro" }).getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(document.activeElement!, { key: "Home" });
    expect(screen.getByRole("tab", { name: "Acción" }).getAttribute("aria-selected")).toBe("true");
  });

  describe("foco del panel", () => {
    const SELECTOR_TAB =
      'a[href], button:not([disabled]):not([tabindex="-1"]), input:not([disabled]), [tabindex]:not([tabindex="-1"])';

    // Elementos a los que llega Tab, en el orden del documento. Los paneles ocultos no cuentan.
    function paradasDeTab(contenedor: HTMLElement): HTMLElement[] {
      return [...contenedor.querySelectorAll<HTMLElement>(SELECTOR_TAB)].filter((e) => !e.closest("[hidden]"));
    }

    it("un panel con solo texto es una parada de Tab, justo después de la pestaña activa", () => {
      const { container } = render(<Pestanas etiqueta="Ejemplo" pestanas={pestanas} />);
      const paradas = paradasDeTab(container);
      const tab = screen.getByRole("tab", { name: "Acción" });
      const panel = screen.getByRole("tabpanel");
      expect(panel.getAttribute("tabindex")).toBe("0");
      expect(paradas).toEqual([tab, panel]);
    });

    it("el panel puede recibir el foco", () => {
      render(<Pestanas etiqueta="Ejemplo" pestanas={pestanas} />);
      const panel = screen.getByRole("tabpanel");
      panel.focus();
      expect(document.activeElement).toBe(panel);
    });

    it("un panel que ya tiene un control enfocable no suma otra parada", () => {
      const conControl = [
        { id: "a", etiqueta: "Uno", contenido: <button type="button">Hacer algo</button> },
        { id: "b", etiqueta: "Dos", contenido: <p>Solo texto</p> },
      ];
      const { container } = render(<Pestanas etiqueta="Ejemplo" pestanas={conControl} />);
      const panel = screen.getByRole("tabpanel");
      expect(panel.getAttribute("tabindex")).toBeNull();
      expect(paradasDeTab(container)).toEqual([screen.getByRole("tab", { name: "Uno" }), screen.getByRole("button", { name: "Hacer algo" })]);
    });

    it("al cambiar a un panel de solo texto, ese panel pasa a ser la parada de Tab", () => {
      const mixto = [
        { id: "a", etiqueta: "Uno", contenido: <button type="button">Hacer algo</button> },
        { id: "b", etiqueta: "Dos", contenido: <p>Solo texto</p> },
      ];
      const { container } = render(<Pestanas etiqueta="Ejemplo" pestanas={mixto} />);
      fireEvent.click(screen.getByRole("tab", { name: "Dos" }));
      const panel = screen.getByRole("tabpanel");
      expect(panel.textContent).toBe("Solo texto");
      expect(panel.getAttribute("tabindex")).toBe("0");
      expect(paradasDeTab(container)).toEqual([screen.getByRole("tab", { name: "Dos" }), panel]);
    });

    it.each([
      ["un botón con tabIndex negativo", <button tabIndex={-1}>Acción</button>],
      ["un botón dentro de contenido oculto", <div hidden><button>Acción</button></div>],
    ])("el panel es una parada de Tab si solo contiene %s", (_, control) => {
      render(<Pestanas etiqueta="Ejemplo" pestanas={[{ id: "a", etiqueta: "Uno", contenido: control }]} />);
      const panel = screen.getByRole("tabpanel");
      expect(panel.tabIndex).toBe(0);
    });

    it("sigue sin violaciones de accesibilidad", async () => {
      const { container } = render(<Pestanas etiqueta="Ejemplo" pestanas={pestanas} />);
      expect(await violaciones(container)).toEqual([]);
    });
  });
});
