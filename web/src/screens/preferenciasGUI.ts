import { fetchAPI } from "../generic/api";

export interface PreferenciaSesion {
  agent: string;
  model: string;
}

export interface OpcionAgente {
  id: string;
  name: string;
  available: boolean;
  models: string[]; modelNames?: Record<string, string>;
}

export interface PreferenciasGUI {
  values: PreferenciaSesion;
  agents: OpcionAgente[];
}

export async function consultarPreferencias(signal?: AbortSignal, values?: PreferenciaSesion): Promise<PreferenciasGUI> {
  const respuesta = await fetchAPI("/api/v1/machine/gui-preferences", values ? {
    method: "POST", signal, headers: {"Content-Type": "application/json"},
    body: JSON.stringify({ ...values, confirmed: true }),
  } : { signal });
  if (!respuesta.ok) throw new Error("GUI preferences");
  return respuesta.json();
}

export interface ObjetivoPendiente {
  problema: string;
  agente: string;
}

function claveObjetivo(projectId: string) {
  return `active-stack.gui.intent.${projectId}`;
}

export function guardarObjetivo(projectId: string, objetivo: ObjetivoPendiente) {
  sessionStorage.setItem(claveObjetivo(projectId), JSON.stringify(objetivo));
}

export function leerObjetivo(projectId: string | null): ObjetivoPendiente | null {
  if (!projectId) return null;
  try {
    const raw = sessionStorage.getItem(claveObjetivo(projectId));
    if (!raw) return null;
    const { problema, agente } = JSON.parse(raw);
    if (typeof problema === "string" && problema.length <= 4000 && typeof agente === "string") {
      return { problema, agente };
    }
  } catch { return null; }
  return null;
}

export function borrarObjetivo(projectId: string) {
  sessionStorage.removeItem(claveObjetivo(projectId));
}
