import { fetchAPI } from "../generic/api";
import type { DecisionCambio, SolicitudCambio } from "../generic/chat/PermisoPendiente";
import type { SolicitudHerramienta, SolicitudPlan, SolicitudPregunta } from "../generic/chat/SolicitudesAgente";

/** Lo que el agente le pide a la persona: cambiar un archivo, responder una pregunta o usar una herramienta. */
export type SolicitudPendiente = (SolicitudCambio & {kind?: undefined}) | SolicitudPregunta | SolicitudHerramienta | SolicitudPlan;
import type { DirectorioSesion, UnidadTrabajo } from "../screens/terminalApi";

export interface PerfilChat {chat: boolean; approvals: boolean; diff: boolean; resume?: boolean; broadPermissions?: boolean; authProvider?: string; attachments?: string[]; subagents?: boolean; pdfText?: boolean; localFiles?: boolean}
export interface SesionChat {
  kind: "chat";
  id: string;
  projectId: string;
  directory: string;
  agent: string;
  agentName: string;
  running: boolean;
  /** Lo informa el servidor: trabajando, esperando una decisión de la persona o en reposo. */
  activity?: "working" | "blocked" | "idle";
  turns?: number;
  branch?: string;
  isolated?: boolean;
  workItem?: UnidadTrabajo;
  persisted?: boolean;
  agentSessionId?: string;
}
export interface EventoChat extends DecisionCambio {
  sequence: number;
  type: string;
  text?: string;
  /** Une un bloque de texto (delta y completo) o una herramienta (llamada y resultado). */
  id?: string;
  /** Comando, patrón, dirección o consulta de la herramienta. */
  detail?: string;
  /** Salida de la herramienta, acotada por el servidor. */
  output?: string;
  truncated?: boolean;
  failed?: boolean;
  commandStatus?: "completed" | "failed" | "declined";
  exitCode?: number;
  webSearch?: {sources?: {url?: string; host: string; title?: string}[]};
  /** Imágenes que devolvió la herramienta; los bytes se piden aparte con `chatAPI.media`. */
  images?: {id: string; mime: string}[];
  textArtifacts?: {name: string; text: string}[];
  artifactUnavailable?: boolean;
  /** Llamada de herramienta (subagente) que originó este evento. */
  parent?: string;
  historyImage?: boolean;
  /** `turn.failed` de Claude: cuándo termina el límite del plan, en segundos Unix. */
  resetsAt?: number;
  /** `turn.retrying`: el agente reintenta un pedido fallido. */
  retry?: {attempt: number; max: number; delayMs: number; status?: number};
}
/** Un cambio en vivo; `PREDETERMINADO` vuelve a lo que Claude usa cuando no se elige nada. */
export const PREDETERMINADO = "default";
/** Por qué falló un turno, según el agente (`reason` de `turn.failed`). */
export type MotivoFallo = "contextExceeded" | "pdfRejected" | "mediaRemoved" | "usageLimit" | "rateLimited" | "overloaded" | "other";
export interface FalloTurno {motivo: MotivoFallo; texto?: string; resetsAt?: number}
export interface DetallesChat {
  provider?: string; model?: string; effort?: string; protocol?: string;
  /** El modelo que el agente usa de verdad, también si la persona no eligió ninguno. */
  resolvedModel?: string;
  /** El modelo al que volvería con «Predeterminado», mientras hay otro elegido. */
  defaultModel?: string;
  /** El esfuerzo de la configuración de la persona (también mientras hay otro elegido), cuando la configuración lo dice. */
  defaultEffort?: string;
  /** Solo para un modelo que el agente no incluyó en su catálogo: si admite esfuerzo y con qué niveles (tabla oficial). */
  supportsEffort?: boolean; efforts?: {id: string}[];
}
/** Un modelo que informó el propio agente. `supportsEffort` y `efforts` solo si el agente los declara. */
export interface ModeloInformado {
  id: string; name: string; overflow?: boolean;
  resolved?: string; label?: string; supportsEffort?: boolean; efforts?: {id: string}[];
}
export interface ModeloCodex {
  id: string;
  name: string;
  description?: string;
  isDefault?: boolean;
  efforts: {id: string; description?: string}[];
  defaultEffort?: string;
}
/** Lo que Claude usará sin elección. `models`: por cada modelo, sus niveles (vacío si no admite esfuerzo) y el de la configuración. */
export interface PredeterminadosClaude {
  model: string; effort: string; source: string;
  models?: Record<string, {default?: string; levels: string[]}>;
  /** La clave en `models` del modelo que se usa sin elección. */
  modelId?: string;
}
export interface ReglasChat { file: string; present: boolean; bytes?: number; truncated?: boolean }

