import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { UsoAgentes } from "./UsoAgentes";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("shows the quota provider's diagnostic and clears it after a successful retry", async () => {
  vi.stubGlobal("fetch", vi.fn()
    .mockResolvedValueOnce(Response.json({sessions: [], quotaProviders: [{id: "codex", name: "Codex"}]}))
    .mockResolvedValueOnce(Response.json([]))
    .mockResolvedValueOnce(Response.json({available: false, reason: "quota_subscription"}))
    .mockResolvedValueOnce(Response.json({primary: {remainingPercent: 75}, secondary: null})));
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: "Consultar cupo"}));
  expect((await screen.findByRole("alert")).textContent).toContain("Iniciá sesión en la CLI del agente");
  fireEvent.click(screen.getByRole("button", {name: "Consultar cupo"}));
  expect(await screen.findByText("75%")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("distinguishes a missing window from a reported zero quota", async () => {
  vi.stubGlobal("fetch", vi.fn()
    .mockResolvedValueOnce(Response.json({sessions: [], quotaProviders: [{id: "codex", name: "Codex"}]}))
    .mockResolvedValueOnce(Response.json([]))
    .mockResolvedValueOnce(Response.json({available: true, primary: null, secondary: {
      remainingPercent: 0, windowDurationMins: 10080, resetsAt: 1893456000,
    }})));
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: "Consultar cupo"}));
  const primary = await screen.findByRole("listitem", {name: "Ventana principal"});
  expect(primary.textContent).toContain("Sin datos");
  expect(primary.textContent).not.toContain("0%");
  const secondary = screen.getByRole("listitem", {name: "Ventana secundaria"});
  expect(secondary.textContent).toContain("0%");
  expect(secondary.textContent).toContain("Se restablece");
  expect(secondary.querySelector("time")?.getAttribute("datetime")).toBe("2030-01-01T00:00:00.000Z");
  expect(screen.queryByText("Claude está cerca del límite")).toBeNull();
});

it("shows the availability diagnostic when Codex returns no windows", async () => {
  vi.stubGlobal("fetch", vi.fn()
    .mockResolvedValueOnce(Response.json({sessions: [], quotaProviders: [{id: "codex", name: "Codex"}]}))
    .mockResolvedValueOnce(Response.json([]))
    .mockResolvedValueOnce(Response.json({available: false, reason: "quota_unavailable"})));
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: "Consultar cupo"}));
  expect(await screen.findByText("El agente no informó el cupo restante.")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(screen.queryByRole("listitem", {name: "Ventana principal"})).toBeNull();
});

it("distinguishes unobserved, stale and observed Claude quota and uses the recorded source", async () => {
  const observedAt = Math.floor(Date.now() / 1000);
  const fetcher = vi.fn()
    .mockResolvedValueOnce(Response.json({sessions:[], quotaProviders:[{id:"claude", name:"Claude Code"}]}))
    .mockResolvedValueOnce(Response.json([]))
    .mockResolvedValueOnce(Response.json({available:false, reason:"quota_unobserved"}))
    .mockResolvedValueOnce(Response.json({available:false, reason:"quota_stale", observedAt:1893456000}))
    .mockResolvedValueOnce(Response.json({available:true, observedAt, primary:{remainingPercent:0}}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name:"Consultar cupo"}));
  expect(await screen.findByText(/Todavía no hay una observación de Claude/)).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name:"Consultar cupo"}));
  expect(await screen.findByText(/La última observación de Claude venció/)).toBeDefined();
  expect(screen.getByText("Observado en una terminal de esta GUI").closest("p")?.querySelector("time")?.dateTime).toBe("2030-01-01T00:00:00.000Z");
  fireEvent.click(screen.getByRole("button", {name:"Consultar cupo"}));
  expect((await screen.findByRole("listitem", {name:"Ventana de 5 horas"})).textContent).toContain("0%");
  expect(screen.getByRole("listitem", {name:"Ventana de 7 días"}).textContent).toContain("Sin datos");
  expect(fetcher.mock.calls.filter(([route]) => route === "/api/v1/usage/quota?agent=claude")).toHaveLength(3);
});

