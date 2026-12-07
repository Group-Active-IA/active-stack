import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { RielFases } from "./RielFases";

afterEach(cleanup);

function montar(cuerpo: unknown, ok = true) {
  const enviar = vi.fn(async () => ok ? Response.json(cuerpo) : new Response(null, {status: 500}));
  render(<ProveedorIdioma inicial="es"><RielFases projectId="p" enviar={enviar as unknown as typeof fetch} /></ProveedorIdioma>);
}

it("muestra el recorrido y marca la fase en curso", async () => {
  montar({status: "available", phases: [{id: "discovery", display: "present"}, {id: "kb", display: "in_progress"}, {id: "roadmap", display: "pending"}]});
  const riel = await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  expect(riel.querySelectorAll("li")).toHaveLength(3);
  expect(riel.querySelector('[aria-current="step"]')?.textContent).toContain("Base de conocimiento");
});

it.each([
  {status: "missing"},
  {status: "available", phases: []},
])("no aparece si el proyecto no usa Fundación (%j)", async cuerpo => {
  montar(cuerpo);
  await new Promise(r => setTimeout(r, 30));
  expect(screen.queryByRole("navigation")).toBeNull();
});

it("no aparece si no se puede leer", async () => {
  montar({}, false);
  await new Promise(r => setTimeout(r, 30));
  expect(screen.queryByRole("navigation")).toBeNull();
});
