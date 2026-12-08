import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { Seguimiento } from "./Seguimiento";

afterEach(cleanup);
const montar = (ui: React.ReactElement) => render(<ProveedorIdioma inicial="es">{ui}</ProveedorIdioma>);

it("muestra las tareas del agente con su estado y el costo como estimado", () => {
  montar(<Seguimiento agente="claude" costo={0.0421} tareas={[{text: "Leer el contrato", status: "completed"}, {text: "Redactar", status: "in_progress"}]} />);
  expect(screen.getByText("Leer el contrato")).toBeDefined();
  expect(screen.getByText("En curso")).toBeDefined();
  expect(screen.getByText(/0,04|0\.04/)).toBeDefined();
  expect(screen.getByText(/no es un cobro/)).toBeDefined();
});

it("dice por qué falta el dato en lugar de inventarlo", () => {
  montar(<Seguimiento agente="codex" />);
  expect(screen.getAllByText("Este agente no informa este dato.").length).toBe(3);
  cleanup();
  montar(<Seguimiento agente="claude" />);
  expect(screen.getByText("El agente todavía no armó una lista de tareas.")).toBeDefined();
  expect(screen.getByText("Se informa al terminar el primer turno.")).toBeDefined();
});

it("lista los trabajos en segundo plano y avisa cuando no hay ninguno", () => {
  montar(<Seguimiento agente="claude" trabajos={[{id: "a", kind: "command", description: "Corre las pruebas"}, {id: "b", kind: "agent"}]} />);
  expect(screen.getByText("Corre las pruebas")).toBeDefined();
  expect(screen.getByText("Subagente")).toBeDefined();
  expect(screen.getByText("Sin descripción")).toBeDefined();
  cleanup();
  montar(<Seguimiento agente="claude" trabajos={[]} />);
  expect(screen.getByText("No hay nada corriendo en segundo plano.")).toBeDefined();
});

it("separa subagentes de comandos en segundo plano según la pestaña", () => {
  const trabajos = [{id: "a", kind: "command" as const, description: "Corre las pruebas"}, {id: "b", kind: "agent" as const, description: "Explora el código"}];
  montar(<Seguimiento agente="claude" parte="agentes" trabajos={trabajos} />);
  expect(screen.getByText("Explora el código")).toBeDefined();
  expect(screen.queryByText("Corre las pruebas")).toBeNull();
  cleanup();
  montar(<Seguimiento agente="claude" parte="jobs" trabajos={trabajos} />);
  expect(screen.getByText("Corre las pruebas")).toBeDefined();
  expect(screen.queryByText("Explora el código")).toBeNull();
});
