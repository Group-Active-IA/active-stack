import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { Transcripciones } from "./Transcripciones";

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

it("lista las conversaciones y abre una en solo lectura", async () => {
  vi.stubGlobal("fetch", vi.fn(async (route: string) => route.includes("id=")
    ? Response.json({id: "a", messages: [{role: "user", text: "Hola"}, {role: "assistant", text: "Buenas"}]})
    : Response.json({transcripts: [{id: "a", modified: "2026-12-07T10:00:00Z", preview: "Hola, armame algo"}]})));
  render(<ProveedorIdioma inicial="es"><Transcripciones projectId="p" /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: "Hola, armame algo"}));
  expect(await screen.findByText("Buenas")).toBeDefined();
  expect(screen.queryByRole("textbox")).toBeNull();
  fireEvent.click(screen.getByRole("button", {name: "Volver a la lista"}));
  expect(await screen.findByRole("button", {name: "Hola, armame algo"})).toBeDefined();
});

it("avisa si no hay conversaciones guardadas", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({transcripts: []})));
  render(<ProveedorIdioma inicial="es"><Transcripciones projectId="p" /></ProveedorIdioma>);
  expect(await screen.findByText(/no hay conversaciones guardadas/i)).toBeDefined();
});
