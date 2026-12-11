import { useEffect, useId, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, Icono } from "../ui";
import { chatAPI, DiagnosticoGitNoDisponible, DiagnosticoGitSalidaExcedida, type CatalogoCodex, type ResultadoDiagnosticoGit } from "./chatApi";
import { RevisionChat } from "./RevisionChat";
import styles from "./InspeccionCodex.module.css";

export const INSPECCIONES_CODEX = ["mcp", "status", "review", "memories"] as const;
export type TipoInspeccionCodex = typeof INSPECCIONES_CODEX[number];

export function inspeccionCodex(texto: string) {
  const comando = texto.trim();
  return INSPECCIONES_CODEX.find(tipo => comando === `/${tipo}`);
}

export function InspeccionCodex({tipo, projectId, id, proveedor, modelo, carpeta, trabajando, permiso, diagnosticoHabilitado, cerrar}: {
  tipo: TipoInspeccionCodex;
  projectId: string;
  id: string;
  proveedor?: string;
  modelo?: string;
  carpeta: string;
  trabajando: boolean;
  permiso: string;
  diagnosticoHabilitado: boolean;
  cerrar: () => void;
}) {
  const { t } = useIdioma();
  const tituloId = useId();
  const titulo = useRef<HTMLHeadingElement>(null);
  useEffect(() => { titulo.current?.focus(); }, []);
  return <section aria-labelledby={tituloId} className={styles.panel}>
    <header>
      <h2 id={tituloId} tabIndex={-1} ref={titulo}>{t(`inspeccionCodex.${tipo}`)}</h2>
      <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />}
        aria-label={t("inspeccionCodex.cerrar")} onClick={cerrar} />
    </header>
    <div className={styles.contenido}>
      {tipo === "status" && <>
        <dl className={styles.estado}>
          <div><dt>{t("inspeccionCodex.actividad")}</dt><dd>{t(trabajando ? "inspeccionCodex.trabajando" : "inspeccionCodex.enEspera")}</dd></div>
          <div><dt>{t("chat.proveedor")}</dt><dd>{proveedor || t("chat.proveedorSinInformar")}</dd></div>
          <div><dt>{t("chat.modelo")}</dt><dd>{modelo ?? t("sesiones.predeterminado")}</dd></div>
          <div><dt>{t("chat.permisos")}</dt><dd>{permiso}</dd></div>
          <div><dt>{t("panelSesion.carpeta")}</dt><dd>{carpeta}</dd></div>
        </dl>
        <DiagnosticoGit key={JSON.stringify([projectId, id, carpeta])} projectId={projectId} id={id} habilitado={diagnosticoHabilitado} />
      </>}
      {tipo === "review" && <RevisionChat projectId={projectId} id={id} trabajando={trabajando} />}
      {(tipo === "mcp" || tipo === "memories") && <Catalogo tipo={tipo} projectId={projectId} id={id} />}
    </div>
  </section>;
}

type EstadoDiagnosticoGit = {fase: "inicial" | "preparando" | "ejecutando" | "noDisponible" | "salidaExcedida" | "error"} |
  {fase: "revisar"; challenge: string} | {fase: "resultado"; resultado: ResultadoDiagnosticoGit};

