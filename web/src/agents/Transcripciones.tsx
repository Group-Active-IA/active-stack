import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton } from "../ui";
import { chatAPI, type TranscripcionResumen, type TranscripcionVista } from "./chatApi";
import styles from "./Transcripciones.module.css";

/** Conversaciones anteriores de Claude en esta carpeta. Solo lectura: texto de la persona y del agente. */
export function Transcripciones({projectId}: {projectId: string}) {
  const { t } = useIdioma();
  const [lista, setLista] = useState<TranscripcionResumen[]>();
  const [abierta, setAbierta] = useState<TranscripcionVista>();
  const [fallo, setFallo] = useState(false);

  useEffect(() => {
    const stop = new AbortController();
    chatAPI.transcripciones(projectId, stop.signal).then(setLista).catch(() => { if (!stop.signal.aborted) setFallo(true); });
    return () => stop.abort();
  }, [projectId]);

  async function abrir(id: string) {
    try { setAbierta(await chatAPI.transcripcion(projectId, id)); setFallo(false); } catch { setFallo(true); }
  }

  if (abierta) return <div className={styles.contenedor}>
    <Boton tamano="sm" onClick={() => setAbierta(undefined)}>{t("transcripciones.volver")}</Boton>
    <ol className={styles.mensajes} aria-label={t("transcripciones.titulo")}>
      {abierta.messages.map((m, i) => <li key={i} className={m.role === "user" ? styles.usuario : styles.agente}>
        <strong>{t(m.role === "user" ? "chat.usuario" : "transcripciones.agente")}</strong>
        {m.text && <p>{m.text}</p>}
        {m.historyImage && <p>📎 {t("chat.imagenGuardada")}</p>}
      </li>)}
    </ol>
    {abierta.truncated && <p>{t("transcripciones.recortada")}</p>}
  </div>;

  return <div className={styles.contenedor}>
    {fallo && <p role="alert">{t("transcripciones.error")}</p>}
    {lista?.length === 0 && <p>{t("transcripciones.vacio")}</p>}
    <ul className={styles.lista} aria-label={t("transcripciones.titulo")}>
      {lista?.map(item => <li key={item.id}>
        <Boton variante="enlace" onClick={() => void abrir(item.id)}>{item.preview || item.id}</Boton>
        <time dateTime={item.modified}>{new Date(item.modified).toLocaleString()}</time>
      </li>)}
    </ul>
  </div>;
}
