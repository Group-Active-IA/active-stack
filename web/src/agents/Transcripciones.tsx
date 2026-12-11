import { useEffect, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton, Campo, EstadoCarga } from "../ui";
import { chatAPI, TranscripcionNoDisponible, type PaginaTranscripciones, type TranscripcionResumen, type TranscripcionVista } from "./chatApi";
import styles from "./Transcripciones.module.css";

interface Props {
  projectId: string;
  agent?: "codex";
  alRetomar?: (item: TranscripcionResumen) => void;
}

export function Transcripciones({projectId, agent, alRetomar}: Props) {
  const { t, idioma } = useIdioma();
  const [borrador, setBorrador] = useState("");
  const [lista, setLista] = useState<PaginaTranscripciones & {query: string}>();
  const [abierta, setAbierta] = useState<{item: TranscripcionResumen; vista: TranscripcionVista}>();
  const [cargando, setCargando] = useState(false);
  const [fallo, setFallo] = useState<"lista" | "lectura" | "ausente">();
  const peticion = useRef<AbortController>(null);

  function comenzar() {
    peticion.current?.abort();
    const control = new AbortController();
    peticion.current = control;
    setCargando(true);
    setFallo(undefined);
    return control;
  }

  async function listar(query: string, cursor?: string) {
    const control = comenzar();
    if (!cursor) setLista(undefined);
    try {
      const pagina = await chatAPI.transcripciones(projectId, {agent, query, cursor, signal:control.signal});
      if (control.signal.aborted) return;
      if (!Array.isArray(pagina?.transcripts)) throw new Error("Invalid transcript list");
      setLista(anterior => {
        const transcripts = cursor && anterior
          ? new Map([...anterior.transcripts, ...pagina.transcripts].map(item => [item.id, item]))
          : new Map(pagina.transcripts.map(item => [item.id, item]));
        return {query, transcripts:[...transcripts.values()], nextCursor:pagina.nextCursor !== cursor ? pagina.nextCursor : undefined};
      });
    } catch {
      if (!control.signal.aborted) setFallo("lista");
    } finally {
      if (!control.signal.aborted) setCargando(false);
    }
  }

  async function abrir(item: TranscripcionResumen, cursor?: string) {
    const control = comenzar();
    try {
      const vista = await chatAPI.transcripcion(projectId, item.id, {agent, cursor, signal:control.signal});
      if (control.signal.aborted) return;
      if (vista?.id !== item.id || !Array.isArray(vista.messages)) throw new Error("Invalid transcript");
      setAbierta(anterior => ({
        item,
        vista: {
          ...vista,
          messages: cursor && anterior?.item.id === item.id ? [...vista.messages, ...anterior.vista.messages] : vista.messages,
          nextCursor: vista.nextCursor !== cursor ? vista.nextCursor : undefined,
        },
      }));
    } catch (err) {
      if (!control.signal.aborted) setFallo(err instanceof TranscripcionNoDisponible ? "ausente" : "lectura");
    } finally {
      if (!control.signal.aborted) setCargando(false);
    }
  }

  useEffect(() => {
    setAbierta(undefined);
    setBorrador("");
    void listar("");
    return () => peticion.current?.abort();
  // Cada proyecto y agente abre su propio historial con una consulta limpia.
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectId, agent]);

  function volver() {
    peticion.current?.abort();
    setAbierta(undefined);
    setFallo(undefined);
    setCargando(false);
  }

  const alerta = fallo && <p role="alert">{t(fallo === "lista" ? "transcripciones.errorLista" :
    fallo === "ausente" ? "transcripciones.noDisponible" : "transcripciones.error")}</p>;

  if (abierta) return <div className={styles.contenedor}>
    <div className={styles.acciones}>
      <Boton tamano="sm" onClick={volver}>{t("transcripciones.volver")}</Boton>
      {alRetomar && <Boton variante="primario" tamano="sm" disabled={fallo === "ausente"}
        onClick={() => alRetomar(abierta.item)}>{t("sesiones.retomarGuardada")}</Boton>}
    </div>
    {agent && <Ubicacion item={abierta.item} />}
    {alerta}
    {abierta.vista.nextCursor && <Boton tamano="sm" enCurso={cargando} disabled={fallo === "ausente"}
      onClick={() => void abrir(abierta.item, abierta.vista.nextCursor)}>{t("transcripciones.cargarMensajes")}</Boton>}
    <ol className={styles.mensajes} aria-label={t("transcripciones.titulo")}>
      {abierta.vista.messages.map((m, i) => <li key={i} className={m.role === "user" ? styles.usuario : styles.agente}>
        <strong>{t(m.role === "user" ? "chat.usuario" : "transcripciones.agente")}</strong>
        {m.text && <p>{m.text}</p>}
        {m.historyImage && <p>📎 {t("chat.imagenGuardada")}</p>}
      </li>)}
    </ol>
    {abierta.vista.truncated && !abierta.vista.nextCursor &&
      <p>{t(agent ? "transcripciones.recortadaCodex" : "transcripciones.recortada")}</p>}
  </div>;

  return <div className={styles.contenedor}>
    {agent && <div className={styles.busqueda}>
      <Campo type="search" etiqueta={t("transcripciones.consulta")} value={borrador} maxLength={512}
        onChange={e => setBorrador([...e.target.value].slice(0, 256).join(""))}
        onKeyDown={e => {
          if (e.key !== "Enter") return;
          e.preventDefault();
          if (!e.nativeEvent.isComposing) void listar(borrador.trim());
        }} />
      <Boton onClick={() => void listar(borrador.trim())}>{t("transcripciones.buscar")}</Boton>
    </div>}
    {alerta}
    {agent && cargando && !lista && <EstadoCarga etiqueta={t("sesiones.retomarCarga")} />}
    {lista?.transcripts.length === 0 && !cargando && !fallo &&
      <p role="status">{t(lista.nextCursor ? "transcripciones.paginaVacia" :
        lista.query ? "transcripciones.sinResultados" : agent ? "transcripciones.vacioCodex" : "transcripciones.vacio")}</p>}
    <ul className={styles.lista} aria-label={t("transcripciones.titulo")}>
      {lista?.transcripts.map(item => <li key={item.id}>
        <Boton variante="enlace" disabled={cargando} onClick={() => void abrir(item)}>{item.preview || item.id}</Boton>
        <time dateTime={item.modified}>{new Date(item.modified).toLocaleString(idioma)}</time>
        {agent && <Ubicacion item={item} />}
      </li>)}
    </ul>
    {lista?.nextCursor && <Boton tamano="sm" enCurso={cargando}
      onClick={() => void listar(lista.query, lista.nextCursor)}>{t("transcripciones.cargarConversaciones")}</Boton>}
  </div>;
}

function Ubicacion({item}: {item: TranscripcionResumen}) {
  const { t } = useIdioma();
  return <dl className={styles.ubicacion}>
    {item.branch && <div><dt>{t("contexto.rama")}</dt><dd>{item.branch}</dd></div>}
    {item.directory && <div><dt>{t("carpetaTrabajo.carpeta")}</dt><dd>{item.directory}</dd></div>}
  </dl>;
}
