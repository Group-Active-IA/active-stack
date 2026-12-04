import { fetchAPI } from "../generic/api";
import type { DecisionCambio, SolicitudCambio } from "../generic/chat/PermisoPendiente";
import type { DirectorioSesion, UnidadTrabajo } from "../screens/terminalApi";

export interface PerfilChat {chat: boolean; approvals: boolean; diff: boolean; broadPermissions?: boolean; authProvider?: string}
export interface SesionChat {
  kind: "chat";
  id: string;
  projectId: string;
  directory: string;
  agent: string;
  agentName: string;
  running: boolean;
  branch?: string;
  isolated?: boolean;
  workItem?: UnidadTrabajo;
}
export interface ComandoChat {
  id: string;
  command: string;
  directory: string;
  status: "inProgress" | "completed" | "failed" | "declined";
  output?: string;
  exitCode?: number;
  truncated?: boolean;
  reason?: string;
}

export interface EventoChat extends DecisionCambio {
  sequence: number;
  type: string;
  text?: string;
  command?: ComandoChat;
}

export interface DetallesChat {
  provider?: string;
  model?: string;
  effort?: string;
  protocol?: string;
  permissionTier?: "estricto" | "balanceado" | "bypass";
  permissionFallback?: boolean;
  broadPermissions?: boolean;
}
export interface ModeloCodex {
  id: string;
  name: string;
  description?: string;
  isDefault?: boolean;
  efforts: {id: string; description?: string}[];
  defaultEffort?: string;
}
interface Frame {
  id: string;
  events: EventoChat[];
  pending?: SolicitudCambio;
  running: boolean;
  dropped: boolean;
  busy?: boolean;
  hasMore?: boolean;
  details?: DetallesChat;
  session?: Omit<SesionChat, "kind">;
}

export class ErrorInicioChat extends Error {
  constructor(readonly razon: string) { super(razon); }
}

async function pedir<T>(route: string, init?: RequestInit): Promise<T> {
  const response = await fetchAPI("/api/v1/chat" + route, init);
  if (!response.ok) {
    if (route === "/close" && response.status === 404) return undefined as T;
    if (route === "/start") {
      const data: {code?: unknown; reason?: unknown} | null = await response.json().catch(() => null);
      const reason = data?.code === "unavailable" ? data.reason : data?.code;
      throw new ErrorInicioChat(typeof reason === "string" ? reason : response.status === 409 ? "conflict" : "agent_start");
    }
    throw new Error("Chat unavailable");
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

function enviar<T>(route: string, body: object) {
  return pedir<T>(route, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});
}

export const chatAPI = {
  modelosCodex: async (projectId: string, signal: AbortSignal) => {
    const respuesta = await pedir<{models: ModeloCodex[]}>(`/drivers?${new URLSearchParams({projectId, catalog:"codex"})}`, {signal});
    if (!Array.isArray(respuesta?.models)) throw new Error("Codex model catalog unavailable");
    return respuesta.models;
  },
  iniciar: (projectId: string, agent: string, directoryChoice: DirectorioSesion, allowShared: boolean, workItem?: UnidadTrabajo, model?: string, effort?: string) =>
    enviar<Frame>("/start", {projectId, agent, directoryChoice, allowShared, workItem, model, effort}),
  eventos: (projectId: string, id: string, after: number, signal: AbortSignal) =>
    pedir<Frame>(`/events?${new URLSearchParams({projectId, id, after: String(after)})}`, {signal}),
  enviar: (projectId: string, id: string, text: string) => enviar<void>("/send", {projectId, id, text}),
  interrumpir: (projectId: string, id: string) => enviar<void>("/interrupt", {projectId, id}),
  decidir: (projectId: string, id: string, requestId: string, decision: "allow" | "deny") =>
    enviar<void>("/decision", {projectId, id, requestId, decision}),
  cerrar: (projectId: string, id: string) => enviar<void>("/close", {projectId, id}),
};
