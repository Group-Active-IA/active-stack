import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { fetchAPI } from "../generic/api";
import { rutaProyecto } from "../shell/rutas";
import { Aviso, Boton, EnlaceAccion, EstadoCarga } from "../ui";
import { EntregaProyecto } from "./EntregaProyecto";
import styles from "./Trabajo.module.css";

interface Ficha {
  id: string;
  title: string;
  mode?: string;
  status?: string;
  source: "roadmap" | "clickupSnapshot";
  observedAt?: string;
  dependencies?: string[];
}

export interface TrabajoDatos {
  python: "available" | "unavailable" | "missing";
  github: "available" | "unavailable" | "missing" | "noRemote" | "linkedMetadata";
  linkedGitMetadata?: boolean;
  account?: string;
  identity?: {
    ok: boolean;
    team_mode: boolean | "missing";
    me?: string;
    suggested?: string;
    members?: { id: string; name: string }[];
    roadmap?: "available" | "unavailable";
    tracking?: "local" | "clickup";
    fichas?: Ficha[];
  };
  reviews: { title: string; number: number; url: string }[];
}

export const claveIdentidadTrabajo = (projectId: string) => `active-stack.work.identity.${projectId}`;

export function Trabajo({ projectId }: { projectId: string }) {
  const { t } = useIdioma();
  const storageKey = claveIdentidadTrabajo(projectId);
  const [confirmed, confirm] = useState(() => sessionStorage.getItem(storageKey));
  const [data, setData] = useState<TrabajoDatos>();
  const [error, setError] = useState(false);
  const [intento, setIntento] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    const params = new URLSearchParams({ id: projectId });
    if (confirmed) params.set("confirmed", confirmed);
    fetchAPI(`/api/v1/projects/work?${params}`, { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error("work");
        return response.json() as Promise<TrabajoDatos>;
      })
      .then((next) => {
        if (!controller.signal.aborted) {
          setData(next);
          setError(false);
        }
      })
      .catch(() => { if (!controller.signal.aborted) setError(true); });
    return () => controller.abort();
  }, [projectId, confirmed, intento]);

  if (error) return <><Aviso tono="error">{t("trabajo.error")}</Aviso><Boton onClick={() => {
    setError(false);
    setData(undefined);
    setIntento(anterior => anterior + 1);
  }}>{t("proyecto.reintentar")}</Boton></>;
  if (!data) return <EstadoCarga etiqueta={t("trabajo.cargando")} />;

  const identity = data.identity;
  const suggested = identity?.suggested;
  const nombre = (id: string) => identity?.members?.find((member) => member.id === id)?.name ?? id;

  return (
    <div className={styles.grid}>
      <section className={styles.panel}>
        <h2>{t("trabajo.fichas")}</h2>
        {data.python !== "available" && <p>{t(`trabajo.python.${data.python}`)}</p>}
        {identity?.ok && identity.team_mode === false && <p>{t("trabajo.solo")}</p>}
        {identity?.team_mode === "missing" && <p>{t("trabajo.equipoNoConfigurado")}</p>}
        {identity?.ok && identity.team_mode === true && (
          identity.roadmap === "unavailable" ? <p>{t("trabajo.sinRoadmap")}</p>
            : !identity.me ? <p>{t("trabajo.consulta")}</p>
              : identity.fichas?.length ? (
                <ul className={styles.lista}>
                  {identity.fichas.map((item) => (
                    <li className={styles.ficha} key={item.id}>
                      <h3>{item.id} · {item.title}</h3>
                      <p>{[item.status || t("trabajo.sinEstado"), item.mode].filter(Boolean).join(" · ")}</p>
                      {!!item.dependencies?.length && <p>{t("trabajo.dependencias")} <strong>{item.dependencies.join(", ")}</strong></p>}
                      <p className={styles.fuente}>{item.source === "clickupSnapshot" ? t("trabajo.clickup") : t("trabajo.roadmap")}{item.observedAt ? ` · ${item.observedAt}` : ""}</p>
                      <EnlaceAccion href={`#/${rutaProyecto(projectId, "sesiones")}?${new URLSearchParams({ficha: item.id})}`}
                        aria-label={`${t("trabajo.sesion")} · ${item.id}`}>{t("trabajo.sesion")}</EnlaceAccion>
                    </li>
                  ))}
                </ul>
              ) : <p>{t("trabajo.sinFichas")}</p>
        )}
        {identity && !identity.ok && identity.team_mode !== "missing" && <p>{t("trabajo.invalido")}</p>}
      </section>
      <section className={styles.panel}>
        <h2>{t("trabajo.identidad")}</h2>
        {!identity?.me && !suggested && !data.account && <p>{t("trabajo.consulta")}</p>}
        {identity?.me && <p>{nombre(identity.me)}</p>}
        {suggested && !identity?.me && (
          <>
            <p>{nombre(suggested)}</p>
            <Boton variante="primario" onClick={() => {
              sessionStorage.setItem(storageKey, suggested);
              setData(undefined);
              confirm(suggested);
            }}>{t("trabajo.confirmar")}</Boton>
          </>
        )}
        {data.account && <p>GitHub · @{data.account}</p>}

      </section>
      <EntregaProyecto projectId={projectId} fichas={identity?.team_mode === true ? identity.fichas : undefined} />
      <section className={`${styles.panel} ${styles.revisiones}`}>
        <h2>{t("trabajo.revisiones")}</h2>
        {data.linkedGitMetadata && <p>{t("trabajo.gitEnlazado")}</p>}
        {data.github === "available" ? (
          data.reviews.length ? (
            <ul className={styles.lista}>{data.reviews.map((review) => (
              <li key={review.number}><a href={review.url} target="_blank" rel="noreferrer">#{review.number} · {review.title}</a></li>
            ))}</ul>
          ) : <p>{t("trabajo.sinRevisiones")}</p>
        ) : data.github !== "linkedMetadata" && <p>{t(`trabajo.github.${data.github}`)}</p>}
      </section>
    </div>
  );
}