export interface CambiosChatDatos {
  available: boolean;
  truncated?: boolean;
  changes: {status: "added" | "modified" | "deleted" | "renamed" | "untracked" | "conflict"; path: string}[];
}

export type EstadoServidorMCP = "starting" | "ready" | "failed" | "authenticationRequired" | "disconnected" | "observed";
export interface InventarioMCP {
  servers: {name: string; status: EstadoServidorMCP; tools?: string[]}[];
  truncated?: boolean;
}
export interface MemoriasCodex {ready: boolean; consolidatedThreads: number}
export type CatalogoCodex = InventarioMCP | MemoriasCodex | {status: "unsupported"};
export interface VistaTraslado {
  source: string;
  targets: string[];
  files: CambiosChatDatos["changes"];
  omitted?: {path: string; reason: "nested" | "change" | "protected" | "source" | "destination"}[];
  token?: string;
  blocked?: boolean;
}

export interface RevisionChatDatos { available: boolean; truncated?: boolean; diff: string }

export interface TranscripcionResumen { id: string; modified: string; preview?: string; directory?: string; branch?: string }
export interface TranscripcionVista { id: string; messages: {role: "user" | "assistant"; text: string; historyImage?: boolean}[]; truncated?: boolean; nextCursor?: string }
export interface PaginaTranscripciones { transcripts: TranscripcionResumen[]; nextCursor?: string }
interface ConsultaTranscripciones { agent?: "codex"; cursor?: string; signal?: AbortSignal }

// "ask" y "read" son los niveles del servidor; el resto son los modos propios del agente (por ejemplo Claude).
export interface ComandoChat { trigger?: string; name: string; kind: "skill" | "command"; stack: boolean; description?: string; hint?: string }

export type NivelPermiso = string;

/** Una línea de la lista de tareas del propio agente. */
/** Un comando o subagente que el agente tiene corriendo en segundo plano. */
export interface TrabajoChat {
  id: string;
  kind: "command" | "agent" | "other";
  description?: string;
  subagent?: {
    attempt: number;
    name?: string;
    status: "pending" | "running" | "completed" | "failed" | "cancelled" | "detached" | "unavailable";
    transcript?: string[];
    openable?: boolean;
  };
}

export interface TareaChat { text: string; status: "pending" | "in_progress" | "completed"; }

export interface ObjetivoCodexEstado {
  availability: "ephemeral" | "checking" | "available" | "unsupported" | "error";
  revision: number;
  goal: {
    objective: string;
    status: "active" | "paused" | "blocked" | "usageLimited" | "budgetLimited" | "complete";
    tokenBudget: number | null;
    tokensUsed: number;
    timeUsedSeconds: number;
  } | null;
}

export type CambioObjetivoCodex = {action: "save"; objective: string; tokenBudget: number | null} |
  {action: "pause" | "resume" | "clear"};

