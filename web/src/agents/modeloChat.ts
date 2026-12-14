import type { DetallesChat, ModeloInformado } from "./chatApi";

/** «claude-opus-5-5» → «Opus 5.5»; sin fecha ni «[1m]». Solo para ids con esa forma. */
export function etiquetaDeId(id: string): string {
  const m = /^claude-([a-z]+)-(\d+)(?:-(\d{1,2}))?(?:-\d{8})?(?:\[1m\])?$/.exec(id);
  if (!m) return id;
  const familia = m[1]!.charAt(0).toUpperCase() + m[1]!.slice(1);
  return `${familia} ${m[2]}${m[3] ? `.${m[3]}` : ""}`;
}

/** Nombre para mostrar de un modelo: el que informó el agente o, si no hay, «Opus 5.5» para un id y «Haiku» para un alias. */
export function nombreDeModelo(id: string, nombres?: Record<string, string>): string {
  const informado = nombres?.[id];
  if (informado) return informado;
  const etiqueta = etiquetaDeId(id);
  if (etiqueta !== id) return etiqueta;
  const m = /^([a-z]+)(\[1m\])?$/.exec(id);
  return m ? `${m[1]!.charAt(0).toUpperCase()}${m[1]!.slice(1)}${m[2] ? " 1M" : ""}` : id;
}

/** El modelo de la lista del agente que el chat usa ahora: el elegido o, si no hay elección, el que Claude resolvió. */
export function modeloEnUso(modelos: ModeloInformado[] | undefined, detalles?: DetallesChat): ModeloInformado | undefined {
  if (!modelos) return undefined;
  if (detalles?.model) return modelos.find(m => m.id === detalles.model);
  const real = detalles?.resolvedModel;
  return real ? modelos.find(m => m.resolved === real) : undefined;
}

/** Nombre corto con versión del modelo en uso, con lo que el agente informó; vacío si no informó ninguno. */
export function nombreModeloEnUso(modelos: ModeloInformado[] | undefined, detalles?: DetallesChat): string | undefined {
  const encontrado = modeloEnUso(modelos, detalles);
  if (encontrado) return encontrado.label || (detalles?.model ? encontrado.name : etiquetaDeId(detalles?.resolvedModel ?? encontrado.resolved ?? encontrado.name));
  if (detalles?.model) return nombreDeModelo(detalles.model);
  return detalles?.resolvedModel ? etiquetaDeId(detalles.resolvedModel) : undefined;
}
