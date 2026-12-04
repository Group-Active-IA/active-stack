import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { GrillaBloques, type Bloque } from "./GrillaBloques";

class ObservadorFalso { observe() {} unobserve() {} disconnect() {} }

beforeEach(() => {
  localStorage.clear();
  vi.stubGlobal("ResizeObserver", ObservadorFalso);
  Object.defineProperty(HTMLElement.prototype, "offsetWidth", { configurable: true, value: 1200 });
});
afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

const bloques: Bloque[] = [
  { id: "conv", titulo: "Conversación", contenido: <p>mensajes</p>, celda: { x: 0, y: 0, w: 8, h: 10 } },
  { id: "det", titulo: "Detalles", contenido: <p>datos</p>, celda: { x: 8, y: 0, w: 4, h: 10 }, ocultable: true },
];

function pintar() {
  return render(<ProveedorIdioma inicial="es"><GrillaBloques clave="prueba" bloques={bloques} /></ProveedorIdioma>);
}

it("muestra los bloques con su barra de título y solo oculta los ocultables", async () => {
  pintar();
  expect(await screen.findByRole("region", { name: "Conversación" })).toBeDefined();
  expect(screen.getByRole("region", { name: "Detalles" })).toBeDefined();
  expect(screen.queryByRole("button", { name: "Ocultar Conversación" })).toBeNull();
  expect(screen.getByRole("button", { name: "Ocultar Detalles" })).toBeDefined();
});

it("oculta un bloque, lo muestra de nuevo y recuerda la disposición", async () => {
  const vista = pintar();
  fireEvent.click(await screen.findByRole("button", { name: "Ocultar Detalles" }));
  expect(screen.queryByRole("region", { name: "Detalles" })).toBeNull();
  expect(JSON.parse(localStorage.getItem("prueba")!).ocultos).toEqual(["det"]);
  vista.unmount();
  pintar();
  expect(screen.queryByRole("region", { name: "Detalles" })).toBeNull();
  fireEvent.click(await screen.findByRole("button", { name: "Mostrar Detalles" }));
  expect(screen.getByRole("region", { name: "Detalles" })).toBeDefined();
});

it("restablece la disposición original", async () => {
  pintar();
  fireEvent.click(await screen.findByRole("button", { name: "Ocultar Detalles" }));
  fireEvent.click(screen.getByRole("button", { name: "Restablecer disposición" }));
  expect(screen.getByRole("region", { name: "Detalles" })).toBeDefined();
  expect(screen.queryByRole("button", { name: "Mostrar Detalles" })).toBeNull();
});

it("mueve y redimensiona con el teclado desde la barra de título", async () => {
  pintar();
  const asa = await screen.findByRole("group", { name: /Mover Detalles/ });
  fireEvent.keyDown(asa, { key: "ArrowLeft" });
  fireEvent.keyDown(asa, { key: "ArrowLeft", shiftKey: true });
  const guardado = JSON.parse(localStorage.getItem("prueba")!).layout.find((c: { i: string }) => c.i === "det");
  expect(guardado).toMatchObject({ x: 7, w: 3 });
});