export type ModoColaboracionCodex = "plan" | "default" | "reject";
export interface PlanCodexEstado {
  available: boolean;
  mode: Exclude<ModoColaboracionCodex, "reject">;
  revision: number;
  turnId?: string;
  status?: "running" | "completed" | "cancelled" | "failed" | "rejected";
  explanation?: string;
  proposal?: string;
  steps?: Array<{ text: string; status: "pending" | "inProgress" | "completed" }>;
}

interface Frame {
  goal?: ObjetivoCodexEstado;
  planning?: PlanCodexEstado;
  id: string;
  events: EventoChat[];
  pending?: SolicitudPendiente;
  running: boolean;
  dropped: boolean;
  busy?: boolean;
  activeTurnId?: string;
  hasMore?: boolean;
  details?: DetallesChat;
  rules?: ReglasChat;
  readOnly?: boolean;
  permissionMode?: string;
  models?: ModeloInformado[];
  todos?: TareaChat[];
  costUsd?: number;
  jobs?: TrabajoChat[];
  tokens?: {input: number; output: number; cacheWrite?: number; cacheRead?: number};
  /** Cuánto del contexto del modelo lleva usado, según el agente. */
  context?: {used: number; window: number};
  commands?: ComandoChat[];
  permissionLevels?: NivelPermiso[];
  /** La conversación queda guardada por el agente (se puede retomar) y con qué id. */
  persisted?: boolean;
  agentSessionId?: string;
  /** El chat corre los hooks del repositorio y las reglas locales. */
  hooks?: boolean;
  session?: Omit<SesionChat, "kind">;
}

export class ErrorTraslado extends Error {
  constructor(readonly recoveryDirectory?: string, readonly currentDirectory?: string) {
    super("Handoff unavailable");
  }
}

export class ErrorCambioChat extends Error {
  constructor(readonly ocupado: boolean) { super(ocupado ? "busy" : "invalid"); }
}

/** Lo que el proyecto decidió sobre hooks y reglas locales de sus chats. */
export interface AjustesProyectoChat { hooks: boolean; hooksConfirmed: boolean; available: boolean }

/** Decisiones de quien abre el chat sobre qué se guarda y qué se ejecuta. */
export interface OpcionesInicioChat { persist?: boolean; resumeId?: string; hooks?: boolean; confirmHooks?: boolean }

export class ErrorInicioChat extends Error {
  constructor(readonly razon: string) { super(razon); }
}

export class TurnoCambio extends Error {}
/** Por qué el panel no guardó un archivo subido: 413 (supera el tope, con `limit` en bytes), 409 (el chat no lee archivos) u otro. */
export class ErrorSubida extends Error {
  constructor(readonly motivo: "tooLarge" | "unsupported" | "other", readonly limite?: number) { super(motivo); }
}
/** Estado del complemento de lectura de PDF del panel; `progress` es el avance de la descarga. */
export interface EstadoComplementoPdf {state: "ready" | "downloading" | "missing" | "failed" | "unsupported"; progress?: number; reason?: string}
export class TranscripcionNoDisponible extends Error {}
export class ErrorCalendarioCodex extends Error {}

type ReglaCalendario = {frequency: string; date: string; time: string; zone: string};
export type VistaPreviaCalendario = {nextAt: null} | {nextAt: string; date: string; time: string; zone: string};
export type BorradorProgramado = Omit<ReglaCalendario, "frequency"> & {
  frequency: "once" | "daily" | "weekly";
  title: string;
  prompt: string;
};
export type TareaProgramada = BorradorProgramado & {
  id: string;
  revision: number;
  status: "draft" | "paused" | "cancelled";
};
export type OcurrenciaProgramada = {
  scheduledAt: string;
  status: "reserved" | "running" | "uncertain" | "finished" | "skipped" | "expired" | "review";
  updatedAt: string;
};
type RevisionTarea = Pick<TareaProgramada, "id" | "revision">;
type CambioTareaProgramada =
  | ({action: "save"; requestId: string} & BorradorProgramado)
  | ({action: "save"} & BorradorProgramado & RevisionTarea)
  | ({action: "pause" | "cancel"} & RevisionTarea);