function DiagnosticoGit({projectId, id, habilitado}: {projectId: string; id: string; habilitado: boolean}) {
  const { t, idioma } = useIdioma();
  const nota = useId();
  const detalle = useRef<HTMLParagraphElement>(null);
  const revision = useRef<HTMLDivElement>(null);
  const resultado = useRef<HTMLDivElement>(null);
  const accion = useRef<HTMLButtonElement>(null);
  const huboRevision = useRef(false);
  const operacion = useRef<AbortController | null>(null);
  const [estado, setEstado] = useState<EstadoDiagnosticoGit>({fase: "inicial"});
  const revisar = estado.fase === "revisar";
  const enCurso = estado.fase === "preparando" || estado.fase === "ejecutando";

  useEffect(() => () => operacion.current?.abort(), []);
  useEffect(() => {
    if (revisar) {
      huboRevision.current = true;
      detalle.current?.focus({preventScroll: true});
      revision.current?.scrollIntoView?.({block: "nearest"});
    } else if (huboRevision.current) {
      huboRevision.current = false;
      accion.current?.focus();
    }
  }, [revisar]);
  useEffect(() => {
    if (estado.fase === "resultado") resultado.current?.scrollIntoView?.({block: "nearest"});
  }, [estado.fase]);

  async function solicitar(challenge?: string) {
    if (!habilitado || operacion.current) return;
    const control = new AbortController();
    operacion.current = control;
    setEstado({fase: challenge ? "ejecutando" : "preparando"});
    try {
      if (challenge) {
        const { ordinary, renamed, unmerged, exitCode } = await chatAPI.ejecutarDiagnosticoGit(projectId, id, challenge, control.signal);
        if (!Number.isSafeInteger(exitCode) ||
            (exitCode === 0 && ![ordinary, renamed, unmerged].every(n => Number.isSafeInteger(n) && n >= 0))) {
          throw new Error("Invalid Git diagnostic result");
        }
        if (!control.signal.aborted) setEstado({fase: "resultado", resultado: {ordinary, renamed, unmerged, exitCode}});
      } else {
        const datos = await chatAPI.prepararDiagnosticoGit(projectId, id, control.signal);
        if (typeof datos?.challenge !== "string" || datos.challenge.length === 0) throw new Error("Invalid Git diagnostic challenge");
        if (!control.signal.aborted) setEstado({fase: "revisar", challenge: datos.challenge});
      }
    } catch (error) {
      if (!control.signal.aborted) {
        const fase = error instanceof DiagnosticoGitNoDisponible ? "noDisponible" :
          error instanceof DiagnosticoGitSalidaExcedida ? "salidaExcedida" : "error";
        setEstado({fase});
      }
    } finally {
      if (operacion.current === control) operacion.current = null;
    }
  }

  return <div className={styles.diagnostico}>
    {revisar ? <div ref={revision} className={styles.diagnostico}>
      <p id={nota} ref={detalle} tabIndex={-1}>{t("inspeccionCodex.git.alcance")}</p>
      <div className={styles.accionesDiagnostico}>
        <Boton tamano="sm" variante="primario" disabled={!habilitado} aria-describedby={nota}
          onClick={() => void solicitar(estado.challenge)}>{t("inspeccionCodex.git.ejecutar")}</Boton>
        <Boton tamano="sm" variante="fantasma" onClick={() => setEstado({fase: "inicial"})}>{t("accion.cancelar")}</Boton>
      </div>
    </div> : <div className={styles.accionesDiagnostico}>
      <Boton ref={accion} tamano="sm" disabled={!habilitado} enCurso={enCurso} onClick={() => void solicitar()}>
        {t(`inspeccionCodex.git.${estado.fase === "ejecutando" ? "ejecutando" : estado.fase === "preparando" ? "preparando" : "revisar"}`)}
      </Boton>
    </div>}
    {estado.fase === "noDisponible" && <Aviso tono="atencion">{t("inspeccionCodex.git.noDisponible")}</Aviso>}
    {estado.fase === "salidaExcedida" && <Aviso tono="atencion">{t("inspeccionCodex.git.salidaExcedida")}</Aviso>}
    {estado.fase === "error" && <Aviso tono="error">{t("inspeccionCodex.git.error")}</Aviso>}
    {estado.fase === "resultado" && <div ref={resultado} role="status">
      <dl className={styles.estado}>
        {(["ordinary", "renamed", "unmerged", "exitCode"] as const)
          .filter(campo => campo === "exitCode" || estado.resultado.exitCode === 0).map(campo =>
          <div key={campo}><dt>{t(`inspeccionCodex.git.${campo}`)}</dt>
            <dd>{new Intl.NumberFormat(idioma).format(estado.resultado[campo])}</dd></div>)}
      </dl>
    </div>}
  </div>;
}

function Catalogo({tipo, projectId, id}: {tipo: "mcp" | "memories"; projectId: string; id: string}) {
  const { t, idioma } = useIdioma();
  const [datos, setDatos] = useState<CatalogoCodex>();
  const [fallo, setFallo] = useState(false);
  const [version, setVersion] = useState(0);
  const cargando = !datos && !fallo;
  useEffect(() => {
    const stop = new AbortController();
    chatAPI.inspeccionCodex(projectId, id, tipo, stop.signal)
      .then(valor => { if (!stop.signal.aborted) setDatos(valor); })
      .catch(() => { if (!stop.signal.aborted) setFallo(true); });
    return () => stop.abort();
  }, [projectId, id, tipo, version]);
  return <>
    <Boton tamano="sm" enCurso={cargando} onClick={() => {
      setDatos(undefined); setFallo(false); setVersion(n => n + 1);
    }}>{t("cambios.actualizar")}</Boton>
    {cargando && <EstadoCarga etiqueta={t("inspeccionCodex.cargando")} />}
    {fallo && <p role="alert">{t("inspeccionCodex.error")}</p>}
    {datos && "status" in datos && <p>{t("inspeccionCodex.noDisponible")}</p>}
    {datos && "servers" in datos && <>
      {datos.servers.length === 0 && <p>{t("inspeccionCodex.sinObservaciones")}</p>}
      <ul className={styles.servidores}>
        {datos.servers.map((servidor, i) => <li key={`${servidor.name}-${i}`}>
          <strong>{servidor.name}</strong> <span>{t(`inspeccionCodex.mcp.${servidor.status}`)}</span>
          {servidor.tools?.length ? <p>{t("inspeccionCodex.herramientas", servidor.tools.join(", "))}</p> : null}
        </li>)}
      </ul>
      {datos.truncated && <p>{t("inspeccionCodex.limite")}</p>}
    </>}
    {datos && "ready" in datos && <>
      <p>{t(datos.ready ? "inspeccionCodex.memoriaLista" : "inspeccionCodex.memoriaPendiente")}</p>
      <p>{t("inspeccionCodex.hilos", new Intl.NumberFormat(idioma).format(datos.consolidatedThreads))}</p>
      <p>{t("inspeccionCodex.engram")}</p>
    </>}
  </>;
}
