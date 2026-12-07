import { useEffect, useState } from "react";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import { Insignia } from "../ui";
import type { Tono } from "../ui";
import estilos from "./RielFases.module.css";

interface Fase { id: string; display?: string; required?: boolean }
interface Vista { status: string; phases?: Fase[] }

const TONO: Record<string, Tono> = { present: "ok", failed: "error", blocked: "atencion", unsupported: "atencion", in_progress: "info" };

/** Recorrido de la fundación del proyecto. Solo aparece si el proyecto usa Fundación. */
export function RielFases({ projectId, enviar = fetch }: { projectId: string; enviar?: typeof fetch }) {
  const { t } = useIdioma();
  const [vista, guardar] = useState<Vista | null>(null);

  useEffect(() => {
    const control = new AbortController();
    void (async () => {
      try {
        const r = await fetchAPI(`/api/v1/projects/${encodeURIComponent(projectId)}/foundation`, { signal: control.signal }, enviar);
        if (!r.ok) throw Error("foundation unavailable");
        const cuerpo = await r.json() as Vista;
        if (!control.signal.aborted) guardar(cuerpo);
      } catch {
        if (!control.signal.aborted) guardar(null);
      }
    })();
    return () => control.abort();
  }, [projectId, enviar]);

  if (vista?.status !== "available" || !vista.phases?.length) return null;
  return <nav aria-label={t("riel.titulo")} className={estilos.riel}>
    <ol>
      {vista.phases.map((fase, i) => {
        const clave = `fundacion.phases.${fase.id}`;
        const estado = `fundacion.display.${fase.display ?? "unknown"}`;
        return <li key={fase.id} aria-current={fase.display === "in_progress" ? "step" : undefined}>
          <a href={`#/proyectos/${encodeURIComponent(projectId)}/fundacion`}>
            <span className={estilos.numero} aria-hidden="true">{i + 1}</span>
            <span>{esClaveTexto(clave) ? t(clave) : fase.id}</span>
          </a>
          <Insignia tono={TONO[fase.display ?? ""] ?? "neutro"}>{esClaveTexto(estado) ? t(estado) : t("fundacion.states.unknown")}</Insignia>
        </li>;
      })}
    </ol>
  </nav>;
}
