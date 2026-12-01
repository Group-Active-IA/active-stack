import { fetchAPI } from "../generic/api";

interface ListaDocumental {
  files: { path: string }[];
  truncated: boolean;
}

export interface DocumentoProyecto {
  path: string;
  markdown: string;
}

export function crearApiDocumentos(project: string, enviar: typeof fetch) {
  const route = `/api/v1/projects/${encodeURIComponent(project)}/documents`;
  async function consultar<T>(path: string, signal?: AbortSignal): Promise<T> {
    const response = await fetchAPI(path, { signal }, enviar);
    if (!response.ok) throw new Error("document request failed");
    return await response.json() as T;
  }
  return {
    listar: (signal?: AbortSignal) => consultar<ListaDocumental>(route, signal),
    leer: (path: string, signal?: AbortSignal) => consultar<DocumentoProyecto>(
      `${route}?${new URLSearchParams({ path })}`, signal,
    ),
  };
}
