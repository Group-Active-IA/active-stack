import { useEffect, useEffectEvent, useId, useLayoutEffect, useRef, useState } from "react";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { EstadoDecision, PermisoPendiente, PermisosAmplios, type DecisionCambio, type SolicitudCambio } from "../generic/chat/PermisoPendiente";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import { etiquetaEsfuerzo } from "./modelosCodex";
import { PanelSesion, type ControlPanelSesion } from "../screens/PanelSesion";
import { Aviso, Boton, Campo, EstadoCarga, Icono } from "../ui";
import { chatAPI, type ComandoChat, type DetallesChat, type EventoChat, type PerfilChat, type SesionChat } from "./chatApi";
import styles from "./ChatAgente.module.css";

const componentesMarkdown: Components = {
  img: ({alt}) => <span>{alt}</span>,
  a: ({href, children}) => href && /^https?:\/\//i.test(href)
    ? <a href={href} target="_blank" rel="noreferrer">{children}</a>
    : <span>{children}</span>,
};

function agregarEventos(previous: EventoChat[], received: EventoChat[]) {
  const events = [...previous];
  const commands = new Map<string, number>();
  events.forEach(({command}, index) => {
    if (command) commands.set(command.id, index);
  });
  for (const event of received) {
    const command = event.command;
    const index = command ? commands.get(command.id) : undefined;
    if (index !== undefined) {
      events[index] = event;
    } else {
      if (command) commands.set(command.id, events.length);
      events.push(event);
    }
  }
  return events.slice(-1024);
}

function ResultadoComando({command}: {command: ComandoChat}) {
  const { t } = useIdioma();
  const estado = `chat.comandoEstado.${command.status}`;
  return <article className={`${styles.message} ${styles.command}`} aria-label={t("chat.comando")}>
    <p className={styles.commandLine}><code>{command.command}</code></p>
    <div className={styles.commandMeta}>
      {esClaveTexto(estado) && <span>{t(estado)}</span>}
      {typeof command.exitCode === "number" && <span>{t("chat.comandoSalidaCodigo", command.exitCode)}</span>}
    </div>
    <p className={styles.meta}>{t("chat.comandoCarpeta", command.directory)}</p>
    {command.reason && <p>{command.reason === "sandbox" ? t("chat.comandoSandbox") : command.reason}</p>}
    {command.output && <pre aria-label={t("chat.comandoSalida")} tabIndex={0}><code>{command.output}</code></pre>}
    {command.truncated && <p className={styles.meta}>{t("chat.comandoTruncado")}</p>}
  </article>;
}

