import { useEffect, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import { Insignia } from "../ui";
import estilos from "./PoliticaVisual.module.css";

interface Maqueta { change: string; decision?: string; approval?: string; verify?: string }
interface Visual { present: boolean; mode?: string; revision?: string; approval?: string; mockups: Maqueta[] }

const POLITICAS = ["system-and-mockups", "system-only", "off", "deferred"] as const;
const aprobada = (texto?: string) => texto?.toLowerCase().startsWith("approved") === true;

/** La política visual del proyecto tal como quedó registrada, y el estado de cada maqueta de cambio. Solo lectura. */
export function PoliticaVisual({ projectId, enviar = fetch }: { projectId: string; enviar?: typeof fetch }) {
  const { t } = useIdioma();
  const [datos, setDatos] = useState<Visual>();
  useEffect(() => {
    const control = new AbortController();
    void (async () => {
      try {
        const r = await fetchAPI(`/api/v1/projects/visual?${new URLSearchParams({ id: projectId })}`, { signal: control.signal }, enviar);
        if (r.ok && !control.signal.aborted) setDatos(await r.json() as Visual);
      } catch { /* sin lectura: la sección no se muestra */ }
    })();
    return () => control.abort();
  }, [projectId, enviar]);
  if (!datos?.present) return null;
  return <section className={estilos.visual} aria-labelledby="politica-visual">
    <h3 id="politica-visual">{t("visual.titulo")}</h3>
    <p className={estilos.nota}>{t("visual.explicacion")}</p>
    <div className={estilos.estado}>
      {datos.revision && <Insignia tono="neutro">{t("visual.revision", datos.revision)}</Insignia>}
      {datos.approval && <Insignia tono={aprobada(datos.approval) ? "ok" : "atencion"}>{aprobada(datos.approval) ? t("visual.aprobado") : t("visual.sinAprobar")}</Insignia>}
    </div>
    <ul className={estilos.politicas} aria-label={t("visual.politicas")}>
      {POLITICAS.map(p => <li key={p} className={datos.mode === p ? estilos.actual : undefined} aria-current={datos.mode === p ? "true" : undefined}>
        <strong>{t(`visual.${p}` as ClaveTexto)}</strong>
        <span>{t(`visual.${p}.detalle` as ClaveTexto)}</span>
        {datos.mode === p && <Insignia tono="ok">{t("visual.vigente")}</Insignia>}
      </li>)}
    </ul>
    {datos.mockups.length > 0 && <>
      <h4>{t("visual.maquetas")}</h4>
      <ul className={estilos.maquetas}>
        {datos.mockups.map(m => <li key={m.change}>
          <code>{m.change}</code>
          {m.approval ? <Insignia tono={aprobada(m.approval) ? "ok" : "atencion"}>{aprobada(m.approval) ? t("visual.aprobada") : t("visual.pendiente")}</Insignia>
            : <Insignia tono="neutro">{m.decision?.toLowerCase().startsWith("no") ? t("visual.sinMaqueta") : t("visual.pendiente")}</Insignia>}
          {m.verify && <Insignia tono="neutro">{t("visual.verificacion", m.verify)}</Insignia>}
        </li>)}
      </ul>
    </>}
  </section>;
}
