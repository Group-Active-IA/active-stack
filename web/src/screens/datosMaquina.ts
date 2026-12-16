import { fetchAPI } from "../generic/api";
import type { Configuracion, Sesion } from "../agents/EstadosAgente";

type Agente = { id: string; name: string; installed: boolean; session: Sesion; configuration: Configuracion };
type Dependencia = { name: string; detected: boolean };
export type Backup = { id: string; createdAt: string; fileCount: number; description?: string; renameAvailable?: boolean };

export interface LecturaMaquina {
  agents: Agente[];
  dependencies: Dependencia[];
  backups: Backup[];
  backupsAvailable: boolean;
}

function objeto(x: unknown): x is Record<string, unknown> {
  return typeof x === "object" && x !== null && !Array.isArray(x);
}

function filas<T>(x: unknown, esFila: (valor: unknown) => valor is T): x is T[] {
  return Array.isArray(x) && x.every(esFila);
}

const sesiones = new Set<unknown>(["started", "not_started", "not_applicable", "unknown", "configured"]);
const configuraciones = new Set<unknown>(["managed", "unmanaged", "unknown"]);

function esAgente(x: unknown): x is Agente {
  return objeto(x) && typeof x.id === "string" && typeof x.name === "string" && typeof x.installed === "boolean"
    && sesiones.has(x.session) && configuraciones.has(x.configuration);
}

function esDependencia(x: unknown): x is Dependencia {
  return objeto(x) && typeof x.name === "string" && typeof x.detected === "boolean";
}

function esBackup(x: unknown): x is Backup {
  return objeto(x) && typeof x.id === "string" && typeof x.createdAt === "string"
    && Number.isFinite(Date.parse(x.createdAt)) && Number.isSafeInteger(x.fileCount) && Number(x.fileCount) >= 0
    && (x.description === undefined || typeof x.description === "string")
    && (x.renameAvailable === undefined || typeof x.renameAvailable === "boolean");
}

export async function cargarMaquina(fetcher: typeof fetch, signal: AbortSignal): Promise<LecturaMaquina> {
  const respuesta = await fetchAPI("/api/v1/machine", { signal }, fetcher);
  if (!respuesta.ok) throw new Error("machine unavailable");
  const datos: unknown = await respuesta.json();
  if (!objeto(datos) || datos.schemaVersion !== 1 || !filas(datos.agents, esAgente)
    || !filas(datos.dependencies, esDependencia) || !filas(datos.backups, esBackup)
    || typeof datos.backupsAvailable !== "boolean") {
    throw new Error("invalid machine snapshot");
  }
  return {
    agents: datos.agents,
    dependencies: datos.dependencies,
    backups: datos.backups,
    backupsAvailable: datos.backupsAvailable,
  };
}
