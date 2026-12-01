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
  expect(screen.getByText("README.md")).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name: "Rechazar"}));
  fireEvent.click(screen.getByRole("button", {name: "Aprobar"}));
  expect(decidir).toHaveBeenCalledExactlyOnceWith("req1", "deny");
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
