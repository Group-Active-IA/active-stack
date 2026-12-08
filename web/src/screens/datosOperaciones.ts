import { fetchAPI } from "../generic/api";

export type AgenteOperacion = {
  id: string;
  name: string;
  configured: boolean;
  permissionTiers: boolean;
  components: { id: string; name: string }[];
};

export const operaciones = ["install", "reinstall", "uninstall", "permissions", "backup", "restore", "rename", "skills"] as const;
export type Operacion = (typeof operaciones)[number];
export const niveles = ["estricto", "balanceado", "bypass"] as const;
export type Nivel = (typeof niveles)[number];

export type Plan = {
  id: string;
  steps: { stage: string; id: string }[];
  targets: string[];
  expiresAt?: string;
  previousName?: string;
  name?: string;
  mode?: string;
  custom?: string[];
  tier?: Nivel;
  restoreTargets?: { path: string; action: "replace" | "remove" }[];
};

const estados = ["applied", "degraded", "dependencies", "stale", "failed", "indeterminate"] as const;
export type Resultado = {
  status: (typeof estados)[number];
  rollback?: "restored" | "failed";
  backupId?: string;
  recoveryId?: string;
};

const ruta = "/api/v1/machine/operations";

function objeto(valor: unknown): valor is Record<string, unknown> {
  return typeof valor === "object" && valor !== null;
}

function esOpcion(valor: unknown): valor is { id: string; name: string } {
  return objeto(valor) && typeof valor.id === "string" && typeof valor.name === "string";
}

function esAgente(valor: unknown): valor is AgenteOperacion {
  return esOpcion(valor) && "configured" in valor && typeof valor.configured === "boolean"
    && "permissionTiers" in valor && typeof valor.permissionTiers === "boolean"
    && "components" in valor && Array.isArray(valor.components) && valor.components.every(esOpcion);
}

export async function cargarOpciones(idioma: string, signal: AbortSignal): Promise<AgenteOperacion[]> {
  const respuesta = await fetchAPI(`${ruta}?lang=${encodeURIComponent(idioma)}`, { signal });
  if (!respuesta.ok) throw new Error("Missing machine operation options");
  const datos: unknown = await respuesta.json();
  if (!objeto(datos) || !Array.isArray(datos.agents) || !datos.agents.every(esAgente)) {
    throw new Error("Invalid machine operation options");
  }
  return datos.agents;
}

export function enviarOperacion(paso: "preview" | "apply" | "cancel", datos: object): Promise<Response> {
  return fetchAPI(`${ruta}/${paso}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(datos),
  });
}

export function consultarResultado(id: string, signal: AbortSignal): Promise<Response> {
  return fetchAPI(`${ruta}/result?id=${encodeURIComponent(id)}`, { signal });
}

export async function leerResultado(respuesta: Response): Promise<Resultado> {
  const resultado = await respuesta.json() as Resultado;
  if (!estados.includes(resultado.status)) throw new Error("Unknown operation outcome");
  return resultado;
}
