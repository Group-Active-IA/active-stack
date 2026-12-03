import { useEffect, useEffectEvent, useId, useLayoutEffect, useRef, useState } from "react";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { EstadoDecision, PermisoPendiente, PermisosAmplios, type DecisionCambio, type SolicitudCambio } from "../generic/chat/PermisoPendiente";
import { useIdioma } from "../i18n/idioma";
import { etiquetaEsfuerzo } from "./modelosCodex";
import { PanelSesion, type ControlPanelSesion } from "../screens/PanelSesion";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { chatAPI, type DetallesChat, type EventoChat, type PerfilChat, type SesionChat } from "./chatApi";
import styles from "./ChatAgente.module.css";

const textos = {
  es: {
    cuenta: (name: string) => `Sesión de ${name}`,
    conversacion: "Conversación", carga: "Recuperando conversación", sinPermiso: "No hay permisos pendientes.",
    proveedor: "Proveedor", modelo: "Modelo actual", esfuerzo: "Esfuerzo actual", protocolo: "Protocolo",
    error: "El agente no pudo completar la respuesta.", errorEnvio: "No se pudo enviar el mensaje. Probá otra vez.",
    errorInterrupcion: "No se pudo interrumpir la respuesta.",
    desconectado: "Se interrumpió la conexión con el chat.", reconectar: "Reconectar",
    terminado: "El chat terminó. Podés consultar la conversación.", esperando: "El agente está respondiendo…",
    lectura: "Chat sin herramientas de escritura", envio: "Enviar", mensaje: "Mensaje", usuario: "Vos",
    detener: "Interrumpir", perdidos: "Parte del historial anterior ya no está disponible.", permiso: "Revisar permiso pendiente",
    ampliar: "Ampliar conversación", reducir: "Reducir conversación", vacio: "Todavía no hay mensajes.",
    placeholder: "Pedile algo al agente…", teclado: "Enter para enviar · Mayús + Enter para una nueva línea",
  },
  en: {
    cuenta: (name: string) => `${name} session`,
    conversacion: "Conversation", carga: "Restoring conversation", sinPermiso: "There are no pending permissions.",
    proveedor: "Provider", modelo: "Current model", esfuerzo: "Current effort", protocolo: "Protocol",
    error: "The agent could not complete its response.", errorEnvio: "The message could not be sent. Try again.",
    errorInterrupcion: "The response could not be interrupted.",
    desconectado: "The chat connection was interrupted.", reconectar: "Reconnect",
    terminado: "Chat ended. You can read the conversation.", esperando: "The agent is responding…",
    lectura: "Chat with write tools disabled", envio: "Send", mensaje: "Message", usuario: "You",
    detener: "Interrupt", perdidos: "Part of the earlier conversation is no longer available.", permiso: "Review pending permission",
    ampliar: "Expand conversation", reducir: "Reduce conversation", vacio: "There are no messages yet.",
    placeholder: "Ask the agent…", teclado: "Enter to send · Shift + Enter for a new line",
  },
} as const;

const componentesMarkdown: Components = {
  img: ({alt}) => <span>{alt}</span>,
  a: ({href, children}) => href && /^https?:\/\//i.test(href)
    ? <a href={href} target="_blank" rel="noreferrer">{children}</a>
    : <span>{children}</span>,
};

