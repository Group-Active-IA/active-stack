import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import { ObjetivoCodex } from "./ObjetivoCodex";
import type { CambioObjetivoCodex, ObjetivoCodexEstado } from "./chatApi";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function montarCodex(inicial: ObjetivoCodexEstado) {
  let estado = inicial;
  const cambios: CambioObjetivoCodex[] = [];
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route.endsWith("/goal")) {
      const cambio = JSON.parse(String(init?.body)) as CambioObjetivoCodex;
      cambios.push(cambio);
      const goal = cambio.action === "save" ? {
        objective: cambio.objective, status: "active" as const, tokenBudget: cambio.tokenBudget, tokensUsed: 0, timeUsedSeconds: 0,
      } : cambio.action === "clear" || !estado.goal ? null : {...estado.goal, status: cambio.action === "pause" ? "paused" as const : "active" as const};
      estado = {...estado, revision: estado.revision + 1, goal};
      return Response.json(estado);
    }
    return Response.json({events: [], running: true, busy: false, dropped: false, goal: estado});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "codex", agentName: "Codex",
      directory: "/project", running: true, persisted: inicial.availability !== "ephemeral"}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  return {fetcher, cambios, emitir: (goal: ObjetivoCodexEstado["goal"]) => { estado = {...estado, goal, revision: estado.revision + 1}; }};
}

it("gestiona /goal dentro del hilo e incorpora contadores de Codex sin enviar un mensaje", async () => {
  const {fetcher, cambios, emitir} = montarCodex({availability: "available", revision: 1, goal: null});
  await screen.findByRole("button", {name: "Definir objetivo"});
  const mensaje = screen.getByRole("textbox", {name: "Mensaje"});
  fireEvent.change(mensaje, {target: {value: "/goal Revisar los casos de prueba"}});
  fireEvent.keyDown(mensaje, {key: "Enter"});
  expect((screen.getByRole("textbox", {name: "Qué debe lograr Codex"}) as HTMLTextAreaElement).value).toBe("Revisar los casos de prueba");
  fireEvent.change(screen.getByRole("spinbutton", {name: "Presupuesto de tokens (opcional)"}), {target: {value: "200"}});
  fireEvent.click(screen.getByRole("button", {name: "Guardar objetivo"}));
  await screen.findByText("0 de 200 tokens usados · 0 s de trabajo");
  expect(cambios[0]).toMatchObject({action: "save", objective: "Revisar los casos de prueba", tokenBudget: 200});
  fireEvent.click(screen.getByRole("button", {name: "Pausar objetivo"}));
  await screen.findByText("En pausa");
  fireEvent.click(screen.getByRole("button", {name: "Reanudar objetivo"}));
  await screen.findByText("Activo");
  emitir({objective: "Revisar los casos de prueba", status: "budgetLimited", tokenBudget: 200, tokensUsed: 210, timeUsedSeconds: 12});
  await screen.findByText("Presupuesto alcanzado", {}, {timeout: 2500});
  expect(screen.getByText("210 de 200 tokens usados · 12 s de trabajo")).toBeDefined();
  fireEvent.click(screen.getByRole("button", {name: "Editar objetivo"}));
  fireEvent.change(screen.getByRole("textbox", {name: "Qué debe lograr Codex"}), {target: {value: "Revisar casos nuevos"}});
  fireEvent.click(screen.getByRole("button", {name: "Guardar objetivo"}));
  await screen.findByText("Revisar casos nuevos");
  fireEvent.click(screen.getByRole("button", {name: "Quitar objetivo"}));
  expect(cambios.map(cambio => cambio.action)).toEqual(["save", "pause", "resume", "save"]);
  fireEvent.click(screen.getByRole("button", {name: "Confirmar y quitar objetivo"}));
  await screen.findByRole("button", {name: "Definir objetivo"});
  expect(cambios.map(cambio => cambio.action)).toEqual(["save", "pause", "resume", "save", "clear"]);
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(false);
});

it.each([
  {availability: "ephemeral" as const, mensaje: /disponibles en hilos guardados/},
  {availability: "unsupported" as const, mensaje: /instalación de Codex no ofrece objetivos/},
])("explica por qué /goal no está disponible ($availability)", async ({availability, mensaje}) => {
  const {fetcher} = montarCodex({availability, revision: 1, goal: null});
  await waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.includes("/events?"))).toBe(true));
  const compositor = screen.getByRole("textbox", {name: "Mensaje"});
  fireEvent.change(compositor, {target: {value: "/goal"}});
  fireEvent.keyDown(compositor, {key: "Enter"});
  await screen.findByText(mensaje);
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/goal") || route.endsWith("/send"))).toBe(false);
});

it("deshabilita la baja si un turno empieza con la confirmación abierta", () => {
  const cambiar = vi.fn();
  const estado: ObjetivoCodexEstado = {availability: "available", revision: 1, goal: {
    objective: "Prueba", status: "active", tokenBudget: null, tokensUsed: 0, timeUsedSeconds: 0,
  }};
  const interfaz = (ocupado: boolean) => <ProveedorIdioma inicial="es"><ObjetivoCodex estado={estado}
    ocupado={ocupado} conectado edicion={undefined} actualizarEdicion={() => {}} mostrar
    cerrar={() => {}} cambiar={cambiar} /></ProveedorIdioma>;
  const {rerender} = render(interfaz(true));
  expect((screen.getByRole("button", {name: "Quitar objetivo"}) as HTMLButtonElement).disabled).toBe(true);
  rerender(interfaz(false));
  fireEvent.click(screen.getByRole("button", {name: "Quitar objetivo"}));
  rerender(interfaz(true));
  const confirmar = screen.getByRole("button", {name: "Confirmar y quitar objetivo"}) as HTMLButtonElement;
  expect(confirmar.disabled).toBe(true);
  fireEvent.click(confirmar);
  expect(cambiar).not.toHaveBeenCalled();
});
