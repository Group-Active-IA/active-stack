import { fetchAPI } from "../generic/api";

export type ModoTrabajo = "SDD" | "ODD";
export interface SesionTerminal {
  id: string;
  projectId: string;
  directory: string;
  agent: string;
  agentName: string;
  mode: ModoTrabajo | "foundation";
  running: boolean;
  archived?: boolean;
}
interface VistaTerminal {
  supported: boolean;
  captureEnabled: boolean;
  programs: {id: string; name: string}[];
  sessions: SesionTerminal[];
}
interface Salida {data: string; offset: number; running: boolean; dropped: boolean}

async function pedir<T>(ruta: string, init?: RequestInit): Promise<T> {
  const respuesta = await fetchAPI(`/api/v1/sessions${ruta}`, init);
  if (!respuesta.ok) throw Error("Terminal no disponible");
  if (respuesta.status === 204) return undefined as T;
  return await respuesta.json() as T;
}

function enviar<T>(ruta: string, cuerpo: object, signal?: AbortSignal) {
  return pedir<T>(ruta, {
    method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(cuerpo), signal,
  });
}

export const terminalAPI = {
  listar: (projectId: string, signal: AbortSignal) =>
    pedir<VistaTerminal>(`?${new URLSearchParams({projectId})}`, {signal}),
  abrir: (projectId: string, agent: string, mode: ModoTrabajo) =>
    enviar<SesionTerminal>("", {projectId, agent, mode}),
  salida: (projectId: string, id: string, offset: number, signal: AbortSignal) =>
    pedir<Salida>(`/output?${new URLSearchParams({projectId,id,offset:String(offset)})}`, {signal}),
  escribir: (id: string, data: string, signal: AbortSignal) => enviar<void>("/input", {id,data}, signal),
  ajustar: (id: string, columns: number, rows: number, signal: AbortSignal) =>
    enviar<void>("/size", {id,columns,rows}, signal),
  guardar: (projectId: string, enabled: boolean) => enviar<void>("/content", {projectId,enabled}),
  borrar: (projectId: string) => enviar<void>("/erase", {projectId}),
  cerrar: (id: string) => enviar<void>("/close", {id}),
};
