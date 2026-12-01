import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import yaml from "../../../internal/catalog/harnesses.yaml?raw";
import {
  idsDeVistasObsoletas, registroCatalogo, VistaCatalogo, type RegistroCatalogo,
} from "../generic/VistaCatalogo";
import type { EntradaCatalogo } from "../generic/catalogo";
import { ProveedorIdioma } from "../i18n/idioma";
import { Catalogo } from "./Catalogo";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const texto = { es: "Descripción real", en: "Real description" };
const arnes: EntradaCatalogo = {
  grupo: "arnes", id: "arnes-añadido", name: "Arnés añadido", description: texto,
  longDescription: texto, type: "tipo-futuro", scope: "global",
  allAgents: true, agents: [], installModes: [], dependsOn: [], thirdParty: false,
};
const entradaSkill = { ...arnes, id: "skill-local", name: "Skill local", type: "skill" };
const catalogo = { schemaVersion: 1, harnesses: [arnes, entradaSkill], starters: [] };
const contenedor = () => render(<ProveedorIdioma inicial="es"><Catalogo /></ProveedorIdioma>);

describe("pantalla de Catálogo", () => {
  it("muestra un arnés y un tipo nuevos sin registrar un componente", async () => {
    const pedir = vi.fn().mockResolvedValue(Response.json(catalogo));
    vi.stubGlobal("fetch", pedir);
    contenedor();
    const nuevo = await screen.findByRole("heading", {name: "Arnés añadido"});
    expect(within(nuevo.closest("article")!).getByText("Descripción real")).toBeDefined();
    const grupo = screen.getByRole("group", { name: "Tipo de arnés" });
    fireEvent.click(within(grupo).getByRole("button", {name: "Skill"}));
    expect(screen.queryByText("Arnés añadido")).toBeNull();
    expect(screen.getByText("Skill local")).toBeDefined();
    fireEvent.click(within(grupo).getByRole("button", {name: "tipo-futuro"}));
    expect(screen.getByRole("button", {name: "tipo-futuro"}).getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByText("Arnés añadido")).toBeDefined();
    expect(pedir).toHaveBeenCalledWith("/api/v1/catalog", expect.objectContaining({ credentials: "same-origin", redirect: "error", signal: expect.any(AbortSignal) }));
  });

  it("expone carga y recuperación de un error sin inventar datos", async () => {
    let responder: (r: Response) => void = () => {};
    const pedir = vi.fn()
      .mockImplementationOnce(() => new Promise<Response>(resolve => { responder = resolve; }))
      .mockResolvedValueOnce(Response.json(catalogo));
    vi.stubGlobal("fetch", pedir);
    contenedor();
    expect(screen.getByRole("status", {name: "Cargando catálogo"})).toBeDefined();
    await act(async () => responder(new Response("", {status: 401})));
    expect(await screen.findByRole("alert")).toBeDefined();
    expect(screen.queryByText("Arnés añadido")).toBeNull();
    fireEvent.click(screen.getByRole("button", {name: "Reintentar"}));
    expect(await screen.findByText("Arnés añadido")).toBeDefined();
  });

  it("representa catálogo vacío y filtros sin coincidencias", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({...catalogo, harnesses: []})));
    contenedor();
    expect(await screen.findByText("El catálogo está vacío.")).toBeDefined();
    fireEvent.click(screen.getByRole("button", {name: "Starters"}));
    expect(screen.getByText("Sin arneses de este tipo.")).toBeDefined();
  });
});

describe("registro de Catálogo", () => {
  it("aplica el registro por entrada y ranura y ofrece fila genérica", () => {
    const registro: RegistroCatalogo = {
      [arnes.id]: {tarjeta: () => <article>Vista propia</article>},
    };
    render(<ProveedorIdioma inicial="es">
      <VistaCatalogo entrada={arnes} ranura="tarjeta" registro={registro} />
      <VistaCatalogo entrada={arnes} ranura="fila" registro={registro} />
    </ProveedorIdioma>);
    expect(screen.getByText("Vista propia")).toBeDefined();
    expect(screen.getByRole("heading", {name: "Arnés añadido"})).toBeDefined();
  });

  it("detecta registros huérfanos frente a los IDs del catálogo maestro", () => {
    // El catálogo maestro usa una entrada de secuencia por ID.
    const ids = new Set(Array.from(yaml.matchAll(/^  - id:\s+([^#\s]+)\s*$/gm), match => match[1]));
    expect(ids.size).toBeGreaterThan(0);
    expect(idsDeVistasObsoletas(registroCatalogo, ids)).toEqual([]);
    expect(idsDeVistasObsoletas({"registro-obsoleto": {}}, ids)).toEqual(["registro-obsoleto"]);
  });
});
