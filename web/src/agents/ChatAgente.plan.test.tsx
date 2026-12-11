import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import type { PlanCodexEstado } from "./chatApi";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("activa /plan como control de Codex y pasa a implementación sin enviar otro turno", async () => {
  let state: PlanCodexEstado = {available: true, mode: "default", revision: 1};
  const fetcher = vi.fn(async (route: string, request?: RequestInit) => {
    if (route.endsWith("/collaboration")) {
      const {mode} = JSON.parse(String(request?.body));
      state = mode === "plan" ? {
        available: true, mode: "plan", revision: 2, status: "completed",
        steps: [{text: "Revisar la propuesta", status: "completed"}], proposal: "Texto del plan",
      } : {...state, mode: "default", revision: 3};
      return Response.json(state);
    }
    return Response.json({events: [], running: true, busy: false, dropped: false, planning: state});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const selector = await screen.findByRole("button", {name: "Activar modo Plan"});
  expect(selector.getAttribute("aria-pressed")).toBe("false");
  fireEvent.change(screen.getByRole("textbox", {name: "Mensaje"}), {target: {value: "/plan"}});
  fireEvent.submit(screen.getByRole("textbox", {name: "Mensaje"}).closest("form")!);
  const plan = await screen.findByRole("region", {name: "Plan de Codex"});
  expect(within(plan).getByText("Texto del plan")).toBeDefined();
  expect(within(plan).getByText("Revisar la propuesta")).toBeDefined();
  expect(screen.getByRole("button", {name: "Modo Plan activo"}).getAttribute("aria-pressed")).toBe("true");
  fireEvent.click(within(plan).getByRole("button", {name: "Pasar a implementación"}));
  await waitFor(() => expect(screen.getByRole("button", {name: "Activar modo Plan"})).toBeDefined());

  const controlRequests = fetcher.mock.calls.filter(([route]) => route.endsWith("/collaboration"));
  expect(controlRequests.map(([, request]) => JSON.parse(String(request?.body)))).toEqual([
    {projectId: "project", id: "chat", mode: "plan"},
    {projectId: "project", id: "chat", mode: "default"},
  ]);
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(false);
});
