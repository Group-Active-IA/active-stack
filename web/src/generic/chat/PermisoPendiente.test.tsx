import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../../i18n/idioma";
import { EstadoDecision, PermisoPendiente, PermisosAmplios } from "./PermisoPendiente";

afterEach(cleanup);

const solicitud = {
  id: "req1", operation: "edit" as const, tool: "fixture", path: "README.md",
  before: "Texto anterior", after: "Texto propuesto",
};

it("muestra el cambio real y consume el clic antes de enviar la decisión", () => {
  const decidir = vi.fn(() => new Promise<void>(() => {}));
  render(<ProveedorIdioma inicial="es">
    <PermisoPendiente solicitud={{...solicitud, expiresAt: new Date(Date.now() + 45_000).toISOString()}} decidir={decidir} />
  </ProveedorIdioma>);
  expect(screen.getByLabelText("Cambios solicitados").textContent).toContain("- Texto anterior\n+ Texto propuesto");
  expect(screen.getByRole("region", {name: "Cambios solicitados"}).tabIndex).toBe(0);
  expect(screen.getByText("Texto retirado")).toBeDefined();
  expect(screen.getByText("Texto agregado")).toBeDefined();
  expect(screen.getByText("README.md")).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name: "Rechazar"}));
  fireEvent.click(screen.getByRole("button", {name: "Aprobar"}));
  expect(decidir).toHaveBeenCalledExactlyOnceWith("req1", "deny");
});

it("distingue una eliminación de texto de la creación de un archivo vacío", () => {
  const expiresAt = new Date(Date.now() + 45_000).toISOString();
  const decidir = vi.fn();
  const { rerender } = render(<ProveedorIdioma inicial="es">
    <PermisoPendiente solicitud={{...solicitud, expiresAt, after: undefined}} decidir={decidir} />
  </ProveedorIdioma>);
  expect(screen.getByLabelText("Cambios solicitados").textContent).toContain("- Texto anterior");
  expect(screen.queryByText("Texto agregado")).toBeNull();
  expect(screen.queryByText("Archivo vacío")).toBeNull();
  rerender(<ProveedorIdioma inicial="es">
    <PermisoPendiente solicitud={{...solicitud, id: "req2", operation: "create", expiresAt, before: undefined, after: undefined}} decidir={decidir} />
  </ProveedorIdioma>);
  expect(screen.getByLabelText("Cambios solicitados").textContent).toContain("Archivo vacío");
  expect(screen.queryByText("Texto retirado")).toBeNull();
});

it("distingue una petición vencida, sesión terminada y permisos amplios", () => {
  const decidir = vi.fn();
  render(<ProveedorIdioma inicial="es">
    <PermisoPendiente solicitud={{...solicitud, expiresAt: new Date(Date.now() - 5_000).toISOString()}} decidir={decidir} />
    <EstadoDecision resultado={{reason: "closed"}} />
    <PermisosAmplios />
  </ProveedorIdioma>);
  fireEvent.click(screen.getByRole("button", {name: "Aprobar"}));
  expect(decidir).not.toHaveBeenCalled();
  expect(screen.getByText("La autorización venció.")).toBeDefined();
  expect(screen.getByText(/La sesión terminó/)).toBeDefined();
  expect(screen.getByText(/Con permisos amplios el agente puede escribir/)).toBeDefined();
});

it("avisa cuando el cambio mezcla los finales de línea y no muestra el retorno de carro", () => {
  const expiresAt = new Date(Date.now() + 45_000).toISOString();
  const windows = {...solicitud, expiresAt, before: "a\r\nb\r\n", after: "a\r\nX\r\n"};
  const { rerender } = render(<ProveedorIdioma inicial="es"><PermisoPendiente solicitud={windows} decidir={vi.fn()} /></ProveedorIdioma>);
  const vista = screen.getByLabelText("Cambios solicitados").textContent;
  expect(vista).toContain("- a\n- b");
  expect(vista).not.toContain("\r");
  expect(screen.queryByText(/finales de línea/)).toBeNull();
  rerender(<ProveedorIdioma inicial="es"><PermisoPendiente solicitud={{...windows, lineEndings: true}} decidir={vi.fn()} /></ProveedorIdioma>);
  expect(screen.getByText(/mezcla finales de línea/)).toBeDefined();
});