export function ChatAgente({sesion, perfil, visible, suspendida, initialMessage, onSendInitial, onStop}: {
  sesion: SesionChat;
  perfil?: PerfilChat;
  visible: boolean;
  suspendida: boolean;
  initialMessage?: string;
  onSendInitial: () => void;
  onStop: () => void;
}) {
  const { t, idioma } = useIdioma();
  const {projectId, id, agentName} = sesion;
  const logId = useId();
  const ayudaId = useId();
  const datosTituloId = useId();
  const datosEnvioId = useId();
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
  const [datosVisible, setDatosVisible] = useState(true);
  const tier = details?.permissionTier;
  const tierKey = `chat.perfil.${tier}`;
  const effectiveTier = esClaveTexto(tierKey) ? t(tierKey) : undefined;
  const broadPermissions = details?.broadPermissions ?? perfil?.broadPermissions;
  const canEdit = tier !== "bypass" && perfil?.approvals && perfil.diff;
  const revisarPermiso = canEdit && !desconectado && approval;
  const parar = useEffectEvent(onStop);
  // El panel lateral (con Aprobar y Rechazar) queda oculto mientras la conversación está ampliada:
  // con un permiso pendiente se reduce para que la decisión siga a la vista.
  useEffect(() => { if (ampliada && revisarPermiso) setAmpliada(false); }, [ampliada, revisarPermiso]);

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
        const messages = next.events.filter(event => event.type === "user.message" || event.type === "assistant.completed"
          || (event.command && ["command.started", "command.completed"].includes(event.type)));
        // Mirror the manager's bounded replay window instead of accumulating a second unbounded transcript.
        if (messages.length) setEvents(previous => agregarEventos(previous, messages));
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
        <div>
          <h2>{t("chat.conversacion")}</h2>
          {effectiveTier && <p className={styles.sessionProfile}>{effectiveTier}</p>}
          {details?.permissionFallback && <p className={styles.sessionProfile}>{t("chat.perfilAlternativo")}</p>}
        </div>
        <Boton variante="fantasma" tamano="sm" aria-expanded={ampliada} aria-controls={logId}
          onClick={() => setAmpliada(!ampliada)}>{ampliada ? t("chat.reducir") : t("chat.ampliar")}</Boton>
      </header>
      {!loaded && !desconectado && <EstadoCarga etiqueta={t("chat.carga")} />}
      {desconectado && <div className={styles.actions}>
        <Aviso tono="error">{t("chat.desconectado")}</Aviso>
        <Boton onClick={() => setReintento(n => n + 1)}>{t("chat.reconectar")}</Boton>
      </div>}
      {error && <Aviso tono="error">{t(`chat.${error}`)}</Aviso>}
      {dropped && <Aviso tono="atencion">{t("chat.perdidos")}</Aviso>}
      <div id={logId} ref={log} className={styles.messages} role="log" aria-label={t("chat.conversacion")} tabIndex={0}
        onScroll={e => {
          const area = e.currentTarget;
          seguir.current = area.scrollHeight - area.scrollTop - area.clientHeight < 32;
        }}>
        {loaded && events.length === 0 && <p className={styles.empty}>{t("chat.vacio")}</p>}
        {events.map(event => {
          if (event.command) return <ResultadoComando key={`command-${event.command.id}`} command={event.command} />;
          const user = event.type === "user.message";
          return <div key={event.sequence} className={`${styles.message} ${user ? styles.user : ""}`}>
            <strong className={styles.author}>{user ? t("chat.usuario") : agentName}</strong>
            {user ? <p className={styles.literal}>{event.text}</p>
              : <Markdown skipHtml remarkPlugins={[remarkGfm]} components={componentesMarkdown}>{event.text}</Markdown>}
          </div>;
        })}
      </div>
      {loaded && !sesion.running && <p className={styles.meta} role="status">{t("chat.terminado")}</p>}
      {loaded && sesion.running && <form className={styles.composer} onSubmit={event => {event.preventDefault(); void send();}}>
        {datosVisible ? <section className={styles.datos} aria-labelledby={datosTituloId}>
          <header className={styles.datosCabecera}>
            <h3 id={datosTituloId}>{t("chat.datosTitulo")}</h3>
            <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />}
              aria-label={t("chat.datosCerrar")} title={t("chat.datosCerrar")}
              onClick={() => setDatosVisible(false)} />
          </header>
          <dl>
            <div><dt>{t("panelSesion.agente")}</dt><dd>{agentName}</dd></div>
            <div><dt>{t("chat.proveedor")}</dt><dd>{details?.provider || t("chat.proveedorSinInformar")}</dd></div>
            {details?.model && <div><dt>{t("chat.modelo")}</dt><dd>{details.model}</dd></div>}
            <div className={styles.carpeta}><dt>{t("panelSesion.carpeta")}</dt><dd>{sesion.directory}</dd></div>
          </dl>
          <p id={datosEnvioId}>{t("chat.datosEnvio")}</p>
          <p>{t("chat.datosAcceso")}</p>
        </section> : <Boton className={styles.datosMostrar} variante="enlace" tamano="sm"
          onClick={() => setDatosVisible(true)}>{t("chat.datosMostrar")}</Boton>}
        <Campo como="textarea" aria-label={t("chat.mensaje")} aria-describedby={datosVisible ? `${datosEnvioId} ${ayudaId}` : ayudaId} placeholder={t("chat.placeholder")}
          className={styles.input} value={message} onChange={event => setMessage(event.target.value)} rows={1} maxLength={4096}
          onKeyDown={event => {
            if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) {
              event.preventDefault();
              void send();
            }
          }} />
        {busy ? <Boton className={styles.send} disabled={desconectado}
          onClick={() => void chatAPI.interrumpir(projectId, id).catch(() => setError("errorInterrupcion"))}>{t("chat.detener")}</Boton>
          : <Boton className={styles.send} type="submit" variante="primario" enCurso={sending}
            disabled={desconectado || !message.trim()}>{t("chat.envio")}</Boton>}
        <p className={styles.meta} id={ayudaId}>{t("chat.teclado")}</p>
        {revisarPermiso ? <div className={styles.pending}>
          <Boton variante="enlace" tamano="sm" onClick={() => panel.current?.enfocarAccion()}>{t("chat.permiso")}</Boton>
        </div> : busy && <p role="status" className={styles.meta}>{t("chat.esperando")}</p>}
      </form>}
    </section>
    <PanelSesion sesion={sesion} ref={panel} detalles={[
      {etiqueta: t("chat.perfil"), valor: effectiveTier},
      {etiqueta: t("chat.proveedor"), valor: details?.provider},
      {etiqueta: t("chat.modelo"), valor: details?.model},
      {etiqueta: t("chat.esfuerzo"), valor: details?.effort ? etiquetaEsfuerzo(idioma, details.effort) : undefined},
      {etiqueta: t("chat.protocolo"), valor: details?.protocol},
    ]} acciones={<>
      {broadPermissions && (tier ? <Aviso tono="atencion">{t("chat.escrituraConfinada")}</Aviso> : <PermisosAmplios />)}
      {revisarPermiso && <PermisoPendiente key={approval.id} solicitud={approval}
        decidir={(requestId, decision) => chatAPI.decidir(projectId, id, requestId, decision)} />}
      {resultado && <EstadoDecision resultado={resultado} />}
      {loaded && !desconectado && canEdit && !approval && !resultado && <p>{t("chat.sinPermiso")}</p>}
      {perfil?.authProvider && <p>{t("chat.cuenta", perfil.authProvider)}</p>}
      {!canEdit && !tier && <p>{t("chat.lectura")}</p>}
    </>} />
  </div>;
}
