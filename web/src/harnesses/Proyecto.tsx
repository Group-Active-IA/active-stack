import { useEffect, useState } from "react";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import { rutaProyecto } from "../shell/rutas";
import { Aviso, Boton, EnlaceAccion, EstadoCarga, Insignia } from "../ui";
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

type Vista = "resumen" | "arneses";
type Estado = {tipo: "cargando" | "error"} | {tipo: "listo"; datos: ProyectoResumen};

function detalle(entrada: Localizado, idioma: "es" | "en") {
  return entrada[idioma] || entrada.en || entrada.es;
}

function ListaArneses({ entradas }: { entradas: Arnés[] }) {
  const { t, idioma } = useIdioma();
  if (!entradas.length) return <p>{t("arnesesProyecto.ausencia")}</p>;
  return <div className={estilos.tarjetas}>{entradas.map(entrada => {
    const largo = detalle(entrada.longDescription, idioma);
    return <article className={estilos.panel} key={entrada.id}>
      <h3>{entrada.name || entrada.id}</h3>
      <dl><div><dt>{t("arnesesProyecto.version")}</dt><dd>{entrada.installedVersion ? <code>{entrada.installedVersion}</code> : t("arnesesProyecto.sinVersion")}</dd></div></dl>
      <p>{detalle(entrada.description, idioma)}</p>
      {largo && <details><summary>{t("arnesesProyecto.descripcion")}</summary><p>{largo}</p></details>}
    </article>;
  })}</div>;
}

function Resumen({ id, datos }: { id: string; datos: ProyectoResumen }) {
  const { t } = useIdioma();
  const { git, foundation, files } = datos;
  const rama = git.detached ? t("arnesesProyecto.detached") : git.branch;
  const estadoGit = git.status === "unreadable" ? t("arnesesProyecto.falloGit") : git.linkedMetadata ? t("comun.noDisponible") : t("arnesesProyecto.sinGit");
  function fase(id: string) {
    const clave = `arnesesProyecto.fases.${id}`;
    return esClaveTexto(clave) ? t(clave) : id;
  }
  function estadoFase(estado: string) {
    const clave = `arnesesProyecto.estados.${estado}`;
    return esClaveTexto(clave) ? t(clave) : t("comun.noDisponible");
  }
  function estadoArchivo(clave: keyof typeof files) {
    const estado = datos.fileStates?.[clave] ?? (files[clave] ? "present" : "missing");
    if (estado === "unreadable") return <Insignia tono="atencion">{t("arnesesProyecto.falloLectura")}</Insignia>;
    if (estado === "missing") return <Insignia tono="neutro">{t("arnesesProyecto.sinArchivo")}</Insignia>;
    if (clave === "roadmap") return <code>CHANGES.md</code>;
    return <Insignia tono="ok">{t("arnesesProyecto.disponible")}</Insignia>;
  }
  return <div className={estilos.resumen}>
    <section className={estilos.panel}><h2>{t("arnesesProyecto.repositorio")}</h2>
      {git.linkedMetadata && <Aviso tono="info">{t("arnesesProyecto.gitEnlazado")}</Aviso>}
      <dl><div><dt>{t("arnesesProyecto.rama")}</dt><dd>{git.available ? rama ?? t("comun.noDisponible") : estadoGit}</dd></div>
        <div><dt>{t("arnesesProyecto.worktrees")}</dt><dd>{git.worktrees ?? t("comun.noDisponible")}</dd></div></dl>
    </section>
    <section className={estilos.panel}><h2>{t("arnesesProyecto.sesiones")}</h2>
      <p>{t("arnesesProyecto.sesionesAyuda")}</p>
      <EnlaceAccion href={"#/" + rutaProyecto(id, "sesiones")}>{t("arnesesProyecto.irSesiones")}</EnlaceAccion>
    </section>
    <section className={estilos.panel}><h2>{t("arnesesProyecto.fundacion")}</h2>
      {foundation.status === "unsupported" ? <Aviso tono="atencion">{t("arnesesProyecto.incompatible")}</Aviso>
        : foundation.status !== "available" ? <p>{foundation.status === "missing" ? t("arnesesProyecto.sinFundacion") : t("arnesesProyecto.falloLectura")}</p>
        : foundation.phases.length ? <dl>{foundation.phases.map(p => (
          <div key={p.id}><dt>{fase(p.id)}</dt><dd>{estadoFase(p.status)}</dd></div>
        ))}</dl> : <dl><div><dt>{t("arnesesProyecto.etapa")}</dt><dd>{foundation.step ? fase(foundation.step) : t("comun.noDisponible")}</dd></div></dl>}
      <EnlaceAccion href={"#/" + rutaProyecto(id, "fundacion")}>{t("arnesesProyecto.irFundacion")}</EnlaceAccion>
    </section>
    <section className={estilos.panel}><h2>{t("arnesesProyecto.carpeta")}</h2>
      <dl>
        {([
          ["Roadmap", estadoArchivo("roadmap")],
          ["OpenSpec", estadoArchivo("openSpec")],
          [t("arnesesProyecto.memoria"), estadoArchivo("memory")],
          [t("arnesesProyecto.handoffs"), estadoArchivo("handoffs")],
          [t("arnesesProyecto.diseno"), estadoArchivo("design")],
        ] as const).map(([etiqueta, estado]) => <div key={etiqueta}><dt>{etiqueta}</dt><dd>{estado}</dd></div>)}
      </dl>
    </section>
  </div>;
}

export function VistaProyecto({ id, vista }: { id: string; vista: Vista }) {
  const { t } = useIdioma();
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

  if (lectura.tipo === "cargando") return <EstadoCarga etiqueta={t("arnesesProyecto.cargar")} />;
  if (lectura.tipo !== "listo") return <>
    <Aviso tono="error">{t("arnesesProyecto.error")}</Aviso>
    <div className={estilos.acciones}>
      <Boton onClick={recargar} enCurso={recargando}>{t("arnesesProyecto.recargar")}</Boton>
      <EnlaceAccion href="#/proyectos">{t("proyecto.verLista")}</EnlaceAccion>
    </div>
  </>;

  const { datos } = lectura;
  if (vista === "resumen") return <div className={estilos.vista}>
    <div className={estilos.acciones}><Boton onClick={recargar} enCurso={recargando}>{t("arnesesProyecto.recargar")}</Boton></div>
    <Resumen id={id} datos={datos} />
  </div>;

  return <div className={estilos.arneses}>
    <div className={estilos.acciones}><EnlaceAccion href="#/catalogo">{t("arnesesProyecto.catalogo")}</EnlaceAccion></div>
    <section><h2>{t("arnesesProyecto.propios")}</h2><ListaArneses entradas={datos.harnesses.own} /></section>
    <section><h2>{t("arnesesProyecto.heredados")}</h2>
      {datos.harnesses.inheritedAvailable ? <><p>{t("arnesesProyecto.fuente")}</p><ListaArneses entradas={datos.harnesses.inherited} /></>
        : <p>{t("comun.noDisponible")}</p>}
    </section>
  </div>;
}
