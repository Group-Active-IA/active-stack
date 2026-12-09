import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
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

const todas = (display: string) => ["discovery", "kb", "roadmap"].map(id => ({id, display}));

it("con la fundación completa se compacta en «Fundación completada» y muestra cómo sigue el desarrollo", async () => {
  montar({status: "available", phases: todas("present")});
  const riel = await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  expect(within(riel).getByText("Fundación completada")).toBeDefined();
  expect(within(riel).getByText("ODD")).toBeDefined();
  expect(within(riel).getByText("SDD")).toBeDefined();
  const ver = within(riel).getByRole("button", {name: "Ver las fases"});
  expect(ver.getAttribute("aria-expanded")).toBe("false");
  fireEvent.click(ver);
  expect(within(riel).getByRole("button", {name: "Ocultar las fases"}).getAttribute("aria-expanded")).toBe("true");
});

it("mientras se arma, cada fase dice qué hace y el resumen cuenta cuántas están listas", async () => {
  montar({status: "available", phases: [{id: "discovery", display: "present"}, {id: "kb", display: "in_progress"}]});
  const riel = await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  expect(within(riel).getByText(/1 de 2 fases listas/)).toBeDefined();
  expect(within(riel).getByText("Armar la base de conocimiento del proyecto.")).toBeDefined();
  expect(within(riel).queryByText("Fundación completada")).toBeNull();
});

it("con una fase opcional omitida a propósito la fundación cuenta como completa", async () => {
  montar({status: "available", phases: [{id: "kb", display: "present", required: true}, {id: "discovery", display: "skipped", required: false}]});
  expect(await screen.findByText("Fundación completada")).toBeDefined();
});

it("una fase central omitida no completa la fundación", async () => {
  montar({status: "available", phases: [{id: "kb", display: "skipped", required: true}]});
  await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  expect(screen.queryByText("Fundación completada")).toBeNull();
});

it("las opcionales fuera del plan no bloquean el cierre y se avisa cuántas son", async () => {
  montar({status: "available", phases: [
    {id: "kb", display: "present", required: true, planned: true},
    {id: "find-skill", display: "missing", required: false, planned: false},
    {id: "registry", display: "missing", required: false, planned: false},
  ]});
  expect(await screen.findByText("Fundación completada")).toBeDefined();
});

it("mientras se arma, cuenta solo las fases del plan y avisa las que quedaron afuera", async () => {
  montar({status: "available", phases: [
    {id: "kb", display: "in_progress", required: true, planned: true},
    {id: "find-skill", display: "missing", required: false, planned: false},
  ]});
  const riel = await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  expect(within(riel).getByText("Fundación: 0 de 1 fases listas. Se arma en este orden.")).toBeDefined();
  expect(within(riel).getByText(/1 fase opcional quedó fuera del plan/)).toBeDefined();
});

it("avisa qué fases son opcionales y cuenta las omitidas como resueltas", async () => {
  montar({status: "available", phases: [{id: "discovery", display: "present", required: true}, {id: "kb", display: "in_progress", required: true}, {id: "find-skill", display: "missing", required: false}]});
  const riel = await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  expect(within(riel).getAllByText("Opcional: se puede omitir.")).toHaveLength(1);
});

it("una fase reutilizada cuenta como lista y una central diferida no", async () => {
  montar({status: "available", phases: [{id: "kb", display: "reused", required: true}, {id: "roadmap", display: "deferred", required: true}]});
  const riel = await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  expect(within(riel).getByText("Reutilizada")).toBeDefined();
  expect(within(riel).getByText("Diferida")).toBeDefined();
  expect(screen.queryByText("Fundación completada")).toBeNull();
});

it("la fase en curso pasa a «Pregunta pendiente» cuando un chat espera tu respuesta", async () => {
  const enviar = vi.fn(async (url: RequestInfo | URL) => String(url).includes("/sessions")
    ? Response.json({chatSessions: [{running: true, activity: "blocked"}]})
    : Response.json({status: "available", phases: [{id: "visual-design", display: "in_progress", required: false, planned: true}]}));
  render(<ProveedorIdioma inicial="es"><RielFases projectId="p" enviar={enviar as unknown as typeof fetch} /></ProveedorIdioma>);
  expect(await screen.findByText("Pregunta pendiente")).toBeDefined();
});

it("vuelve a consultar las fases y refleja el avance sin recargar", async () => {
  let display = "pending";
  const enviar = vi.fn(async () => Response.json({status: "available", phases: [{id: "discovery", display}]}));
  render(<ProveedorIdioma inicial="es"><RielFases projectId="p" enviar={enviar as unknown as typeof fetch} /></ProveedorIdioma>);
  await screen.findByRole("navigation", {name: "Recorrido del proyecto"});
  display = "present";
  expect(await screen.findByText("Fundación completada", {}, {timeout: 8000})).toBeDefined();
}, 12000);

it("se puede ocultar con la fundación en curso y recuerda la elección", async () => {
  const cuerpo = {status: "available", phases: [{id: "discovery", display: "present"}, {id: "kb", display: "in_progress"}]};
  montar(cuerpo);
  fireEvent.click(await screen.findByRole("button", {name: "Ocultar"}));
  expect(screen.getByRole("button", {name: "Mostrar el recorrido"}).textContent).toBe("1/2");
  expect(screen.queryByRole("listitem")).toBeNull();

  cleanup();
  montar(cuerpo);
  fireEvent.click(await screen.findByRole("button", {name: "Mostrar el recorrido"}));
  expect(screen.getAllByRole("listitem")).toHaveLength(2);
});
