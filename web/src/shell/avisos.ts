import { useEffect, useSyncExternalStore } from "react";
import { fetchAPI } from "../generic/api";

// Avisos de chats: cuando un agente termina, o se queda esperando una decisión, y
// la persona no está mirando ese chat, queda marcado como sin leer y suena.

export interface ChatObservado { id: string; running?: boolean; activity?: string; turns?: number }
export interface EstadoAvisos { sinLeer: ReadonlyMap<string, string>; actividad: ReadonlyMap<string, string> }

const CLAVE_SONIDO = "active-stack.sonido";
const previos = new Map<string, {activity?: string; turns: number}>();
const proyectos = new Set<string>();
const oyentes = new Set<() => void>();
let estado: EstadoAvisos = {sinLeer: new Map(), actividad: new Map()};
let enPantalla = "";

function publicar(sinLeer: ReadonlyMap<string, string>, actividad: ReadonlyMap<string, string>) {
  estado = {sinLeer, actividad};
  oyentes.forEach(oyente => oyente());
}

const mirando = (id: string) => id === enPantalla && document.visibilityState === "visible";

function marcarVisto(id: string) {
  if (!estado.sinLeer.has(id) || !mirando(id)) return;
  const sinLeer = new Map(estado.sinLeer);
  sinLeer.delete(id);
  publicar(sinLeer, estado.actividad);
}

/** La pantalla de sesiones dice qué chat se está mostrando; vacío si no hay ninguno. */
export function mostrarChat(id: string) {
  enPantalla = id;
  marcarVisto(id);
}

/** Compara la consulta nueva con la anterior. Devuelve true si hay algo para avisar. */
export function observar(projectId: string, chats: ChatObservado[]): boolean {
  const sinLeer = new Map(estado.sinLeer);
  const actividad = new Map(estado.actividad);
  let avisar = false;
  for (const chat of chats) {
    const antes = previos.get(chat.id);
    const turns = chat.turns ?? 0;
    previos.set(chat.id, {activity: chat.activity, turns});
    if (chat.activity) actividad.set(chat.id, chat.activity); else actividad.delete(chat.id);
    // La primera vez que se ve un chat no hay con qué comparar.
    if (!antes) continue;
    const termino = turns > antes.turns;
    const espera = chat.activity === "blocked" && antes.activity !== "blocked";
    if ((termino || espera) && !mirando(chat.id)) {
      sinLeer.set(chat.id, projectId);
      avisar = true;
    }
  }
  // Un chat cerrado no queda marcado.
  const vigentes = new Set(chats.map(chat => chat.id));
  for (const [id, proyecto] of sinLeer) if (proyecto === projectId && !vigentes.has(id)) sinLeer.delete(id);
  publicar(sinLeer, actividad);
  return avisar;
}

export const sonidoActivo = () => { try { return localStorage.getItem(CLAVE_SONIDO) !== "no"; } catch { return true; } };
export function elegirSonido(activo: boolean) {
  try { localStorage.setItem(CLAVE_SONIDO, activo ? "si" : "no"); } catch { /* sin almacenamiento: queda el valor por defecto */ }
}

/** Campana corta generada en el navegador, sin archivos de audio. */
export function sonar() {
  if (!sonidoActivo() || typeof AudioContext === "undefined") return;
  try {
    const audio = new AudioContext();
    const volumen = audio.createGain();
    volumen.connect(audio.destination);
    volumen.gain.setValueAtTime(0.15, audio.currentTime);
    volumen.gain.exponentialRampToValueAtTime(0.001, audio.currentTime + 0.9);
    for (const frecuencia of [880, 1320]) {
      const tono = audio.createOscillator();
      tono.frequency.value = frecuencia;
      tono.connect(volumen);
      tono.start();
      tono.stop(audio.currentTime + 0.9);
    }
    setTimeout(() => void audio.close(), 1200);
  } catch { /* el navegador puede negar el audio: queda la marca visual */ }
}

export function useAvisos(): EstadoAvisos {
  return useSyncExternalStore(oyente => { oyentes.add(oyente); return () => oyentes.delete(oyente); }, () => estado, () => estado);
}

/** Vigila los chats de los proyectos que se abrieron en esta pestaña, también si está en segundo plano. */
export function useVigiaChats(projectId: string | undefined, cadaMs = 4000) {
  if (projectId) proyectos.add(projectId);
  useEffect(() => {
    const control = new AbortController();
    let temporizador: ReturnType<typeof setTimeout> | undefined;
    const consultar = async () => {
      let avisar = false;
      for (const proyecto of proyectos) {
        try {
          const r = await fetchAPI(`/api/v1/sessions?projectId=${encodeURIComponent(proyecto)}&only=chats`, {signal: control.signal});
          if (!r.ok) continue;
          const cuerpo = await r.json() as {chatSessions?: ChatObservado[]};
          if (!control.signal.aborted && observar(proyecto, cuerpo.chatSessions ?? [])) avisar = true;
        } catch { /* sin dato: se intenta en la próxima vuelta */ }
      }
      if (control.signal.aborted) return;
      if (avisar) sonar();
      temporizador = setTimeout(() => void consultar(), cadaMs);
    };
    temporizador = setTimeout(() => void consultar(), cadaMs);
    const alVolver = () => marcarVisto(enPantalla);
    document.addEventListener("visibilitychange", alVolver);
    return () => { control.abort(); clearTimeout(temporizador); document.removeEventListener("visibilitychange", alVolver); };
  }, [cadaMs]);
}

/** Solo para pruebas. */
export function reiniciarAvisos() {
  previos.clear();
  proyectos.clear();
  enPantalla = "";
  publicar(new Map(), new Map());
}
