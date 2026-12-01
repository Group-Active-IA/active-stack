import { fetchAPI } from "./api";
interface TextoLocalizado {
  es: string;
  en: string;
}

interface EntradaBase {
  id: string;
  name: string;
  description: TextoLocalizado;
  longDescription: TextoLocalizado;
}

interface Arnes extends EntradaBase {
  type: string;
  scope: string;
  allAgents: boolean;
  agents: string[];
  installModes: string[];
  dependsOn: string[];
  thirdParty: boolean;
}

interface Starter extends EntradaBase {
  harnesses: string[];
  includes: string[];
  mcpNames: string[];
}

interface Catalogo {
  schemaVersion: 1;
  harnesses: Arnes[];
  starters: Starter[];
}

export type EntradaCatalogo = (Arnes & { grupo: "arnes" })
  | (Starter & { grupo: "starter"; type: "starter" });

function objeto(valor: unknown): valor is Record<string, unknown> {
  return typeof valor === "object" && valor !== null && !Array.isArray(valor);
}

function texto(valor: unknown): valor is TextoLocalizado {
  return objeto(valor) && typeof valor.es === "string" && typeof valor.en === "string";
}

function textos(valor: unknown): valor is string[] {
  return Array.isArray(valor) && valor.every(elemento => typeof elemento === "string");
}

function entrada(valor: unknown): valor is EntradaBase & Record<string, unknown> {
  return objeto(valor) && typeof valor.id === "string" && valor.id.length > 0
    && typeof valor.name === "string" && texto(valor.description) && texto(valor.longDescription);
}

function arnes(valor: unknown): valor is Arnes {
  return entrada(valor) && typeof valor.type === "string" && typeof valor.scope === "string"
    && typeof valor.allAgents === "boolean" && typeof valor.thirdParty === "boolean"
    && textos(valor.agents) && textos(valor.installModes) && textos(valor.dependsOn);
}

function starter(valor: unknown): valor is Starter {
  return entrada(valor) && textos(valor.harnesses) && textos(valor.includes) && textos(valor.mcpNames);
}

function catalogo(valor: unknown): valor is Catalogo {
  return objeto(valor) && valor.schemaVersion === 1
    && Array.isArray(valor.harnesses) && valor.harnesses.every(arnes)
    && Array.isArray(valor.starters) && valor.starters.every(starter);
}

export async function cargarCatalogo(
  pedir: typeof fetch = fetch,
  signal?: AbortSignal,
): Promise<Catalogo> {
  const respuesta = await fetchAPI("/api/v1/catalog", { signal }, pedir);
  if (!respuesta.ok) {
    throw new Error(`HTTP ${respuesta.status}`);
  }

  const datos: unknown = await respuesta.json();
  if (!catalogo(datos)) {
    throw new Error("Contrato de catálogo inválido");
  }
  return datos;
}

export function entradasCatalogo(datos: Catalogo, tipo?: string): EntradaCatalogo[] {
  const entradas: EntradaCatalogo[] = [
    ...datos.harnesses.map(arnes => ({ ...arnes, grupo: "arnes" as const })),
    ...datos.starters.map(starter => ({ ...starter, grupo: "starter" as const, type: "starter" as const })),
  ];
  return tipo ? entradas.filter(entrada => entrada.type === tipo) : entradas;
}
