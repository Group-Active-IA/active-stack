import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { Trabajo } from "./Trabajo";

afterEach(() => {
  cleanup();
  sessionStorage.clear();
  vi.unstubAllGlobals();
});

function renderWork() {
  return render(<ProveedorIdioma inicial="es"><Trabajo projectId="project" /></ProveedorIdioma>);
}

it("confirma sólo la identidad sugerida y presenta fichas y PR con sus fuentes", async () => {
  const github = { python: "available", github: "available", account: "ana", reviews: [
    { title: "Vista previa", number: 12, url: "https://github.com/test/project/pull/12" },
  ] };
  const identity = { ok: true, team_mode: true, members: [{ id: "m1", name: "Ana" }] };
  const respuestasWork = [
    { ...github, identity: { ...identity, suggested: "m1" } },
    { ...github, identity: {
      ...identity, me: "m1", fichas: [{
        id: "GUI-18", title: "Trabajo", source: "clickupSnapshot", observedAt: "2026-12-01", dependencies: ["GUI-01"],
      }],
    } },
  ];
  const fetch = vi.fn(async (url: string) => url.includes("/projects/delivery")
    ? Response.json({ openspec: "missing", changes: [], handoffs: [] })
    : Response.json(respuestasWork.shift()));
  vi.stubGlobal("fetch", fetch);
  renderWork();
  fireEvent.click(await screen.findByRole("button", { name: /confirmar identidad/i }));
  // La ficha aparece en «Mis fichas» y, con su modo, en «Entrega».
  expect((await screen.findAllByText("GUI-18 · Trabajo")).length).toBe(2);
  expect(screen.getByText(/última observación local/)).toBeDefined();
  expect(screen.getByText("GUI-01")).toBeDefined();
  expect(screen.getByRole("link", {name: "Preparar sesión · GUI-18"}).getAttribute("href"))
    .toBe("#/proyectos/project/sesiones?ficha=GUI-18");
  expect(screen.getByRole("link", { name: "#12 · Vista previa" }).getAttribute("href"))
    .toBe("https://github.com/test/project/pull/12");
  expect(fetch).toHaveBeenCalledWith("/api/v1/projects/work?id=project&confirmed=m1", expect.anything());
});

it("explica por separado las dependencias ausentes", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({ python: "missing", github: "missing", reviews: [] })));
  renderWork();
  expect(await screen.findByText(/Se necesita Python/)).toBeDefined();
  expect(screen.getByText(/Se necesita GitHub CLI/)).toBeDefined();
});

it("explains the linked Git metadata limit without claiming the origin is missing", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({
    python: "available", github: "linkedMetadata", linkedGitMetadata: true, reviews: [],
  })));
  renderWork();
  expect(await screen.findByText(/usa metadatos de Git enlazados/)).toBeDefined();
  expect(screen.queryByText(/no tiene un origen de GitHub/)).toBeNull();
});
