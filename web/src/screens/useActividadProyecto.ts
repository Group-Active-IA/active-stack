import { useEffect, useState } from "react";
import { fetchAPI } from "../generic/api";

export interface ActividadProyecto { trabajando: number; esperando: number }

const VACIA: ActividadProyecto = { trabajando: 0, esperando: 0 };

/** Cuántos chats del proyecto trabajan y cuántos esperan una decisión de la persona. Solo lectura. */
export function resumirActividad(chats: {running?: boolean; activity?: string}[]): ActividadProyecto {
  let trabajando = 0, esperando = 0;
  for (const chat of chats) {
    if (!chat.running) continue;
    if (chat.activity === "blocked") esperando++;
    else if (chat.activity === "working") trabajando++;
  }
  return { trabajando, esperando };
}

/** Consulta cada pocos segundos mientras la pestaña está visible; sin pestaña visible no consulta. */
export function useActividadProyecto(projectId: string | undefined, cadaMs = 4000, enviar: typeof fetch = fetch): ActividadProyecto {
  const [actividad, setActividad] = useState(VACIA);

  useEffect(() => {
    if (!projectId) { setActividad(VACIA); return; }
    const control = new AbortController();
    let temporizador: ReturnType<typeof setTimeout> | undefined;
    async function consultar() {
      if (document.visibilityState === "visible") {
        try {
          const r = await fetchAPI(`/api/v1/sessions?projectId=${encodeURIComponent(projectId!)}`, { signal: control.signal }, enviar);
          if (r.ok) {
            const cuerpo = await r.json() as { chatSessions?: {running?: boolean; activity?: string}[] };
            if (!control.signal.aborted) setActividad(resumirActividad(cuerpo.chatSessions ?? []));
          }
        } catch { /* sin dato: el estado queda como estaba */ }
      }
      if (!control.signal.aborted) temporizador = setTimeout(() => void consultar(), cadaMs);
    }
    void consultar();
    return () => { control.abort(); clearTimeout(temporizador); };
  }, [projectId, cadaMs, enviar]);

  return actividad;
}
