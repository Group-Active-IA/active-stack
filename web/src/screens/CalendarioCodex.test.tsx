import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { TareaProgramada } from "../agents/chatApi";
import { ProveedorIdioma } from "../i18n/idioma";
import { CalendarioCodex } from "./CalendarioCodex";

const regla = {
  title: "Revisar entregas", prompt: "Revisá los cambios", frequency: "weekly",
  date: "2027-01-08", time: "09:30", zone: "America/Argentina/Mendoza",
} as const;
const tarea: TareaProgramada = {...regla, id: "task-a", revision: 1, status: "draft"};
const ruta = "/api/v1/chat/scheduled-tasks";
const abiertas = (tasks: TareaProgramada[]) => Response.json({tasks, unattendedEnabled: false});
const app = (projectId = "p") => <ProveedorIdioma inicial="es"><CalendarioCodex projectId={projectId} /></ProveedorIdioma>;
const abrir = () => {screen.getByText("Calendario de Codex").closest("details")!.open = true;};
const clic = (name: string) => fireEvent.click(screen.getByRole("button", {name}));

afterEach(() => {cleanup(); vi.unstubAllGlobals();});

function completarFormulario() {
  for (const [label, value] of Object.entries({
    "Título": regla.title, "Consigna": regla.prompt, "Frecuencia": regla.frequency,
    "Fecha inicial": regla.date, "Hora local": regla.time, "Zona horaria IANA": regla.zone,
  })) {
    fireEvent.change(screen.getByLabelText(label), {target: {value}});
  }
}

it("saves, edits, pauses and confirms cancellation without inventing occurrences or executing a task", async () => {
  let tareas: TareaProgramada[] = [];
  const escrituras: object[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    if (url.includes("taskId=")) return Response.json({history: []});
    if (url === ruta && init?.method === "POST") {
      const cambio = JSON.parse(String(init.body));
      escrituras.push(cambio);
      const anterior = tareas[0];
      const actual: TareaProgramada = {
        ...tarea, revision: (anterior?.revision ?? 0) + 1,
        status: cambio.action === "cancel" ? "cancelled" : cambio.action === "pause" ? "paused" : anterior?.status ?? "draft",
        title: cambio.title ?? anterior.title, prompt: cambio.prompt ?? anterior.prompt,
      };
      tareas = [actual];
      return Response.json(actual);
    }
    return abiertas(tareas);
  }));

  render(app());
  abrir();
  await screen.findByText("Todavía no hay tareas guardadas.");
  expect(screen.getByText("Las ejecuciones desatendidas están deshabilitadas.")).toBeTruthy();
  completarFormulario();
  clic("Guardar borrador");
  await screen.findByText(regla.title);
  expect(escrituras).toEqual([{projectId: "p", action: "save", ...regla, requestId: expect.stringMatching(/^[a-f0-9]{32}$/)}]);
  clic("Ver historial");
  await screen.findByText("Todavía no hay ocurrencias registradas.");

  clic("Editar");
  expect((screen.getByLabelText("Título") as HTMLInputElement).value).toBe(regla.title);
  expect((screen.getByLabelText("Consigna") as HTMLTextAreaElement).value).toBe(regla.prompt);
  fireEvent.change(screen.getByLabelText("Título"), {target: {value: "Revisar entregas semanales"}});
  clic("Guardar cambios");
  await screen.findByText("Revisar entregas semanales");
  expect(escrituras[1]).toEqual({...regla, title: "Revisar entregas semanales", projectId: "p", action: "save", id: tarea.id, revision: 1});

  clic("Pausar");
  await screen.findByText("Pausada");
  expect(escrituras[2]).toEqual({projectId: "p", action: "pause", id: tarea.id, revision: 2});
  clic("Cancelar tarea");
  expect(escrituras).toHaveLength(3);
  clic("Confirmar cancelación");
  await screen.findByText("Cancelada");
  expect(escrituras[3]).toEqual({projectId: "p", action: "cancel", id: tarea.id, revision: 3});
  expect(screen.queryByRole("button", {name: "Editar"})).toBeNull();
  await screen.findByText("Todavía no hay ocurrencias registradas.");
});

it("discards late history for other tasks and late reads for the previous project", async () => {
  let resolverHistorial!: (respuesta: Response) => void;
  const demorada = new Promise<Response>(resolve => {resolverHistorial = resolve;});
  const registro = {scheduledAt: "2027-01-08T12:30:00Z", status: "uncertain", updatedAt: "2027-01-08T12:31:00Z"};
  const fetcher = vi.fn(async (url: string, _init?: RequestInit) => {
    if (url.includes("projectId=new")) return abiertas([]);
    if (url.includes("taskId=task-a")) return demorada;
    if (url.includes("taskId=task-b")) return Response.json({history: [registro]});
    return abiertas([tarea, {...tarea, id: "task-b", title: "Segunda tarea"}]);
  });
  vi.stubGlobal("fetch", fetcher);
  const vista = render(app("old"));
  abrir();
  const primera = (await screen.findByText(regla.title)).closest("li")!;
  const segunda = screen.getByText("Segunda tarea").closest("li")!;
  fireEvent.click(within(primera).getByRole("button", {name: "Ver historial"}));
  await waitFor(() => expect(fetcher).toHaveBeenCalledWith(`${ruta}?projectId=old&taskId=task-a`, expect.anything()));
  fireEvent.click(within(segunda).getByRole("button", {name: "Ver historial"}));
  const entrada = await screen.findByText(registro.scheduledAt);
  expect(entrada.closest("li")?.textContent).toContain("Sin confirmar");
  expect(fetcher.mock.calls.find(([url]) => url.includes("taskId=task-a"))?.[1]?.signal?.aborted).toBe(true);

  vista.rerender(app("new"));
  abrir();
  await screen.findByText("Todavía no hay tareas guardadas.");
  await act(async () => resolverHistorial(Response.json({history: [{...registro, scheduledAt: "2030-01-08T12:30:00Z"}]})));
  expect(screen.queryByText(regla.title)).toBeNull();
  expect(screen.queryByText("2030-01-08T12:30:00Z")).toBeNull();
});

it("keeps a draft and its request identifier when the first save outcome is unknown", async () => {
  const escrituras: Array<{requestId: string}> = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    if (url === ruta && init?.method === "POST") {
      escrituras.push(JSON.parse(String(init.body)));
      if (escrituras.length === 1) throw new Error("Lost response");
      return Response.json(tarea);
    }
    return abiertas(escrituras.length > 1 ? [tarea] : []);
  }));
  render(app());
  abrir();
  await screen.findByText("Todavía no hay tareas guardadas.");
  completarFormulario();
  clic("Guardar borrador");
  await screen.findByText("No se pudo confirmar el cambio. Volvé a intentar.");
  expect((screen.getByLabelText("Consigna") as HTMLTextAreaElement).value).toBe(regla.prompt);
  clic("Guardar borrador");
  await screen.findByText(regla.title);
  expect(escrituras).toHaveLength(2);
  expect(escrituras[1]).toEqual(escrituras[0]);
});
