import { useEffect, useState, type Ref } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { Aviso, EstadoCarga } from "../ui";
import estilos from "./Proyecto.module.css";

type Localizado = {es: string; en: string};
type EstadoFundacion = "available" | "unsupported" | "unavailable";
interface Arnés {
  id: string;
  name: string;
  description: Localizado;
  longDescription: Localizado;
  source: "project" | "machine";
}
interface ProyectoResumen {
  schemaVersion: 1;
  name: string;
  git: {available: boolean; branch?: string; detached: boolean; worktrees: number | null; linkedMetadata?: boolean};
  foundation: {status: EstadoFundacion; version?: number; step?: string; phases: {id: string; status: string}[]};
  files: {roadmap: boolean; openSpec: boolean; memory: boolean; handoffs: boolean; design: boolean};
  harnesses: {own: Arnés[]; inherited: Arnés[]; inheritedAvailable: boolean};
}

const texto = {
  es: {
    resumen: "Resumen", arneses: "Arneses", seleccion: "Elegí un proyecto registrado para continuar.", proyectos: "Ver proyectos",
    cargar: "Cargando proyecto", error: "No se pudo leer el proyecto.", repositorio: "Repositorio", rama: "Rama actual",
    worktrees: "Worktrees", detached: "HEAD separado", disponible: "Detectado", noDisponible: "No disponible",
    gitEnlazado: "La carpeta usa metadatos de Git enlazados. La rama y el conteo sólo están disponibles con metadatos en la carpeta registrada.",
    fundacion: "Fundación", etapa: "Etapa registrada", incompatible: "Versión de fundación no soportada",
    carpeta: "Estado en la carpeta", memoria: "Memoria", handoffs: "Fichas de entrega", diseno: "Sistema de diseño",
    propios: "Propios del proyecto", heredados: "Heredados de la máquina", ausencia: "Sin arneses detectados.",
    fuente: "Según el registro de instalación de Active Stack.", descripcion: "Descripción",
    fases: { discovery: "Discovery", kb: "Base de conocimiento", "visual-design": "Diseño visual", roadmap: "Roadmap",
      "task-management": "Gestión de tareas", "team-mode": "Modo de equipo", "memory-policy": "Política de memoria", agents: "Agentes", done: "Completada" },
    estados: {done: "Completada", reused: "Reutilizada", in_progress: "En curso", pending: "Pendiente",
      skipped: "Omitida", deferred: "Diferida", failed: "Falló", unknown: "No disponible"},
  },
  en: {
    resumen: "Summary", arneses: "Harnesses", seleccion: "Choose a registered project to continue.", proyectos: "View projects",
    cargar: "Loading project", error: "The project could not be read.", repositorio: "Repository", rama: "Current branch",
    worktrees: "Worktrees", detached: "Detached HEAD", disponible: "Detected", noDisponible: "Unavailable",
    gitEnlazado: "This folder uses linked Git metadata. The branch and count require metadata in the registered folder.",
    fundacion: "Foundation", etapa: "Recorded phase", incompatible: "Unsupported foundation version",
    carpeta: "Folder status", memoria: "Memory", handoffs: "Handoffs", diseno: "Design system",
    propios: "In this project", heredados: "Inherited from this machine", ausencia: "No harnesses detected.",
    fuente: "Based on the Active Stack installation record.", descripcion: "Description",
    fases: { discovery: "Discovery", kb: "Knowledge base", "visual-design": "Visual design", roadmap: "Roadmap",
      "task-management": "Task management", "team-mode": "Team mode", "memory-policy": "Memory policy", agents: "Agents", done: "Complete" },
    estados: {done: "Done", reused: "Reused", in_progress: "In progress", pending: "Pending",
      skipped: "Skipped", deferred: "Deferred", failed: "Failed", unknown: "Unavailable"},
  },
} as const;

type Vista = "resumen" | "arneses";
type Estado = {tipo: "cargando" | "error"} | {tipo: "listo"; datos: ProyectoResumen};

function detalle(entrada: Localizado, idioma: "es" | "en") {
  return entrada[idioma] || entrada.en || entrada.es;
}

function ListaArneses({ entradas }: { entradas: Arnés[] }) {
  const { idioma } = useIdioma();
  const t = texto[idioma];
  if (!entradas.length) return <p>{t.ausencia}</p>;
  return <div className={estilos.tarjetas}>{entradas.map(entrada => {
    const largo = detalle(entrada.longDescription, idioma);
    return <article className={estilos.panel} key={entrada.id}>
      <h3>{entrada.name || entrada.id}</h3>
      <p>{detalle(entrada.description, idioma)}</p>
      {largo && <details><summary>{t.descripcion}</summary><p>{largo}</p></details>}
    </article>;
  })}</div>;
}

