import { useEffect, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { rutaProyecto } from "../shell/rutas";
import { Aviso, Boton, EnlaceAccion, EstadoCarga } from "../ui";
import estilos from "./Proyecto.module.css";

type Localizado = {es: string; en: string};
type EstadoLectura = "present" | "missing" | "unreadable";
type EstadoFundacion = "available" | "unsupported" | "unavailable" | "missing";
interface Arnés {
  id: string;
  name: string;
  description: Localizado;
  longDescription: Localizado;
  source: "project" | "machine";
  installedVersion?: string;
}
interface ProyectoResumen {
  schemaVersion: 1;
  name: string;
  git: {available: boolean; branch?: string; detached: boolean; worktrees: number | null; linkedMetadata?: boolean; status?: EstadoLectura};
  foundation: {status: EstadoFundacion; version?: number; step?: string; phases: {id: string; status: string}[]};
  files: {roadmap: boolean; openSpec: boolean; memory: boolean; handoffs: boolean; design: boolean};
  fileStates?: Record<keyof ProyectoResumen["files"], EstadoLectura>;
  harnesses: {own: Arnés[]; inherited: Arnés[]; inheritedAvailable: boolean};
}

const texto = {
  es: {
    proyectos: "Ver proyectos",
    cargar: "Cargando proyecto", error: "No se pudo leer el proyecto.", repositorio: "Repositorio", rama: "Rama actual",
    worktrees: "Worktrees", detached: "HEAD separado", disponible: "Detectado", noDisponible: "No disponible",
    sinGit: "Sin repositorio Git", sinFundacion: "Sin estado de fundación", sinArchivo: "No encontrado", falloLectura: "No se pudo leer",
    falloGit: "No se pudieron leer los metadatos de Git",
    recargar: "Volver a leer", irFundacion: "Ir a Fundación", irSesiones: "Ir a Sesiones", sesiones: "Sesiones",
    sesionesAyuda: "Abrí o retomá una sesión de este proyecto.",
    gitEnlazado: "La carpeta usa metadatos de Git enlazados. La rama y el conteo sólo están disponibles con metadatos en la carpeta registrada.",
    fundacion: "Fundación", etapa: "Etapa registrada", incompatible: "Versión de fundación no soportada",
    carpeta: "Estado en la carpeta", memoria: "Memoria", handoffs: "Fichas de entrega", diseno: "Sistema de diseño",
    propios: "Propios del proyecto", heredados: "Heredados de la máquina", ausencia: "Sin arneses detectados.",
    fuente: "Según el registro de instalación de Active Stack.", descripcion: "Descripción",
    version: "Versión instalada", sinVersion: "Sin versión registrada", catalogo: "Ver catálogo de la máquina",
    fases: { discovery: "Discovery", kb: "Base de conocimiento", "visual-design": "Diseño visual", roadmap: "Roadmap",
      "task-management": "Gestión de tareas", "team-mode": "Modo de equipo", "memory-policy": "Política de memoria", agents: "Agentes", done: "Completada" },
    estados: {done: "Completada", reused: "Reutilizada", in_progress: "En curso", pending: "Pendiente",
      skipped: "Omitida", deferred: "Diferida", failed: "Falló", unknown: "No disponible"},
  },
  en: {
    proyectos: "View projects",
    cargar: "Loading project", error: "The project could not be read.", repositorio: "Repository", rama: "Current branch",
    worktrees: "Worktrees", detached: "Detached HEAD", disponible: "Detected", noDisponible: "Unavailable",
    sinGit: "No Git repository", sinFundacion: "No foundation state", sinArchivo: "Not found", falloLectura: "Could not read",
    falloGit: "Git metadata could not be read",
    recargar: "Reload status", irFundacion: "Go to Foundation", irSesiones: "Go to Sessions", sesiones: "Sessions",
    sesionesAyuda: "Open or resume a session in this project.",
    gitEnlazado: "This folder uses linked Git metadata. The branch and count require metadata in the registered folder.",
    fundacion: "Foundation", etapa: "Recorded phase", incompatible: "Unsupported foundation version",
    carpeta: "Folder status", memoria: "Memory", handoffs: "Handoffs", diseno: "Design system",
    propios: "In this project", heredados: "Inherited from this machine", ausencia: "No harnesses detected.",
    fuente: "Based on the Active Stack installation record.", descripcion: "Description",
    version: "Installed version", sinVersion: "No version recorded", catalogo: "View machine catalog",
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
      <dl><div><dt>{t.version}</dt><dd>{entrada.installedVersion ? <code>{entrada.installedVersion}</code> : t.sinVersion}</dd></div></dl>
      <p>{detalle(entrada.description, idioma)}</p>
      {largo && <details><summary>{t.descripcion}</summary><p>{largo}</p></details>}
    </article>;
  })}</div>;
}

