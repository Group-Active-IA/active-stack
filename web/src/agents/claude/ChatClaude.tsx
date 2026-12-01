import { useEffect, useState } from "react";
import { fetchAPI } from "../../generic/api";
import { EstadoDecision, PermisoPendiente, PermisosAmplios, type DecisionCambio, type SolicitudCambio } from "../../generic/chat/PermisoPendiente";
import { useIdioma } from "../../i18n/idioma";
import type { DirectorioSesion } from "../../screens/terminalApi";
import { Aviso, Boton, EstadoCarga } from "../../ui";
import styles from "./ChatClaude.module.css";

const textos = {
  es: {
    conversacion: "Conversación", sesion: "Sesión", carga: "Conectando con Claude Code",
    aviso: "Los mensajes se envían al proveedor configurado en Claude Code.",
    error: "Claude Code no pudo continuar el chat. Podés abrir la terminal.",
    lectura: "Chat sin herramientas de escritura", envio: "Enviar", mensaje: "Mensaje", usuario: "Vos",
    terminal: "Abrir en terminal", cierre: "Cerrar chat", detener: "Interrumpir", perdidos: "Parte del historial ya no está disponible.",
    sinAutorizacion: "La edición dirigida requiere verificación con Claude Code.",
  },
  en: {
    conversacion: "Conversation", sesion: "Session", carga: "Connecting to Claude Code",
    aviso: "Messages go to the provider configured in Claude Code.",
    error: "Claude Code could not continue the chat. You can open a terminal.",
    lectura: "Chat with write tools disabled", envio: "Send", mensaje: "Message", usuario: "You",
    terminal: "Open terminal", cierre: "Close chat", detener: "Interrupt", perdidos: "Part of the conversation is no longer available.",
    sinAutorizacion: "Mediated edits require verification with Claude Code.",
  },
} as const;

interface Event extends DecisionCambio {sequence: number; type: string; text?: string}
interface Frame {id: string; events: Event[]; pending?: SolicitudCambio; running: boolean; dropped: boolean}

async function pedir<T>(route: string, init?: RequestInit): Promise<T> {
  const response = await fetchAPI("/api/v1/chat" + route, init);
  if (!response.ok) throw new Error("Chat unavailable");
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

function enviar<T>(route: string, body: object) {
  return pedir<T>(route, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});
}