export class ErrorTareaProgramada extends Error {
  constructor(readonly motivo: "invalid" | "conflict" | "unavailable") { super(motivo); }
}

export class ErrorObjetivoCodex extends Error {
  constructor(readonly code?: string) { super("Codex goal unavailable"); }
}

export class DiagnosticoGitNoDisponible extends Error {}
export class DiagnosticoGitSalidaExcedida extends Error {}
export interface ResultadoDiagnosticoGit {
  ordinary: number;
  renamed: number;
  unmerged: number;
  exitCode: number;
}

async function pedir<T>(route: string, init?: RequestInit): Promise<T> {
  const response = await fetchAPI("/api/v1/chat" + route, init);
  if (!response.ok) {
    if (route === "/handoff") {
      const body: {recoveryDirectory?: unknown; currentDirectory?: unknown} | null = await response.json().catch(() => null);
      throw new ErrorTraslado(
        typeof body?.recoveryDirectory === "string" ? body.recoveryDirectory : undefined,
        typeof body?.currentDirectory === "string" ? body.currentDirectory : undefined,
      );
    }
    if (route === "/close" && response.status === 404) return undefined as T;
    if (route === "/start") {
      const data: {code?: unknown; reason?: unknown} | null = await response.json().catch(() => null);
      const reason = data?.code === "unavailable" ? data.reason : data?.code;
      const fallback = response.status === 404 ? "not_found" : response.status === 409 ? "conflict" : "agent_start";
      throw new ErrorInicioChat(typeof reason === "string" ? reason : fallback);
    }
    if (route.startsWith("/upload?")) {
      const data: {limit?: unknown} | null = await response.json().catch(() => null);
      throw new ErrorSubida(response.status === 413 ? "tooLarge" : response.status === 409 ? "unsupported" : "other",
        typeof data?.limit === "number" ? data.limit : undefined);
    }
    if (route === "/send" && response.status === 409) {
      const result: {code?: unknown} | undefined = await response.json().catch(() => undefined);
      if (result?.code === "turn_changed") throw new TurnoCambio();
    }
    if (route.startsWith("/transcripts?") && response.status === 404) throw new TranscripcionNoDisponible();
    if (route.startsWith("/calendar-preview?") && response.status === 400) throw new ErrorCalendarioCodex();
    if (route === "/scheduled-tasks" || route.startsWith("/scheduled-tasks?")) {
      throw new ErrorTareaProgramada(response.status === 400 ? "invalid" : response.status === 409 || response.status === 404 ? "conflict" : "unavailable");
    }
    if (route === "/config") throw new ErrorCambioChat(response.status === 409);
    if (route === "/goal") {
      const result: {code?: unknown} | undefined = await response.json().catch(() => undefined);
      throw new ErrorObjetivoCodex(typeof result?.code === "string" ? result.code : undefined);
    }
    if ((route === "/git-diagnostic" || route.startsWith("/git-diagnostic?")) && response.status === 503) {
      throw new DiagnosticoGitNoDisponible();
    }
    if (route === "/git-diagnostic" && response.status === 422) throw new DiagnosticoGitSalidaExcedida();
    throw new Error("Chat unavailable");
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

function enviar<T>(route: string, body: object) {
  return pedir<T>(route, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});
}

/** Allow/deny, o permitir y recordar la regla (solo para herramientas). */
export type DecisionChat = "allow" | "deny" | "allow_session" | "allow_always";

export const chatAPI = {
  calendario(projectId: string, regla: ReglaCalendario, signal: AbortSignal) {
    const params = new URLSearchParams({projectId, ...regla});
    return pedir<VistaPreviaCalendario>(`/calendar-preview?${params}`, {signal});
  },
  async tareasProgramadas(projectId: string, signal: AbortSignal) {
    const respuesta = await pedir<{tasks: TareaProgramada[]; unattendedEnabled: false}>(
      `/scheduled-tasks?${new URLSearchParams({projectId})}`, {signal},
    );
    if (respuesta?.unattendedEnabled !== false || !Array.isArray(respuesta.tasks)) throw new ErrorTareaProgramada("unavailable");
    return respuesta.tasks;
  },
  async historialProgramado(projectId: string, taskId: string, signal: AbortSignal) {
    const respuesta = await pedir<{history: OcurrenciaProgramada[]}>(
      `/scheduled-tasks?${new URLSearchParams({projectId, taskId})}`, {signal},
    );
    if (!Array.isArray(respuesta?.history)) throw new ErrorTareaProgramada("unavailable");
    return respuesta.history;
  },
  cambiarTareaProgramada(projectId: string, cambio: CambioTareaProgramada, signal: AbortSignal) {
    return pedir<TareaProgramada>("/scheduled-tasks", {
      method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({projectId, ...cambio}), signal,
    });
  },
  modelosCodex: async (projectId: string, signal: AbortSignal) => {
    const respuesta = await pedir<{models: ModeloCodex[]}>(`/drivers?${new URLSearchParams({projectId, catalog:"codex"})}`, {signal});
    if (!Array.isArray(respuesta?.models)) throw new Error("Codex model catalog unavailable");
    return respuesta.models;
  },
  predeterminadosClaude: async (projectId: string, hooks: boolean, signal: AbortSignal) => {
    // source: de dónde sale el modelo (env, local, project, user); vacío si usa el de la cuenta.
    const respuesta = await pedir<{model?: string; effort?: string; source?: string; models?: PredeterminadosClaude["models"]; modelId?: string}>(`/drivers?${new URLSearchParams({projectId, defaults:"claude", hooks: String(hooks)})}`, {signal});
    return {model: respuesta?.model ?? "", effort: respuesta?.effort ?? "", source: respuesta?.source ?? "", models: respuesta?.models, modelId: respuesta?.modelId};
  },
  iniciar: (projectId: string, agent: string, directoryChoice: DirectorioSesion, allowShared: boolean, workItem?: UnidadTrabajo, model?: string, effort?: string, opciones?: OpcionesInicioChat) =>
    enviar<Frame>("/start", {projectId, agent, directoryChoice, allowShared, workItem, model, effort, ...opciones}),
  ajustesProyecto: (projectId: string, signal: AbortSignal) =>
    pedir<AjustesProyectoChat>(`/project?${new URLSearchParams({projectId})}`, {signal}),
  eventos: (projectId: string, id: string, after: number, signal: AbortSignal) =>
    pedir<Frame>(`/events?${new URLSearchParams({projectId, id, after: String(after)})}`, {signal}),
  inspeccionCodex: (projectId: string, id: string, kind: "mcp" | "memories", signal: AbortSignal) =>
    pedir<CatalogoCodex>(`/catalog?${new URLSearchParams({projectId, id, kind})}`, {signal}),
  prepararDiagnosticoGit: (projectId: string, id: string, signal: AbortSignal) =>
    pedir<{challenge: string}>(`/git-diagnostic?${new URLSearchParams({projectId, id})}`, {signal}),
  ejecutarDiagnosticoGit: (projectId: string, id: string, challenge: string, signal: AbortSignal) =>
    pedir<ResultadoDiagnosticoGit>("/git-diagnostic", {
      method: "POST", headers: {"Content-Type": "application/json"},
      body: JSON.stringify({projectId, id, challenge}), signal,
    }),
  /** Sube un archivo al panel (cuerpo binario, sin base64) y devuelve su id. */
  subir: (projectId: string, id: string, name: string, kind: "pdf" | "text", cuerpo: Blob) =>
    pedir<{fileId: string; name: string; bytes: number}>("/upload?" + new URLSearchParams({projectId, id, name, kind}),
      {method: "POST", headers: {"Content-Type": "application/octet-stream"}, body: cuerpo}),
  complementoPdf: (signal?: AbortSignal) => pedir<EstadoComplementoPdf>("/pdf-support", {signal}),
  instalarComplementoPdf: () => pedir<EstadoComplementoPdf>("/pdf-support", {method: "POST"}),
  enviar: (projectId: string, id: string, text: string, attachments?: {name: string; data: string}[],
    uploads?: {fileId: string; textFileId?: string; pages: number}[]) =>
    enviar<void>("/send", {projectId, id, text, attachments, uploads}),
  redirigir: (projectId: string, id: string, expectedTurnId: string, text: string, attachments?: {name: string; data: string}[]) =>
    enviar<void>("/send", {projectId, id, expectedTurnId, text, attachments}),
  interrumpir: (projectId: string, id: string) => enviar<void>("/interrupt", {projectId, id}),
  objetivo: (projectId: string, id: string, cambio: CambioObjetivoCodex) =>
    enviar<ObjetivoCodexEstado>("/goal", {projectId, id, ...cambio}),
  planificar: (projectId: string, id: string, mode: ModoColaboracionCodex) =>
    enviar<PlanCodexEstado>("/collaboration", {projectId, id, mode}),
  decidir: (projectId: string, id: string, requestId: string, decision: DecisionChat) =>
    enviar<void>("/decision", {projectId, id, requestId, decision}),
  responder: (projectId: string, id: string, requestId: string, answers: Record<string, string>) =>
    enviar<void>("/decision", {projectId, id, requestId, answers}),
  configurar: (projectId: string, id: string, cambio: {model?: string; effort?: string}) =>
    enviar<void>("/config", {projectId, id, ...cambio}),
  permisos: (projectId: string, id: string, level: NivelPermiso, confirm = false) =>
    enviar<void>("/permissions", {projectId, id, level, confirm}),
  vistaTraslado: (projectId: string, id: string, target: string, signal: AbortSignal) =>
    pedir<VistaTraslado>(`/handoff?${new URLSearchParams({projectId, id, target})}`, {signal}),
  trasladar: (projectId: string, id: string, target: string, token: string, files: string[]) =>
    enviar<Frame & {recoveryDirectory?: string}>("/handoff", {projectId, id, target, token, files}),
  cambios: (projectId: string, id: string, signal: AbortSignal) =>
    pedir<CambiosChatDatos>(`/changes?${new URLSearchParams({projectId, id})}`, {signal}),
  revision: (projectId: string, id: string, signal: AbortSignal) =>
    pedir<RevisionChatDatos>(`/review?${new URLSearchParams({projectId, id})}`, {signal}),
  instalacion: (projectId: string, id: string, signal: AbortSignal) =>
    pedir<{installed: boolean; tier?: string; pdfReader?: boolean}>(`/install?${new URLSearchParams({projectId, id})}`, {signal}),
  transcripciones: (projectId: string, {agent, cursor, query, signal}: ConsultaTranscripciones & {query?: string} = {}) => {
    const params = new URLSearchParams({projectId});
    if (agent) params.set("agent", agent);
    if (query) params.set("query", query);
    if (cursor) params.set("cursor", cursor);
    return pedir<PaginaTranscripciones>(`/transcripts?${params}`, {signal});
  },
  transcripcion: (projectId: string, id: string, {agent, cursor, signal}: ConsultaTranscripciones = {}) => {
    const params = new URLSearchParams({projectId, id});
    if (agent) params.set("agent", agent);
    if (cursor) params.set("cursor", cursor);
    return pedir<TranscripcionVista>(`/transcripts?${params}`, {signal});
  },
  detener: (projectId: string, id: string) => enviar<void>("/stop", {projectId, id}),
  cerrar: (projectId: string, id: string) => enviar<void>("/forget", {projectId, id}),
};
