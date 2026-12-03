import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("opens the existing approval in Action from Details and sends only one decision", async () => {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/decision")) return new Response(null, {status: 204});
    return Response.json({
      events: [], running: true, dropped: false,
      pending: {id: "review", operation: "edit", path: "work.md", before: "Antes", after: "Después",
        expiresAt: new Date(Date.now() + 60_000).toISOString()},
    });
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "fixture", agentName: "Agente de prueba",
      directory: "/project/branch", branch: "feature/work", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);

  const review = await screen.findByRole("button", {name: "Revisar permiso pendiente"});
  const action = screen.getByRole("tab", {name: "Acción"});
  const details = screen.getByRole("tab", {name: "Detalles"});
  fireEvent.click(details);
  expect(within(screen.getByRole("tabpanel", {name: "Detalles"})).getByText("feature/work")).toBeDefined();
  expect(screen.queryByRole("button", {name: "Aprobar"})).toBeNull();

  fireEvent.click(review);
  expect(document.activeElement).toBe(action);
  const panel = screen.getByRole("tabpanel", {name: "Acción"});
  expect(within(panel).getByLabelText("Cambios solicitados").textContent).toContain("- Antes\n+ Después");
  fireEvent.click(within(panel).getByRole("button", {name: "Aprobar"}));
  fireEvent.click(details);
  fireEvent.click(review);
  const approve = within(panel).getByRole("button", {name: "Aprobar"});
  expect((approve as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(approve);
  expect(fetcher.mock.calls.filter(([route]) => route.endsWith("/decision"))).toHaveLength(1);
});
