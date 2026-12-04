import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { FundacionResumen } from "./FundacionResumen";

afterEach(cleanup);

function pintar(respuesta: Response | Error) {
  const enviar = vi.fn(async () => { if (respuesta instanceof Error) throw respuesta; return respuesta; });
  render(<ProveedorIdioma inicial="es"><dl><FundacionResumen projectId="p" enviar={enviar as unknown as typeof fetch} /></dl></ProveedorIdioma>);
}

it("shows the current phase while the foundation is in progress", async () => {
  pintar(Response.json({status: "available", step: "roadmap"}));
  expect(await screen.findByText("En curso · Roadmap")).toBeDefined();
});

it("shows complete, not started and no data", async () => {
  pintar(Response.json({status: "available", step: "done"}));
  expect(await screen.findByText("Completa")).toBeDefined();
  cleanup();
  pintar(Response.json({status: "missing"}));
  expect(await screen.findByText("Sin iniciar")).toBeDefined();
  cleanup();
  pintar(new Error("down"));
  expect(await screen.findByText("Sin dato")).toBeDefined();
});
