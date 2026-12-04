import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { GrillaBloques, type Bloque } from "./GrillaBloques";

beforeEach(() => localStorage.clear());
afterEach(cleanup);

const bloques: Bloque[] = [
  { id: "conv", titulo: "Conversación", contenido: <p>mensajes</p>, ancho: 8 },
  { id: "det", titulo: "Detalles", contenido: <p>datos</p>, ancho: 4, ocultable: true },
];

function pintar(lista = bloques) {
  return render(<ProveedorIdioma inicial="es"><GrillaBloques clave="prueba" bloques={lista} /></ProveedorIdioma>);
}

it("muestra cada bloque con su título y el contenido que le corresponde", async () => {
  pintar();
  expect(await screen.findByText("mensajes")).toBeDefined();
  expect(screen.getByText("datos")).toBeDefined();
  expect(screen.getByText("Conversación")).toBeDefined();
});

it("solo los bloques ocultables tienen botón para ocultar", async () => {
  pintar();
  await screen.findByText("mensajes");
  expect(screen.getByRole("button", { name: "Ocultar Detalles" })).toBeDefined();
  expect(screen.queryByRole("button", { name: "Ocultar Conversación" })).toBeNull();
});

it("oculta un bloque, lo vuelve a mostrar desde el menú y restablece", async () => {
  pintar();
  await screen.findByText("datos");
  fireEvent.click(screen.getByRole("button", { name: "Ocultar Detalles" }));
  expect(screen.queryByText("datos")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Acciones del espacio de trabajo" }));
  fireEvent.click(screen.getByRole("menuitem", { name: "Mostrar Detalles" }));
  expect(await screen.findByText("datos")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Acciones del espacio de trabajo" }));
  fireEvent.click(screen.getByRole("menuitem", { name: "Restablecer disposición" }));
  expect(await screen.findByText("datos")).toBeDefined();
});

it("un bloque forzado a la vista no se puede ocultar", async () => {
  pintar([bloques[0], { ...bloques[1], siempreVisible: true }]);
  await screen.findByText("datos");
  expect(screen.queryByRole("button", { name: "Ocultar Detalles" })).toBeNull();
});