function Resumen({ id, datos }: { id: string; datos: ProyectoResumen }) {
  const { idioma } = useIdioma();
  const t = texto[idioma];
  const { git, foundation, files } = datos;
  const rama = git.detached ? t.detached : git.branch;
  const estadoGit = git.status === "unreadable" ? t.falloGit : git.linkedMetadata ? t.noDisponible : t.sinGit;
  function fase(id: string) { return t.fases[id as keyof typeof t.fases] ?? id; }
  function estadoArchivo(clave: keyof typeof files, fuente: string = t.disponible) {
    const estado = datos.fileStates?.[clave] ?? (files[clave] ? "present" : "missing");
    if (estado === "unreadable") return t.falloLectura;
    return estado === "present" ? fuente : t.sinArchivo;
  }
  return <div className={estilos.resumen}>
    <section className={estilos.panel}><h2>{t.repositorio}</h2>
      {git.linkedMetadata && <Aviso tono="info">{t.gitEnlazado}</Aviso>}
      <dl><div><dt>{t.rama}</dt><dd>{git.available ? rama ?? t.noDisponible : estadoGit}</dd></div>
        <div><dt>{t.worktrees}</dt><dd>{git.worktrees ?? t.noDisponible}</dd></div></dl>
    </section>
    <section className={estilos.panel}><h2>{t.sesiones}</h2>
      <p>{t.sesionesAyuda}</p>
      <EnlaceAccion href={"#/" + rutaProyecto(id, "sesiones")}>{t.irSesiones}</EnlaceAccion>
    </section>
    <section className={estilos.panel}><h2>{t.fundacion}</h2>
      {foundation.status === "unsupported" ? <Aviso tono="atencion">{t.incompatible}</Aviso>
        : foundation.status !== "available" ? <p>{foundation.status === "missing" ? t.sinFundacion : t.falloLectura}</p>
        : foundation.phases.length ? <dl>{foundation.phases.map(p => (
          <div key={p.id}><dt>{fase(p.id)}</dt><dd>{t.estados[p.status as keyof typeof t.estados] ?? t.noDisponible}</dd></div>
        ))}</dl> : <dl><div><dt>{t.etapa}</dt><dd>{foundation.step ? fase(foundation.step) : t.noDisponible}</dd></div></dl>}
      <EnlaceAccion href={"#/" + rutaProyecto(id, "fundacion")}>{t.irFundacion}</EnlaceAccion>
    </section>
    <section className={estilos.panel}><h2>{t.carpeta}</h2>
      <dl>
        {[
          ["Roadmap", estadoArchivo("roadmap", "CHANGES.md")],
          ["OpenSpec", estadoArchivo("openSpec")],
          [t.memoria, estadoArchivo("memory")],
          [t.handoffs, estadoArchivo("handoffs")],
          [t.diseno, estadoArchivo("design")],
        ].map(([etiqueta, estado]) => <div key={etiqueta}><dt>{etiqueta}</dt><dd>{estado}</dd></div>)}
      </dl>
    </section>
  </div>;
}

export function VistaProyecto({ id, vista }: { id: string; vista: Vista }) {
  const { idioma } = useIdioma();
  const t = texto[idioma];
  const [lectura, setLectura] = useState<Estado>({tipo: "cargando"});
  const [intento, setIntento] = useState(0);
  const [recargando, setRecargando] = useState(false);
  function recargar() {
    setRecargando(true);
    setIntento(anterior => anterior + 1);
  }

  useEffect(() => {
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
      } finally {
        if (!control.signal.aborted) setRecargando(false);
      }
    })();
    return () => control.abort();
  }, [id, intento]);

  if (lectura.tipo === "cargando") return <EstadoCarga etiqueta={t.cargar} />;
  if (lectura.tipo !== "listo") return <>
    <Aviso tono="error">{t.error}</Aviso>
    <div className={estilos.acciones}>
      <Boton onClick={recargar} enCurso={recargando}>{t.recargar}</Boton>
      <EnlaceAccion href="#/proyectos">{t.proyectos}</EnlaceAccion>
    </div>
  </>;

  const { datos } = lectura;
  if (vista === "resumen") return <div className={estilos.vista}>
    <div className={estilos.acciones}><Boton onClick={recargar} enCurso={recargando}>{t.recargar}</Boton></div>
    <Resumen id={id} datos={datos} />
  </div>;

  return <div className={estilos.arneses}>
    <div className={estilos.acciones}><EnlaceAccion href="#/catalogo">{t.catalogo}</EnlaceAccion></div>
    <section><h2>{t.propios}</h2><ListaArneses entradas={datos.harnesses.own} /></section>
    <section><h2>{t.heredados}</h2>
      {datos.harnesses.inheritedAvailable ? <><p>{t.fuente}</p><ListaArneses entradas={datos.harnesses.inherited} /></>
        : <p>{t.noDisponible}</p>}
    </section>
  </div>;
}
