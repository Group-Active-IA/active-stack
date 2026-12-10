import { useEffect, useId, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton, EstadoCarga, Icono } from "../ui";
import { chatAPI, type CatalogoCodex } from "./chatApi";
import { RevisionChat } from "./RevisionChat";
import styles from "./InspeccionCodex.module.css";

export const INSPECCIONES_CODEX = ["mcp", "status", "review", "memories"] as const;
export type TipoInspeccionCodex = typeof INSPECCIONES_CODEX[number];

export function inspeccionCodex(texto: string) {
  const comando = texto.trim();
  return INSPECCIONES_CODEX.find(tipo => comando === `/${tipo}`);
}

export function InspeccionCodex({tipo, projectId, id, proveedor, modelo, carpeta, trabajando, permiso, cerrar}: {
  tipo: TipoInspeccionCodex;
  projectId: string;
  id: string;
  proveedor?: string;
  modelo?: string;
  carpeta: string;
  trabajando: boolean;
  permiso: string;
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
      {tipo === "status" && <dl className={styles.estado}>
        <div><dt>{t("inspeccionCodex.actividad")}</dt><dd>{t(trabajando ? "inspeccionCodex.trabajando" : "inspeccionCodex.enEspera")}</dd></div>
        <div><dt>{t("chat.proveedor")}</dt><dd>{proveedor || t("chat.proveedorSinInformar")}</dd></div>
        <div><dt>{t("chat.modelo")}</dt><dd>{modelo ?? t("sesiones.predeterminado")}</dd></div>
        <div><dt>{t("chat.permisos")}</dt><dd>{permiso}</dd></div>
        <div><dt>{t("panelSesion.carpeta")}</dt><dd>{carpeta}</dd></div>
      </dl>}
      {tipo === "review" && <RevisionChat projectId={projectId} id={id} trabajando={trabajando} />}
      {(tipo === "mcp" || tipo === "memories") && <Catalogo tipo={tipo} projectId={projectId} id={id} />}
    </div>
  </section>;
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