export function ChatAgente({sesion, perfil, visible, suspendida, initialMessage, onSendInitial, onStop}: {
  sesion: SesionChat;
  perfil?: PerfilChat;
  visible: boolean;
  suspendida: boolean;
  initialMessage?: string;
  onSendInitial: () => void;
  onStop: () => void;
}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const {projectId, id, agentName} = sesion;
  const logId = useId();
  const ayudaId = useId();
  const log = useRef<HTMLDivElement>(null);
  const panel = useRef<ControlPanelSesion>(null);
  const cursor = useRef(0);
  const seguir = useRef(true);
  const completa = useRef(false);
  const [message, setMessage] = useState(initialMessage ?? "");
  const [events, setEvents] = useState<EventoChat[]>([]);
  const [approval, setApproval] = useState<SolicitudCambio>();
  const [resultado, setResultado] = useState<DecisionCambio>();
  const [busy, setBusy] = useState(false);
  const [sending, setSending] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [desconectado, setDesconectado] = useState(false);
  const [reintento, setReintento] = useState(0);
  const [error, setError] = useState<"error" | "errorEnvio" | "errorInterrupcion">();
  const [dropped, setDropped] = useState(false);
  const [details, setDetails] = useState<DetallesChat>();
  const [ampliada, setAmpliada] = useState(false);
  const canEdit = perfil?.approvals && perfil.diff;
  const revisarPermiso = canEdit && !desconectado && approval;
  const parar = useEffectEvent(onStop);

  useEffect(() => {
    if (!visible || suspendida || completa.current) return;
    const stop = new AbortController();
    let timer: ReturnType<typeof setTimeout>;
    async function poll() {
      try {
        const next = await chatAPI.eventos(projectId, id, cursor.current, stop.signal);
        if (stop.signal.aborted) return;
        for (const event of next.events) {
          cursor.current = event.sequence;
          if (event.type === "turn.started") {
            setBusy(true);
            setError(undefined);
          }
          if (["turn.completed", "turn.failed", "turn.cancelled"].includes(event.type)) setBusy(false);
          if (event.type === "turn.failed") setError("error");
          if (event.type === "approval.decision") setResultado(event);
          if (event.type === "approval.requested") setResultado(undefined);
        }
        const messages = next.events.filter(event => event.type === "user.message" || event.type === "assistant.completed");
        // Mirror the manager's bounded replay window instead of accumulating a second unbounded transcript.
        if (messages.length) setEvents(previous => [...previous, ...messages].slice(-1024));
        if (next.busy !== undefined) setBusy(next.busy);
        setApproval(next.pending);
        setDetails(next.details);
        if (next.dropped) setDropped(true);
        setDesconectado(false);
        if (next.hasMore) timer = setTimeout(() => void poll(), 0);
        else {
          setLoaded(true);
          if (next.running) timer = setTimeout(() => void poll(), 350);
          else {
            completa.current = true;
            parar();
          }
        }
      } catch {
        if (!stop.signal.aborted) setDesconectado(true);
      }
    }
    void poll();
    return () => {
      stop.abort();
      clearTimeout(timer);
    };
  }, [visible, suspendida, projectId, id, reintento]);

  useLayoutEffect(() => {
    if (visible && seguir.current && log.current) log.current.scrollTop = log.current.scrollHeight;
  }, [events, visible, ampliada]);

  async function send() {
    if (sending || busy || !message.trim() || !sesion.running || desconectado || !loaded) return;
    setSending(true);
    setError(undefined);
    try {
      await chatAPI.enviar(projectId, id, message);
      seguir.current = true;
      setMessage(current => current === message ? "" : current);
      if (initialMessage) onSendInitial();
    } catch { setError("errorEnvio"); }
    finally { setSending(false); }
  }

  return <div className={`${styles.columns} ${ampliada ? styles.expanded : ""}`} hidden={!visible}>
    <section className={styles.panel}>
      <header className={styles.heading}>
        <h2>{t.conversacion}</h2>
        <Boton variante="fantasma" tamano="sm" aria-expanded={ampliada} aria-controls={logId}
          onClick={() => setAmpliada(!ampliada)}>{ampliada ? t.reducir : t.ampliar}</Boton>
      </header>
      {!loaded && !desconectado && <EstadoCarga etiqueta={t.carga} />}
      {desconectado && <div className={styles.actions}>
        <Aviso tono="error">{t.desconectado}</Aviso>
        <Boton onClick={() => setReintento(n => n + 1)}>{t.reconectar}</Boton>
      </div>}
      {error && <Aviso tono="error">{t[error]}</Aviso>}
      {dropped && <Aviso tono="atencion">{t.perdidos}</Aviso>}
      <div id={logId} ref={log} className={styles.messages} role="log" aria-label={t.conversacion} tabIndex={0}
        onScroll={e => {
          const area = e.currentTarget;
          seguir.current = area.scrollHeight - area.scrollTop - area.clientHeight < 32;
        }}>
        {loaded && events.length === 0 && <p className={styles.empty}>{t.vacio}</p>}
        {events.map(event => {
          const user = event.type === "user.message";
          return <div key={event.sequence} className={`${styles.message} ${user ? styles.user : ""}`}>
            <strong className={styles.author}>{user ? t.usuario : agentName}</strong>
            {user ? <p className={styles.literal}>{event.text}</p>
              : <Markdown skipHtml remarkPlugins={[remarkGfm]} components={componentesMarkdown}>{event.text}</Markdown>}
          </div>;
        })}
      </div>
      {loaded && !sesion.running && <p className={styles.meta} role="status">{t.terminado}</p>}
      {loaded && sesion.running && <form className={styles.composer} onSubmit={event => {event.preventDefault(); void send();}}>
        <p className={styles.identity}><strong>{agentName}</strong>{details?.model && <span>{details.model}</span>}</p>
        <Campo como="textarea" aria-label={t.mensaje} aria-describedby={ayudaId} placeholder={t.placeholder}
          className={styles.input} value={message} onChange={event => setMessage(event.target.value)} rows={1} maxLength={4096}
          onKeyDown={event => {
            if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) {
              event.preventDefault();
              void send();
            }
          }} />
        {busy ? <Boton className={styles.send} disabled={desconectado}
          onClick={() => void chatAPI.interrumpir(projectId, id).catch(() => setError("errorInterrupcion"))}>{t.detener}</Boton>
          : <Boton className={styles.send} type="submit" variante="primario" enCurso={sending}
            disabled={desconectado || !message.trim()}>{t.envio}</Boton>}
        <p className={styles.meta} id={ayudaId}>{t.teclado}</p>
        {revisarPermiso ? <div className={styles.pending}>
          <Boton variante="enlace" tamano="sm" onClick={() => panel.current?.enfocarAccion()}>{t.permiso}</Boton>
        </div> : busy && <p role="status" className={styles.meta}>{t.esperando}</p>}
      </form>}
    </section>
    <PanelSesion sesion={sesion} ref={panel} detalles={[
      {etiqueta: t.proveedor, valor: details?.provider},
      {etiqueta: t.modelo, valor: details?.model},
      {etiqueta: t.esfuerzo, valor: details?.effort ? etiquetaEsfuerzo(idioma, details.effort) : undefined},
      {etiqueta: t.protocolo, valor: details?.protocol},
    ]} acciones={<>
      {perfil?.broadPermissions && <PermisosAmplios />}
      {revisarPermiso && <PermisoPendiente key={approval.id} solicitud={approval}
        decidir={(requestId, decision) => chatAPI.decidir(projectId, id, requestId, decision)} />}
      {resultado && <EstadoDecision resultado={resultado} />}
      {loaded && !desconectado && canEdit && !approval && !resultado && <p>{t.sinPermiso}</p>}
      {perfil?.authProvider && <p>{t.cuenta(perfil.authProvider)}</p>}
      {!canEdit && <p>{t.lectura}</p>}
    </>} />
  </div>;
}
