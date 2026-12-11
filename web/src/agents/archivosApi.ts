import { fetchAPI } from "../generic/api";

export interface EntradaProyecto {path: string; dir?: boolean}
export interface ArchivosProyecto {files: EntradaProyecto[]; truncated?: boolean}

/** Un nivel de la carpeta del chat («src/ag» = lo de `src/` que contiene «ag»): carpetas primero, rutas relativas, hasta 50. */
export async function listarArchivos(projectId: string, id: string, consulta: string, signal?: AbortSignal): Promise<ArchivosProyecto> {
  const response = await fetchAPI(`/api/v1/chat/files?${new URLSearchParams({projectId, id, q: consulta})}`, {signal});
  if (!response.ok) throw new Error("Files unavailable");
  const datos = await response.json() as Partial<ArchivosProyecto> | null;
  return {files: Array.isArray(datos?.files) ? datos.files.filter((f): f is EntradaProyecto => typeof f?.path === "string").map(f => ({path: f.path, dir: f.dir === true})) : [], truncated: datos?.truncated};
}
