import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { CambiosChat } from "./CambiosChat";

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

function montar(respuesta: unknown) {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json(respuesta)));
  render(<ProveedorIdioma inicial="es"><CambiosChat projectId="p" id="c" trabajando={false} /></ProveedorIdioma>);
}

it("lista los archivos con su estado en palabras", async () => {
  montar({available: true, changes: [{status: "modified", path: "src/a.ts"}, {status: "untracked", path: "b.ts"}]});
  expect(await screen.findByText("src/a.ts")).toBeDefined();
  expect(screen.getByText("Modificado")).toBeDefined();
  expect(screen.getByText("Nuevo sin seguimiento")).toBeDefined();
});

it("explica cuando la carpeta no usa git", async () => {
  montar({available: false, changes: []});
  expect(await screen.findByText(/no usa git/)).toBeDefined();
});

it("dice que no hay cambios si git no ve ninguno", async () => {
  montar({available: true, changes: []});
  expect(await screen.findByText("No hay cambios pendientes.")).toBeDefined();
});