function Resumen({ datos }: { datos: ProyectoResumen }) {
  const { idioma } = useIdioma();
  const t = texto[idioma];
  const { git, foundation, files } = datos;
  function fase(id: string) { return t.fases[id as keyof typeof t.fases] ?? id; }
  return <div className={estilos.resumen}>
    <section className={estilos.panel}><h2>{t.repositorio}</h2>
      {git.linkedMetadata && <Aviso tono="info">{t.gitEnlazado}</Aviso>}
      <dl><div><dt>{t.rama}</dt><dd>{git.available ? git.detached ? t.detached : git.branch : t.noDisponible}</dd></div>
        <div><dt>{t.worktrees}</dt><dd>{git.worktrees ?? t.noDisponible}</dd></div></dl>
    </section>
    <section className={estilos.panel}><h2>{t.fundacion}</h2>
      {foundation.status === "unsupported" ? <Aviso tono="atencion">{t.incompatible}</Aviso>
        : foundation.status === "unavailable" ? <p>{t.noDisponible}</p>
        : foundation.phases.length ? <dl>{foundation.phases.map(p => (
          <div key={p.id}><dt>{fase(p.id)}</dt><dd>{t.estados[p.status as keyof typeof t.estados] ?? t.noDisponible}</dd></div>
        ))}</dl> : <dl><div><dt>{t.etapa}</dt><dd>{foundation.step ? fase(foundation.step) : t.noDisponible}</dd></div></dl>}
    </section>
    <section className={`${estilos.panel} ${estilos.carpeta}`}><h2>{t.carpeta}</h2>
      <dl>
        {[
          ["Roadmap", files.roadmap ? "CHANGES.md" : t.noDisponible],
          ["OpenSpec", files.openSpec ? t.disponible : t.noDisponible],
          [t.memoria, files.memory ? t.disponible : t.noDisponible],
          [t.handoffs, files.handoffs ? t.disponible : t.noDisponible],
          [t.diseno, files.design ? t.disponible : t.noDisponible],
        ].map(([etiqueta, estado]) => <div key={etiqueta}><dt>{etiqueta}</dt><dd>{estado}</dd></div>)}
      </dl>
    </section>
  </div>;
}

export function VistaProyecto({ id, vista, titulo }: { id: string | null; vista: Vista; titulo?: Ref<HTMLHeadingElement> }) {
  const { idioma } = useIdioma();
  const t = texto[idioma];
  const [lectura, setLectura] = useState<Estado>({tipo: "cargando"});

  useEffect(() => {
    if (!id) return;
    const control = new AbortController();
    void (async () => {
      try {
        const params = new URLSearchParams({id});
        const response = await fetchAPI(`/api/v1/projects/summary?${params}`, {signal: control.signal});
        if (!response.ok) throw Error("Proyecto no disponible");
        const datos = await response.json() as ProyectoResumen;
        if (datos.schemaVersion !== 1 || typeof datos.name !== "string" || !Array.isArray(datos.foundation?.phases)
          || !Array.isArray(datos.harnesses?.own) || !Array.isArray(datos.harnesses?.inherited)) throw Error("Respuesta inválida");
        if (!control.signal.aborted) setLectura({tipo: "listo", datos});
      } catch {
        if (!control.signal.aborted) setLectura({tipo: "error"});
      }
    })();
    return () => control.abort();
  }, [id]);

  const datos = lectura.tipo === "listo" ? lectura.datos : null;
  return <>
    <h1 ref={titulo} tabIndex={-1}>{datos?.name ?? t[vista]}</h1>
    {!id ? <><Aviso tono="info">{t.seleccion}</Aviso><a href="#/proyectos">{t.proyectos}</a></>
      : lectura.tipo === "cargando" ? <EstadoCarga etiqueta={t.cargar} />
      : !datos ? <><Aviso tono="error">{t.error}</Aviso><a href="#/proyectos">{t.proyectos}</a></>
      : <>
        <div className={estilos.secciones} role="group" aria-label={t.proyectos}>
          <a href="#/resumen" aria-current={vista === "resumen" ? "page" : undefined}>{t.resumen}</a>
          <a href="#/arneses" aria-current={vista === "arneses" ? "page" : undefined}>{t.arneses}</a>
        </div>
        {vista === "resumen" ? <Resumen datos={datos} /> :
          <div className={estilos.arneses}>
            <section><h2>{t.propios}</h2><ListaArneses entradas={datos.harnesses.own} /></section>
            <section><h2>{t.heredados}</h2>
              {datos.harnesses.inheritedAvailable ? <><p>{t.fuente}</p><ListaArneses entradas={datos.harnesses.inherited} /></>
                : <p>{t.noDisponible}</p>}
            </section>
          </div>}
      </>}
  </>;
}