export function ChatClaude({projectId, directoryChoice, allowShared, onClose, onTerminal, initialMessage, onSendInitial}: {
  projectId: string;
  directoryChoice: DirectorioSesion;
  allowShared: boolean;
  onClose: () => void;
  onTerminal: () => void;
  initialMessage?: string;
  onSendInitial?: () => void;
}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const [id, setId] = useState("");
  const [message, setMessage] = useState(initialMessage ?? "");
  const [events, setEvents] = useState<Event[]>([]);
  const [approval, setApproval] = useState<SolicitudCambio>();
  const [resultado, setResultado] = useState<DecisionCambio>();
  const [busy, setBusy] = useState(false);
  const [sending, setSending] = useState(false);
  const [unavailable, setUnavailable] = useState(false);
  const [failed, setFailed] = useState(false);
  const [dropped, setDropped] = useState(false);
  const [canEdit, setCanEdit] = useState(false);
  const [broadPermissions, setBroadPermissions] = useState(false);

  useEffect(() => {
    const stop = new AbortController();
    let current = "";
    let timer: ReturnType<typeof setTimeout>;
    let after = 0;
    async function poll() {
      try {
        const query = new URLSearchParams({projectId, id: current, after: String(after)});
        const next = await pedir<Frame>("/events?" + query, {signal: stop.signal});
        if (stop.signal.aborted) return;
        if (next.events.length) {
          after = next.events[next.events.length - 1].sequence;
          const messages = next.events.filter(event => ["user.message", "assistant.completed"].includes(event.type));
          if (messages.length) setEvents(previous => [...previous, ...messages].slice(-128));
          for (const event of next.events) {
            if (event.type === "turn.started") {
              setBusy(true);
              setFailed(false);
            }
            if (["turn.completed", "turn.failed", "turn.cancelled"].includes(event.type)) {
              setBusy(false);
              setSending(false);
            }
            if (event.type === "turn.failed") setFailed(true);
            if (event.type === "approval.decision") setResultado(event);
            if (event.type === "approval.requested") setResultado(undefined);
          }
        }
        setApproval(next.pending);
        if (next.dropped) setDropped(true);
        if (next.running) timer = setTimeout(() => void poll(), 350);
        else setUnavailable(true);
      } catch {
        if (!stop.signal.aborted) setUnavailable(true);
      }
    }
    async function start() {
      try {
        const profiles = await pedir<Record<string, {approvals: boolean; diff: boolean; broadPermissions?: boolean}>>("/drivers", {signal: stop.signal});
        if (stop.signal.aborted) return;
        setCanEdit(profiles.claude?.approvals === true && profiles.claude.diff === true);
        setBroadPermissions(profiles.claude?.broadPermissions === true);
        const first = await enviar<Frame>("/start", {projectId, agent: "claude", directoryChoice, allowShared});
        current = first.id;
        if (stop.signal.aborted) {
          await enviar("/close", {projectId, id: current});
          return;
        }
        setId(current);
        void poll();
      } catch {
        if (!stop.signal.aborted) setUnavailable(true);
      }
    }
    void start();
    return () => {
      stop.abort();
      clearTimeout(timer);
      if (current) void enviar("/close", {projectId, id: current}).catch(() => {});
    };
  }, [projectId, directoryChoice, allowShared]);

  async function send() {
    if (sending || busy || !message.trim() || !id) return;
    setSending(true);
    setFailed(false);
    try {
      await enviar("/send", {projectId, id, text: message});
      setMessage("");
      if (initialMessage) onSendInitial?.();
    } catch {
      setFailed(true);
      setSending(false);
    }
  }

  async function decide(requestId: string, decision: "allow" | "deny") {
    await enviar("/decision", {projectId, id, requestId, decision});
  }

  return <div className={styles.columns}>
    <section className={styles.panel}>
      <h2>{t.conversacion}</h2>
      {!id && !unavailable && <EstadoCarga etiqueta={t.carga} />}
      {(failed || unavailable) && <Aviso tono="error">{t.error}</Aviso>}
      {dropped && <Aviso tono="atencion">{t.perdidos}</Aviso>}
      <div className={styles.messages} role="log">
        {events.map(event => <div key={event.sequence} className={event.type === "user.message" ? styles.user : styles.agent}>
          <strong>{event.type === "user.message" ? t.usuario : "Claude Code"}</strong>
          <p>{event.text}</p>
        </div>)}
      </div>
      {id && !unavailable && <form onSubmit={event => {event.preventDefault(); void send();}}>
        <label>{t.mensaje}<textarea value={message} onChange={event => setMessage(event.target.value)} rows={3} maxLength={4096} required /></label>
        <Boton type="submit" variante="primario" disabled={busy || sending || !message.trim()}>{t.envio}</Boton>
        {busy && <Boton onClick={() => void enviar("/interrupt", {projectId, id}).catch(() => setFailed(true))}>{t.detener}</Boton>}
      </form>}
    </section>
    <section className={styles.panel}>
      <h2>{t.sesion}</h2>
      <p>Claude Code</p>
      {!canEdit && <><p>{t.lectura}</p><p>{t.sinAutorizacion}</p></>}
      <p>{t.aviso}</p>
      {broadPermissions && <PermisosAmplios />}
      {canEdit && !unavailable && approval &&
        <PermisoPendiente key={approval.id} solicitud={approval} decidir={decide} />}
      {resultado && <EstadoDecision resultado={resultado} />}
      <div className={styles.buttons}>
        <Boton onClick={onTerminal}>{t.terminal}</Boton>
        <Boton onClick={onClose}>{t.cierre}</Boton>
      </div>
    </section>
  </div>;
}
