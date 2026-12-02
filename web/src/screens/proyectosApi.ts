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

export interface InspeccionProyecto {
  git: boolean;
  openSpec: boolean;
  foundation: boolean;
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