it("advierte solo para la ventana vigente de Claude con 10% o menos y muestra su reinicio", async () => {
  const observedAt = Math.floor(Date.now() / 1000);
  const resetsAt = observedAt + 3600;
  const fetcher = vi.fn()
    .mockResolvedValueOnce(Response.json({sessions:[], quotaProviders:[{id:"claude", name:"Claude Code"}]}))
    .mockResolvedValueOnce(Response.json([]))
    .mockResolvedValueOnce(Response.json({available:true, observedAt, primary:{remainingPercent:10, resetsAt}, secondary:{remainingPercent:11}}));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  const consultar = await screen.findByRole("button", {name:"Consultar cupo"});
  expect(fetcher).toHaveBeenCalledTimes(2);
  fireEvent.click(consultar);
  const primaria = await screen.findByRole("listitem", {name:"Ventana de 5 horas"});
  const aviso = within(primaria).getByRole("status");
  expect(aviso.textContent).toContain("Claude está cerca del límite");
  expect(aviso.textContent).toContain("10%");
  expect(aviso.querySelector("time")?.dateTime).toBe(new Date(resetsAt * 1000).toISOString());
  const secundaria = screen.getByRole("listitem", {name:"Ventana de 7 días"});
  expect(within(secundaria).queryByRole("status")).toBeNull();
});

it("retira el aviso cuando se restablece la ventana o vence la observación sin volver a consultar", async () => {
  const fetcher = vi.fn()
    .mockResolvedValueOnce(Response.json({sessions:[], quotaProviders:[{id:"claude", name:"Claude Code"}]}))
    .mockResolvedValueOnce(Response.json([]));
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  const consultar = await screen.findByRole("button", {name:"Consultar cupo"});
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2026-12-03T12:00:00Z"));
  const observedAt = Date.now() / 1000;
  fetcher.mockResolvedValueOnce(Response.json({available:true, observedAt, primary:{remainingPercent:5, resetsAt:observedAt+60}, secondary:{remainingPercent:0}}));
  await act(async () => { fireEvent.click(consultar); });
  const primaria = screen.getByRole("listitem", {name:"Ventana de 5 horas"});
  const secundaria = screen.getByRole("listitem", {name:"Ventana de 7 días"});
  expect(within(primaria).getByRole("status")).toBeDefined();
  expect(within(secundaria).getByRole("status")).toBeDefined();
  act(() => vi.advanceTimersByTime(60_000));
  expect(within(primaria).queryByRole("status")).toBeNull();
  expect(primaria.textContent).toContain("Sin datos");
  expect(within(secundaria).getByRole("status")).toBeDefined();
  act(() => vi.advanceTimersByTime(14 * 60_000));
  expect(screen.getByText(/La última observación de Claude venció/)).toBeDefined();
  expect(screen.queryByText("Claude está cerca del límite")).toBeNull();
  expect(fetcher).toHaveBeenCalledTimes(3);
});

it("requiere elegir explícitamente el proyecto que se usará para preparar evidencia", async () => {
  sessionStorage.setItem("active-stack.current-project", "anterior");
  try {
    vi.stubGlobal("fetch", vi.fn()
      .mockResolvedValueOnce(Response.json({sessions: [], quotaProviders: []}))
      .mockResolvedValueOnce(Response.json([{id: "actual", name: "Nuevo", path: "/proyectos/nuevo"}])));
    render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
    const proyecto = await screen.findByLabelText("Proyecto") as HTMLSelectElement;
    expect(proyecto.value).toBe("");
    expect(screen.queryByLabelText("PR fusionado")).toBeNull();
    fireEvent.change(proyecto, {target: {value: "actual"}});
    expect(screen.getByLabelText("PR fusionado")).toBeDefined();
    expect(screen.getByText("/proyectos/nuevo", {exact: true})).toBeDefined();
    fireEvent.change(proyecto, {target: {value: ""}});
    expect(screen.queryByLabelText("PR fusionado")).toBeNull();
  } finally {
    sessionStorage.removeItem("active-stack.current-project");
  }
});
