import type { PerfilChat, SesionChat } from "../agents/chatApi";
import { fetchAPI } from "../generic/api";

export type ModoTrabajo = "SDD" | "ODD";
export interface UnidadTrabajo {
  id: string;
  title: string;
  mode?: ModoTrabajo;
}
export type DirectorioSesion = "current" | "isolated";
export interface TamanoTerminal {columns: number; rows: number}
export interface CarpetaTrabajo {
  directory: string;
  branch?: string;
  shared: number;
  createAllowed: boolean;
}
export class ErrorCarpetaCompartida extends Error {}
class ErrorSesionAusente extends Error {}
/** Modo ODD/SDD observado del trabajo: lo decide active-delivery, la interfaz solo lo lee. */
export interface EntregaSesion { mode?: "ODD" | "SDD"; source?: "handoff" | "ficha" | "sesion"; handoffPath?: string }
export interface SesionTerminal {
  kind?: "terminal";
  id: string;
  projectId: string;
  directory: string;
  agent: string;
  agentName: string;
  mode?: ModoTrabajo | "foundation";
  workItem?: UnidadTrabajo;
  model?: string;
  effort?: string;
  profile?: string;
  running: boolean;
  branch?: string;
  isolated?: boolean;
  archived?: boolean;
  seq?: number;
  agentSessionId?: string;
}
interface VistaTerminal {
  supported: boolean;
  defaultAgent?: string;
  defaultModel?: string;
  models?: Record<string, string[]>;
  modelNames?: Record<string, string>;
  efforts?: Record<string, string[]>;
  /** Programas que informan sus agentes, modelos y conversaciones guardadas. */
  catalogs?: string[];
  captureEnabled: boolean;
  claudeQuotaCapture?: boolean;
  programs: {id: string; name: string}[];
  sessions: SesionTerminal[];
  chatSessions?: Omit<SesionChat, "kind">[];
  workspace?: CarpetaTrabajo;
  chatDrivers?: Record<string, PerfilChat>;
  /** Nivel de permisos con que se instaló cada agente (recibo de instalación, no sus ajustes propios). */
  permissionTiers?: Record<string, "estricto" | "balanceado" | "bypass">;
}
export interface CatalogoTerminal {models: string[]; agents: string[]}
export interface ConversacionGuardada {id: string; title: string; updated: number}
interface Salida {data: string; offset: number; running: boolean; dropped: boolean}

async function pedir<T>(ruta: string, init?: RequestInit): Promise<T> {
  const respuesta = await fetchAPI(`/api/v1/sessions${ruta}`, init);
  if (!respuesta.ok) {
    if (respuesta.status === 404) throw new ErrorSesionAusente();
    if (respuesta.status === 409 && respuesta.headers.get("Content-Type")?.includes("application/json")) {
      const dato = await respuesta.json();
      if (dato.code === "shared_directory") throw new ErrorCarpetaCompartida();
    }
    throw Error("Terminal no disponible");
  }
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
  abrir: (projectId: string, agent: string, workItem: UnidadTrabajo | undefined, size: TamanoTerminal,
    {directoryChoice, allowShared, model, effort, shareClaudeQuota, profile, conversation}: {
      directoryChoice?: DirectorioSesion; allowShared?: boolean; model?: string; effort?: string; shareClaudeQuota?: true;
      profile?: string; conversation?: string;
    }) => enviar<SesionTerminal>("", {projectId, agent, workItem, model, effort, directoryChoice, allowShared, ...size, shareClaudeQuota, profile, conversation}),
  catalogo: (projectId: string, agent: string, signal: AbortSignal) =>
    pedir<CatalogoTerminal>(`/catalog?${new URLSearchParams({projectId,agent})}`, {signal}),
  conversaciones: (projectId: string, agent: string, signal: AbortSignal) =>
    pedir<{conversations: ConversacionGuardada[]; truncated: boolean}>(`/conversations?${new URLSearchParams({projectId,agent})}`, {signal}),
  salida: (projectId: string, id: string, offset: number, signal: AbortSignal) =>
    pedir<Salida>(`/output?${new URLSearchParams({projectId,id,offset:String(offset)})}`, {signal}),
  escribir: (id: string, data: string, signal: AbortSignal) => enviar<void>("/input", {id,data}, signal),
  ajustar: (id: string, columns: number, rows: number, signal: AbortSignal) =>
    enviar<void>("/size", {id,columns,rows}, signal),
  guardar: (projectId: string, enabled: boolean) => enviar<void>("/content", {projectId,enabled}),
  borrar: (projectId: string) => enviar<void>("/erase", {projectId}),
  entrega: (projectId: string, id: string, signal: AbortSignal) =>
    pedir<EntregaSesion>(`/delivery?${new URLSearchParams({projectId,id})}`, {signal}),
  vincular: (projectId: string, id: string, workItem: UnidadTrabajo) => enviar<void>("/link", {projectId, id, workItem}),
  reanudar: (projectId: string, id: string, size: Partial<TamanoTerminal>, cambio?: {model?: string; effort?: string}) =>
    enviar<SesionTerminal>("/resume", {projectId, id, ...size, ...cambio}),
  detener: (projectId: string, id: string) => enviar<void>("/stop", {projectId,id}),
  cerrar: (projectId: string, id: string) => enviar<void>("/forget", {projectId,id}).catch(error => {
    if (!(error instanceof ErrorSesionAusente)) throw error;
  }),
};
