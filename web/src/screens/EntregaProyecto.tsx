import { useEffect, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { Insignia } from "../ui";
import estilos from "./EntregaProyecto.module.css";

export interface CambioOpenSpec { name: string; completedTasks: number; totalTasks: number; status: string; planningComplete: boolean }
export interface Traspaso { id: string; modified: string }
export interface EntregaDatos { openspec: "missing" | "unavailable" | "available"; changes: CambioOpenSpec[]; handoffs: Traspaso[] }
interface FichaEntrega { id: string; title: string; mode?: string }

/** Lee cómo va la entrega: cambios de OpenSpec (de la CLI) y traspasos de ODD (archivos del proyecto). */
export function useEntrega(projectId: string, activo = true, enviar: typeof fetch = fetch) {
  const [datos, setDatos] = useState<EntregaDatos>();
  useEffect(() => {
    if (!activo) return;
    const control = new AbortController();
    void (async () => {
      try {
        const r = await fetchAPI(`/api/v1/projects/delivery?${new URLSearchParams({ id: projectId })}`, { signal: control.signal }, enviar);
        if (r.ok && !control.signal.aborted) setDatos(await r.json() as EntregaDatos);
      } catch { /* sin datos: la sección dice que no se pudo leer */ }
    })();
    return () => control.abort();
  }, [projectId, activo, enviar]);
  return datos;
}

/** Pasos de OPSX de un cambio. «Verificar» no deja rastro en OpenSpec, por eso no se marca. */
function PasosCambio({ cambio }: { cambio: CambioOpenSpec }) {
  const { t } = useIdioma();
  const aplicando = cambio.planningComplete && cambio.status !== "complete";
  const listo = cambio.status === "complete";
  return <ol className={estilos.pasos} aria-label={t("entrega.pasos", cambio.name)}>
    <li className={estilos.hecho}>{t("riel.opsx.explore")}</li>
    <li className={cambio.planningComplete ? estilos.hecho : estilos.ahora}>{t("riel.opsx.propose")}</li>
    <li className={listo ? estilos.hecho : aplicando ? estilos.ahora : undefined}>
      {t("riel.opsx.apply")}{cambio.totalTasks > 0 ? ` · ${t("entrega.tareas", String(cambio.completedTasks), String(cambio.totalTasks))}` : ""}
    </li>
    <li>{t("riel.opsx.verify")}</li>
    <li className={listo ? estilos.ahora : undefined}>{t("riel.opsx.archive")}{listo ? ` · ${t("entrega.listoArchivar")}` : ""}</li>
  </ol>;
}

export function EntregaProyecto({ projectId, fichas }: { projectId: string; fichas?: FichaEntrega[] }) {
  const { t, idioma } = useIdioma();
  const datos = useEntrega(projectId);
  const traspaso = (id: string) => datos?.handoffs.find(h => h.id === id);
  return <section className={estilos.entrega} aria-labelledby="entrega-titulo">
    <h2 id="entrega-titulo">{t("entrega.titulo")}</h2>
    <p className={estilos.nota}>{t("entrega.explicacion")}</p>
    {!datos && <p>{t("trabajo.cargando")}</p>}
    {!!fichas?.length && <ul className={estilos.lista} aria-label={t("entrega.porTrabajo")}>
      {fichas.map(f => {
        const h = traspaso(f.id);
        return <li key={f.id}>
          <div className={estilos.fila}>
            <strong>{f.id} · {f.title}</strong>
            {f.mode ? <Insignia tono={f.mode === "SDD" ? "info" : "ok"}>{f.mode}</Insignia> : <Insignia tono="atencion">{t("entrega.faltaModo")}</Insignia>}
          </div>
          {!f.mode && <p className={estilos.nota}>{t("entrega.faltaModoDetalle")}</p>}
          {f.mode === "ODD" && <p className={estilos.nota}>{h
            ? t("entrega.traspaso", f.id, new Date(h.modified).toLocaleDateString(idioma))
            : t("entrega.sinTraspaso")} {t("entrega.promover")}</p>}
        </li>;
      })}
    </ul>}
    {datos?.openspec === "missing" && <p>{t("entrega.sinOpenSpec")}</p>}
    {datos?.openspec === "unavailable" && <p role="status">{t("entrega.openspecNoLee")}</p>}
    {datos?.openspec === "available" && datos.changes.length === 0 && <p>{t("entrega.sinCambios")}</p>}
    {datos?.openspec === "available" && datos.changes.length > 0 && <ul className={estilos.lista} aria-label={t("entrega.cambios")}>
      {datos.changes.map(c => <li key={c.name}>
        <div className={estilos.fila}><strong className={estilos.nombre}>{c.name}</strong><Insignia tono={c.status === "complete" ? "ok" : "info"}>SDD</Insignia></div>
        <PasosCambio cambio={c} />
      </li>)}
      <li className={estilos.nota}>{t("entrega.fuente")}</li>
    </ul>}
  </section>;
}
