import { useEffect, useState } from "react";
import { chatAPI, ErrorTraslado, type SesionChat, type VistaTraslado } from "../agents/chatApi";
import { useIdioma } from "../i18n/idioma";
import { Boton, Campo } from "../ui";
import styles from "./SesionesTerminal.module.css";

export function TrasladoChat({projectId, id, ocupado, alTrasladar}: {
  projectId: string;
  id: string;
  ocupado: boolean;
  alTrasladar: (sesion: SesionChat, recuperacion?: string) => void;
}) {
  const {t} = useIdioma();
  const [abierto, setAbierto] = useState(false);
  const [destino, setDestino] = useState("");
  const [vista, setVista] = useState<VistaTraslado>();
  const [archivos, setArchivos] = useState<string[]>([]);
  const [revision, setRevision] = useState(0);
  const [trasladando, setTrasladando] = useState(false);
  const [error, setError] = useState(false);
  const [recuperacion, setRecuperacion] = useState<ErrorTraslado>();

  useEffect(() => {
    if (!abierto) return;
    const stop = new AbortController();
    chatAPI.vistaTraslado(projectId, id, destino, stop.signal).then(datos => {
      if (stop.signal.aborted) return;
      setVista(datos);
      setArchivos([]);
    }).catch(() => { if (!stop.signal.aborted) setError(true); });
    return () => stop.abort();
  }, [abierto, projectId, id, destino, revision]);

  async function trasladar() {
    if (!vista?.token || trasladando) return;
    setTrasladando(true);
    setError(false);
    try {
      const frame = await chatAPI.trasladar(projectId, id, destino, vista.token, archivos);
      if (!frame.session) throw new Error("handoff metadata missing");
      alTrasladar({...frame.session, kind:"chat"}, frame.recoveryDirectory);
    } catch (err) {
      if (err instanceof ErrorTraslado) setRecuperacion(err);
      setVista(undefined);
      setError(true);
      setRevision(n => n + 1);
    } finally {
      setTrasladando(false);
    }
  }

  return <details className={`${styles.opciones} ${styles.traslado}`} onToggle={event => setAbierto(event.currentTarget.open)}>
    <summary>{t("traslado.titulo")}</summary>
    {error && <p role="alert">{t("traslado.error")}</p>}
    {recuperacion?.recoveryDirectory && <p role="alert">{t("traslado.recuperacion")} <strong>{recuperacion.recoveryDirectory}</strong></p>}
    {recuperacion?.currentDirectory && <p role="alert">{t("traslado.cwdRecuperacion")} <strong>{recuperacion.currentDirectory}</strong></p>}
    {!vista && !error && <p role="status">{t("traslado.cargando")}</p>}
    {vista && <div className={styles.dondeTrabajar}>
      <p>{t("traslado.origen")} <strong>{vista.source}</strong></p>
      {vista.targets.length ? <Campo como="select" etiqueta={t("traslado.destino")}
        value={destino} disabled={ocupado || trasladando} onChange={event => {
          setDestino(event.target.value);
          setVista({...vista, token:undefined, blocked:false, files:[], omitted:[]});
          setError(false);
        }}>
          <option value="">{t("traslado.elegir")}</option>
          {vista.targets.map(path => <option key={path} value={path}>{path}</option>)}
        </Campo> : <p>{t("traslado.sinDestinos")}</p>}
      {destino && <p className={styles.rutaSesion}>{destino}</p>}
      {vista.blocked && <p role="alert">{t("traslado.conflicto")}</p>}
      {vista.omitted?.length ? <div>
        <p>{t("traslado.omitidos")}</p>
        <ul>
          {vista.omitted.map(({path, reason}) => <li key={path}><code>{path}</code> · {t(`traslado.omitido.${reason}`)}</li>)}
        </ul>
      </div> : null}
      {vista.token && <fieldset disabled={ocupado || trasladando}>
        <legend>{t("traslado.archivos")}</legend>
        {vista.files.length === 0 && <p>{t("traslado.sinArchivos")}</p>}
        {vista.files.map(file => <label key={file.path}>
          <input type="checkbox" checked={archivos.includes(file.path)} onChange={event => {
            setArchivos(actual => event.target.checked ? [...actual, file.path] : actual.filter(path => path !== file.path));
          }} /> {file.path}
        </label>)}
        <p>{t("traslado.origenIntacto")}</p>
        <Boton tamano="sm" onClick={() => void trasladar()} enCurso={trasladando}>
          {trasladando ? t("traslado.corriendo") : t("traslado.confirmar")}
        </Boton>
      </fieldset>}
    </div>}
    <Boton tamano="sm" variante="fantasma" disabled={trasladando} onClick={() => {
      setVista(undefined);
      setError(false);
      setRevision(n => n + 1);
    }}>{t("traslado.recargar")}</Boton>
  </details>;
}
