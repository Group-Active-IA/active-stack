import { fetchAPI } from "../generic/api";

export interface Proyecto {
  id: string;
  name: string;
  path: string;
}

export interface Directorio {
  path: string;
  display: string;
  children: string[];
}

type EstadoComprobacionProyecto = "present" | "missing" | "unreadable";

export interface GitProyecto {
  status?: EstadoComprobacionProyecto;
  available: boolean;
  branch?: string;
  detached: boolean;
  worktrees: number | null;
  linkedMetadata?: boolean;
}

export interface ComprobacionProyecto {
  id: "git" | "foundation" | "roadmap" | "design" | "openSpec" | "agentRules";
  status: EstadoComprobacionProyecto;
  source: string;
}

export interface InspeccionProyecto {
  git: boolean;
  openSpec: boolean;
  foundation: boolean;
  checks: ComprobacionProyecto[];
  gitInfo: GitProyecto;
}

interface SesionTablero {
  id: string;
  agent: string;
  agentName: string;
  kind: "terminal" | "chat";
  needsReview: boolean;
}

export interface ProyectoTablero extends Proyecto {
  available: boolean;
  git: GitProyecto;
  foundation: {
    status: "available" | "missing" | "unavailable" | "unsupported";
    step?: string;
    complete: boolean;
  };
  team: boolean;
  sessions: SesionTablero[];
}

export interface TableroProyectos {
  projects: ProyectoTablero[];
  installedAgents: number;
}

export type OrigenProyecto = "open" | "create" | "clone";

export class ProyectoError extends Error {
  constructor(public readonly codigo: string, public readonly status: number) {
    super(codigo);
  }
}

export interface AltaProyecto {
  action: OrigenProyecto;
  path: string;
  name?: string;
  url?: string;
  confirmed?: boolean;
}

export function crearApiProyectos(enviar: typeof fetch = fetch) {
  async function consultar<T>(recurso: string, init?: RequestInit): Promise<T> {
    const respuesta = await fetchAPI(`/api/v1/projects${recurso}`, init, enviar);
    if (!respuesta.ok) {
      const cuerpo: { error?: string } = await respuesta.json().catch(() => ({}));
      throw new ProyectoError(cuerpo.error ?? "registry", respuesta.status);
    }
    return await respuesta.json() as T;
  }
  return {
    listar: (signal?: AbortSignal) => consultar<Proyecto[]>("", { signal }),
    tablero: (signal?: AbortSignal) => consultar<TableroProyectos>("/dashboard", { signal }),
    obtener: async (id: string, signal?: AbortSignal) => {
      const proyecto = await consultar<Proyecto>("/" + encodeURIComponent(id), { signal });
      if (proyecto?.id !== id || typeof proyecto.name !== "string" || typeof proyecto.path !== "string") {
        throw new Error("Proyecto no válido");
      }
      return proyecto;
    },
    directorio: (path: string) => consultar<Directorio>(`/directories?${new URLSearchParams({ path })}`),
    inspeccionar: (path: string) => consultar<InspeccionProyecto>(`/inspect?${new URLSearchParams({ path })}`),
    agregar: (proyecto: AltaProyecto) => consultar<Proyecto>("", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(proyecto),
    }),
  };
}
