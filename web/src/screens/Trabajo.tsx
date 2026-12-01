import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { fetchAPI } from "../generic/api";
import { Aviso } from "../ui/Aviso";
import styles from "./Trabajo.module.css";

interface Ficha {
  id: string;
  title: string;
  mode?: string;
  status?: string;
  source: "roadmap" | "clickupSnapshot";
  observedAt?: string;
}

interface TrabajoDatos {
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

const texto = {
  es: {
    gitEnlazado: "La carpeta usa metadatos de Git enlazados. La consulta de revisiones requiere un remoto en el directorio Git de la carpeta registrada.",
    abrir: "Seleccioná un proyecto para ver su trabajo.", elegir: "Ver proyectos", cargando: "Consultando trabajo",
    error: "No se pudo consultar el trabajo del proyecto.", identidad: "Identidad", fichas: "Mis fichas",
    revisiones: "Revisiones pedidas", confirmar: "Confirmar identidad en esta pestaña",
    consulta: "Sin identidad confirmada. Podés consultar las revisiones de tu cuenta de GitHub.",
    invalido: "No se pudo validar la configuración del equipo.",
    solo: "Este proyecto no está configurado en modo equipo.",
    sinFichas: "No hay fichas asignadas a tu identidad.", sinRevisiones: "No hay revisiones abiertas pedidas para esta cuenta.",
    sinRoadmap: "No se pudo leer el roadmap local del proyecto.",
    clickup: "ClickUp · última observación local", roadmap: "Roadmap local · CHANGES.md",
    python: { missing: "Se necesita Python 3.8 o superior para consultar la identidad y las fichas.",
      unavailable: "No se pudo consultar la identidad con Python.", available: "" },
    github: { missing: "Se necesita GitHub CLI (gh) para consultar la cuenta y las revisiones.",
      unavailable: "No se pudo consultar GitHub. Verificá tu sesión con gh auth status.",
      noRemote: "El proyecto no tiene un origen de GitHub disponible para consultar revisiones.", linkedMetadata: "", available: "" },
  },
  en: {
    gitEnlazado: "This folder uses linked Git metadata. Review lookup requires a remote in the registered folder’s Git directory.",
    abrir: "Select a project to see its work.", elegir: "View projects", cargando: "Loading work",
    error: "Project work could not be loaded.", identidad: "Identity", fichas: "My work items",
    revisiones: "Review requests", confirmar: "Confirm identity for this tab",
    consulta: "No identity confirmed. You can view review requests for your GitHub account.",
    invalido: "The team configuration could not be validated.", solo: "Team mode is disabled for this project.",
    sinFichas: "No work items are assigned to your identity.", sinRevisiones: "No open review requests for this account.",
    sinRoadmap: "The local project roadmap could not be loaded.",
    clickup: "ClickUp · last local observation", roadmap: "Local roadmap · CHANGES.md",
    python: { missing: "Python 3.8 or later is required to look up identity and work items.",
      unavailable: "The identity lookup with Python failed.", available: "" },
    github: { missing: "GitHub CLI (gh) is required to look up your account and reviews.",
      unavailable: "GitHub could not be reached. Check your session with gh auth status.",
      noRemote: "The project does not have a usable GitHub origin for review lookup.", linkedMetadata: "", available: "" },
  },
};

export function Trabajo({ projectId }: { projectId: string | null }) {
  const { idioma } = useIdioma();
  const t = texto[idioma];
  const storageKey = `active-stack.work.identity.${projectId}`;
  const [confirmed, confirm] = useState(() => sessionStorage.getItem(storageKey));
  const [data, setData] = useState<TrabajoDatos>();
  const [error, setError] = useState(false);

  useEffect(() => {
    if (!projectId) return;
    const controller = new AbortController();
    const params = new URLSearchParams({ id: projectId });
    if (confirmed) params.set("confirmed", confirmed);
    fetchAPI(`/api/v1/projects/work?${params}`, { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error("work");
        return response.json() as Promise<TrabajoDatos>;
      })
      .then((next) => { if (!controller.signal.aborted) setData(next); })
      .catch(() => { if (!controller.signal.aborted) setError(true); });
    return () => controller.abort();
  }, [projectId, confirmed]);

  if (!projectId) return <Aviso tono="info">{t.abrir} <a href="#/proyectos">{t.elegir}</a></Aviso>;
  if (error) return <Aviso tono="error">{t.error}</Aviso>;
  if (!data) return <p role="status">{t.cargando}</p>;

  const identity = data.identity;
  const suggested = identity?.suggested;
  const nombre = (id: string) => identity?.members?.find((member) => member.id === id)?.name ?? id;

  return (
    <div className={styles.grid}>
      <section className={styles.panel}>
        <h2>{t.fichas}</h2>
        {data.python !== "available" && <p>{t.python[data.python]}</p>}
        {identity?.ok && identity.team_mode === false && <p>{t.solo}</p>}
        {identity?.ok && identity.team_mode === true && (
          identity.roadmap === "unavailable" ? <p>{t.sinRoadmap}</p>
            : !identity.me ? <p>{t.consulta}</p>
              : identity.fichas?.length ? (
                <dl className={styles.lista}>
                  {identity.fichas.map((item) => (
                    <div className={styles.ficha} key={item.id}>
                      <dt>{item.id} · {item.title}</dt>
                      <dd className={styles.estado}>{[item.status, item.mode].filter(Boolean).join(" · ")}</dd>
                      <dd className={styles.fuente}>{item.source === "clickupSnapshot" ? t.clickup : t.roadmap}{item.observedAt ? ` · ${item.observedAt}` : ""}</dd>
                    </div>
                  ))}
                </dl>
              ) : <p>{t.sinFichas}</p>
        )}
        {identity && !identity.ok && <p>{t.invalido}</p>}
      </section>
      <section className={styles.panel}>
        <h2>{t.identidad}</h2>
        {identity?.me && <p>{nombre(identity.me)}</p>}
        {suggested && !identity?.me && (
          <>
            <p>{nombre(suggested)}</p>
            <button type="button" onClick={() => {
              sessionStorage.setItem(storageKey, suggested);
              confirm(suggested);
            }}>{t.confirmar}</button>
          </>
        )}
        {data.account && <p>GitHub · @{data.account}</p>}

      </section>
      <section className={`${styles.panel} ${styles.revisiones}`}>
        <h2>{t.revisiones}</h2>
        {data.linkedGitMetadata && <p>{t.gitEnlazado}</p>}
        {data.github === "available" ? (
          data.reviews.length ? (
            <ul className={styles.lista}>{data.reviews.map((review) => (
              <li key={review.number}><a href={review.url} target="_blank" rel="noreferrer">#{review.number} · {review.title}</a></li>
            ))}</ul>
          ) : <p>{t.sinRevisiones}</p>
        ) : data.github !== "linkedMetadata" && <p>{t.github[data.github]}</p>}
      </section>
    </div>
  );
}
