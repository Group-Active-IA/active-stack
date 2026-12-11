import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import { listarArchivos } from "./archivosApi";

vi.mock("./archivosApi", () => ({listarArchivos: vi.fn()}));

beforeEach(() => vi.mocked(listarArchivos).mockResolvedValue({files: [{path: "README.md"}, {path: "docs", dir: true}]}));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.mocked(listarArchivos).mockReset();
});

function montar(agente = "claude") {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    if (route.includes("/events")) return Response.json({events: [], running: true, dropped: false});
    return Response.json({});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial="es"><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: agente, agentName: agente, directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  return fetcher;
}

const envios = (fetcher: ReturnType<typeof montar>) => fetcher.mock.calls.filter(([route]) => route.endsWith("/send"));

it("«@RE» muestra los archivos y Enter inserta el elegido sin enviar", async () => {
  const fetcher = montar();
  const caja = await screen.findByRole("textbox", {name: "Mensaje"}) as HTMLTextAreaElement;
  fireEvent.change(caja, {target: {value: "mirá @RE"}});
  expect(await screen.findByRole("option", {name: /README\.md/}, {timeout: 3000})).toBeDefined();
  expect(listarArchivos).toHaveBeenCalledWith("project", "chat", "RE", expect.anything());
  fireEvent.keyDown(caja, {key: "Enter"});
  expect(caja.value).toBe("mirá @README.md ");
  expect(envios(fetcher)).toHaveLength(0);
});

it("Enter sobre una carpeta baja un nivel y deja el menú abierto", async () => {
  const fetcher = montar();
  const caja = await screen.findByRole("textbox", {name: "Mensaje"}) as HTMLTextAreaElement;
  fireEvent.change(caja, {target: {value: "@"}});
  await screen.findByRole("option", {name: /docs/}, {timeout: 3000});
  fireEvent.keyDown(caja, {key: "ArrowDown"});
  fireEvent.keyDown(caja, {key: "Enter"});
  expect(caja.value).toBe("@docs/");
  await vi.waitFor(() => expect(listarArchivos).toHaveBeenCalledWith("project", "chat", "docs/", expect.anything()), {timeout: 3000});
  expect(await screen.findByRole("listbox")).toBeDefined();
  expect(envios(fetcher)).toHaveLength(0);
});

it("flecha abajo mueve la selección y Escape cierra la lista", async () => {
  montar();
  const caja = await screen.findByRole("textbox", {name: "Mensaje"}) as HTMLTextAreaElement;
  fireEvent.change(caja, {target: {value: "@RE"}});
  await screen.findAllByRole("option", {}, {timeout: 3000});
  fireEvent.keyDown(caja, {key: "ArrowDown"});
  expect(screen.getAllByRole("option")[1]?.getAttribute("aria-selected")).toBe("true");
  fireEvent.keyDown(caja, {key: "Escape"});
  expect(screen.queryAllByRole("option")).toHaveLength(0);
});

it("sin menú, Enter envía como siempre", async () => {
  const fetcher = montar();
  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(caja, {target: {value: "hola"}});
  fireEvent.keyDown(caja, {key: "Enter"});
  await vi.waitFor(() => expect(envios(fetcher)).toHaveLength(1));
  expect(listarArchivos).not.toHaveBeenCalled();
});

it("con otro agente no consulta archivos", async () => {
  montar("codex");
  const caja = await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(caja, {target: {value: "mirá @RE"}});
  await new Promise(r => setTimeout(r, 400));
  expect(listarArchivos).not.toHaveBeenCalled();
});
