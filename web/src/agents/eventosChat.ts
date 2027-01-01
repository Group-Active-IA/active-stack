import type { EventoChat } from "./chatApi";

const MAX_EVENTOS = 1024;
const MAX_SALIDAS = 256;

/** Tipos que se muestran en la conversación; el resto solo mueve el estado. */
export const TIPOS_VISIBLES = ["user.message", "assistant.completed", "assistant.delta", "tool.used", "thinking", "history.compacted", "edit.declined"];

/**
 * Suma eventos nuevos a la conversación. Un `assistant.delta` trae el texto del bloque hasta ese
 * momento, así que reemplaza al anterior con el mismo id; el `assistant.completed` del bloque
 * reemplaza a su delta en el mismo lugar, sin duplicar el texto.
 */
export function aplicarEventos(anteriores: EventoChat[], nuevos: EventoChat[]): EventoChat[] {
  const lista = [...anteriores];
  for (const evento of nuevos) {
    if (!TIPOS_VISIBLES.includes(evento.type)) continue;
    if (evento.type === "thinking" && !evento.text) continue;
    if ((evento.type === "assistant.delta" || evento.type === "assistant.completed") && evento.id) {
      const lugar = lista.findIndex(e => e.id === evento.id && (e.type === "assistant.delta" || e.type === "assistant.completed"));
      if (lugar >= 0) {
        // Un delta tardío nunca pisa al texto ya completo.
        if (!(lista[lugar]!.type === "assistant.completed" && evento.type === "assistant.delta")) lista[lugar] = evento;
        continue;
      }
    }
    lista.push(evento);
  }
  // Refleja la ventana acotada del servidor en vez de acumular una transcripción sin límite.
  return lista.slice(-MAX_EVENTOS);
}

/** Guarda la salida de cada herramienta por id, para mostrarla junto a su llamada. */
export function aplicarSalidas(anteriores: Record<string, EventoChat>, nuevos: EventoChat[]): Record<string, EventoChat> {
  const resultados = nuevos.filter(e => e.type === "tool.result" && e.id);
  if (!resultados.length) return anteriores;
  const siguiente = {...anteriores};
  for (const e of resultados) siguiente[e.id!] = e;
  const ids = Object.keys(siguiente);
  for (const id of ids.slice(0, Math.max(0, ids.length - MAX_SALIDAS))) delete siguiente[id];
  return siguiente;
}
