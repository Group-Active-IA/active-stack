import { useEffect, useEffectEvent, useId, useLayoutEffect, useRef, useState } from "react";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { EstadoDecision, PermisoPendiente, type DecisionCambio } from "../generic/chat/PermisoPendiente";
import { HerramientaPendiente, PreguntaPendiente } from "../generic/chat/SolicitudesAgente";
import { useIdioma } from "../i18n/idioma";
import { etiquetaEsfuerzo } from "./modelosCodex";
import { SelectorModeloChat, type OpcionesModeloChat } from "./SelectorModeloChat";
import { PanelSesion, type ControlPanelSesion } from "../screens/PanelSesion";
import { GrillaBloques } from "../grilla/GrillaBloques";
import { comandosFiltrados, MenuComandos } from "./MenuComandos";
import { conAdjuntos, leerAdjunto, type Adjunto, type MotivoRechazo } from "./adjuntos";
import { SelectorPermisos } from "./SelectorPermisos";
import { Aviso, Boton, Campo, EstadoCarga, Icono } from "../ui";
import { chatAPI, type ComandoChat, type NivelPermiso, type SolicitudPendiente, type DetallesChat, type EventoChat, type PerfilChat, type ReglasChat, type SesionChat, type TareaChat, type TrabajoChat } from "./chatApi";
import { useModo } from "../shell/modo";
import { SelectorModo } from "../shell/SelectorModo";
import type { ClaveTexto } from "../i18n/es";
import { Transcripciones } from "./Transcripciones";
import { CambiosChat } from "./CambiosChat";
import { Seguimiento } from "./Seguimiento";
import { TarjetaSegura } from "./TarjetaSegura";
import styles from "./ChatAgente.module.css";

const MAX_COLA = 5;

const CLAVE_RECHAZO = {
  sensible: "adjuntos.rechazo.sensible", binario: "adjuntos.rechazo.binario", grande: "adjuntos.rechazo.grande",
  total: "adjuntos.rechazo.total", cantidad: "adjuntos.rechazo.cantidad", ilegible: "adjuntos.rechazo.ilegible",
} as const;

const componentesMarkdown: Components = {
  img: ({alt}) => <span>{alt}</span>,
  a: ({href, children}) => href && /^https?:\/\//i.test(href)
    ? <a href={href} target="_blank" rel="noreferrer">{children}</a>
    : <span>{children}</span>,
};

export function ChatAgente({sesion, perfil, opciones, visible, suspendida, initialMessage, onSendInitial, onStop}: {
  sesion: SesionChat;
  opciones?: OpcionesModeloChat;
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
  const [approval, setApproval] = useState<SolicitudPendiente>();
  const [resultado, setResultado] = useState<DecisionCambio>();
  const modo = useModo();
  const [comandos, setComandos] = useState<ComandoChat[]>([]);
  const [indiceMenu, setIndiceMenu] = useState(0);
  const [menuCerrado, setMenuCerrado] = useState(false);
  const [adjuntos, setAdjuntos] = useState<Adjunto[]>([]);
  const [rechazo, setRechazo] = useState<{nombre: string; motivo: MotivoRechazo}>();
  const entrada = useRef<HTMLInputElement>(null);
  const [cola, setCola] = useState<string[]>([]);
  const [instalado, setInstalado] = useState<string>();
  const [sinPdf, setSinPdf] = useState(false);
  const [niveles, setNiveles] = useState<NivelPermiso[]>([]);
  const [nivelActual, setNivelActual] = useState<NivelPermiso>("ask");
  const [busy, setBusy] = useState(false);
  // Sondeo rápido solo mientras el agente trabaja; en reposo, espaciado para no gastar CPU.
  const activo = useRef(false);
  const [sending, setSending] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [desconectado, setDesconectado] = useState(false);
  const [reintento, setReintento] = useState(0);
  const [error, setError] = useState<"error" | "errorEnvio" | "errorInterrupcion" | "errorPermisos">();
  const [dropped, setDropped] = useState(false);
  const [ilegibles, setIlegibles] = useState(false);
  const [details, setDetails] = useState<DetallesChat>();
  const [reglas, setReglas] = useState<ReglasChat>();
  const [tareas, setTareas] = useState<TareaChat[]>();
  const [costo, setCosto] = useState<number>();
  const [trabajos, setTrabajos] = useState<TrabajoChat[]>();
  const [datosVisible, setDatosVisible] = useState(true);
  const canEdit = perfil?.approvals && perfil.diff;
  const revisarPermiso = canEdit && !desconectado && approval;
  const parar = useEffectEvent(onStop);

  useEffect(() => {
    const stop = new AbortController();
    chatAPI.instalacion(projectId, id, stop.signal)
      .then(datos => {
        setInstalado(datos.installed && datos.tier ? datos.tier : undefined);
        setSinPdf(datos.pdfReader === false);
      })
      .catch(() => {});
    return () => stop.abort();
  }, [projectId, id]);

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
            activo.current = true;
            setBusy(true);
            setError(undefined);
          }
          if (["turn.completed", "turn.failed", "turn.cancelled"].includes(event.type)) setBusy(false);
          if (event.type === "turn.failed") setError("error");
          if (event.type === "protocol.warning") setIlegibles(true);
          if (event.type === "approval.decision") setResultado(event);
          if (event.type === "approval.requested") setResultado(undefined);
        }
        const messages = next.events.filter(event => event.type === "user.message" || event.type === "assistant.completed" || event.type === "tool.used");
        // Mirror the manager's bounded replay window instead of accumulating a second unbounded transcript.
        if (messages.length) setEvents(previous => [...previous, ...messages].slice(-1024));
        if (next.busy !== undefined) setBusy(next.busy);
        activo.current = next.busy ?? activo.current;
        if (next.commands) setComandos(next.commands);
        setNiveles(next.permissionLevels ?? []);
        setNivelActual(next.permissionMode ?? (next.readOnly ? "read" : (next.permissionLevels?.[0] ?? "ask")));
        setApproval(next.pending);
        setDetails(next.details);
        setReglas(next.rules);
        setTareas(next.todos);
        setCosto(next.costUsd);
        setTrabajos(next.jobs);
        if (next.dropped) setDropped(true);
        setDesconectado(false);
        if (next.hasMore) timer = setTimeout(() => void poll(), 0);
        else {
          setLoaded(true);
          if (next.running) timer = setTimeout(() => void poll(), activo.current ? 350 : 1500);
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
  }, [events, visible]);

  async function enviarTexto(texto: string, escrito = texto, archivos: Adjunto[] = []) {
    setSending(true);
    setError(undefined);
    try {
      await chatAPI.enviar(projectId, id, texto);
      seguir.current = true;
      setMessage(current => current === escrito ? "" : current);
      if (initialMessage) onSendInitial();
    } catch {
      setError("errorEnvio");
      setMessage(current => current || escrito);
      if (archivos.length) setAdjuntos(actual => actual.length ? actual : archivos);
    } finally { setSending(false); }
  }

  async function agregarArchivos(lista: FileList | File[]) {
    setRechazo(undefined);
    let actuales = adjuntos;
    for (const archivo of Array.from(lista)) {
      const resultado = await leerAdjunto(archivo, actuales);
      if (typeof resultado === "string") { setRechazo({nombre: archivo.name, motivo: resultado}); continue; }
      actuales = [...actuales, resultado];
      setAdjuntos(actuales);
    }
  }

  function send() {
    if (sending || !message.trim() || !sesion.running || desconectado || !loaded) return;
    // Con el agente trabajando, el mensaje espera su turno en vez de perderse.
    const texto = conAdjuntos(message, adjuntos);
    const archivos = adjuntos;
    setAdjuntos([]);
    if (busy) {
      if (cola.length < MAX_COLA) setCola(actual => [...actual, texto]);
      setMessage("");
      return;
    }
    void enviarTexto(texto, message, archivos);
  }

  useEffect(() => {
    if (busy || sending || !cola.length || !loaded || !sesion.running || desconectado) return;
    const [siguiente, ...resto] = cola;
    setCola(resto);
    void enviarTexto(siguiente);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [busy, sending, cola, loaded, desconectado, sesion.running]);

  const opcionesMenu = menuCerrado ? [] : comandosFiltrados(comandos, message);
  const idMenu = `${logId}-menu`;
  function elegirComando(c: ComandoChat) {
    setMessage(`/${c.name} `);
    setIndiceMenu(0);
  }

  const textoReglas = !reglas ? undefined : !reglas.present ? t("chat.reglasSin")
    : t(reglas.truncated ? "chat.reglasRecortadas" : "chat.reglasEnUso", reglas.file, String(Math.max(1, Math.round((reglas.bytes ?? 0) / 1024))));
  const conversacion = <section className={styles.panel}>
      {!loaded && !desconectado && <EstadoCarga etiqueta={t("chat.carga")} />}
      {desconectado && <div className={styles.actions}>
        <Aviso tono="error">{t("chat.desconectado")}</Aviso>
        <Boton onClick={() => setReintento(n => n + 1)}>{t("chat.reconectar")}</Boton>
      </div>}
      {error && <Aviso tono="error">{t(`chat.${error}`)}</Aviso>}
      {dropped && <Aviso tono="atencion">{t("chat.perdidos")}</Aviso>}
      {ilegibles && <Aviso tono="atencion">{t("chat.formatoDesconocido")}</Aviso>}
      <div id={logId} ref={log} className={styles.messages} role="log" aria-label={t("chat.conversacion")} tabIndex={0}
        onScroll={e => {
          const area = e.currentTarget;
          seguir.current = area.scrollHeight - area.scrollTop - area.clientHeight < 32;
        }}>
        {loaded && events.length === 0 && <p className={styles.empty}>{t("chat.vacio")}</p>}
        {events.map((event, indice) => {
          if (event.type === "tool.used") {
            const accion = t(`chat.herramienta.${["Read", "Edit", "Write", "Glob", "Bash", "Task", "TaskCreate", "TaskUpdate"].includes(event.text ?? "") ? event.text : "otra"}` as ClaveTexto);
            return <p key={event.sequence} className={styles.herramienta}>
              <Icono nombre="herramienta" clase={styles.herramientaIcono} />
              {modo === "detallado" ? `${event.text} · ${event.reason ?? ""}` : `${accion} ${event.reason ?? ""}`}
            </p>;
          }
          const user = event.type === "user.message";
          const seguido = indice > 0 && events[indice - 1].type === event.type;
          return <div key={event.sequence} className={`${styles.message} ${user ? styles.user : ""} ${seguido ? styles.seguido : ""}`}>
            {!seguido && <strong className={styles.author}>{user ? t("chat.usuario") : agentName}</strong>}
            <TarjetaSegura aviso={t("chat.pasoNoMostrado")}>
              {user ? <p className={styles.literal}>{event.text}</p>
                : <Markdown skipHtml remarkPlugins={[remarkGfm]} components={componentesMarkdown}>{event.text}</Markdown>}
            </TarjetaSegura>
          </div>;
        })}
        {busy && events.at(-1)?.type !== "assistant.completed" && <div className={`${styles.message} ${styles.escribiendo}`} role="status" aria-label={t("chat.escribiendo")}>
          <span /><span /><span />
        </div>}
      </div>
      {loaded && !sesion.running && <p className={styles.meta} role="status">{t("chat.terminado")}</p>}
      {loaded && sesion.running && <form className={styles.composer} onSubmit={event => {event.preventDefault(); send();}}
        onDragOver={event => { if (event.dataTransfer.types.includes("Files")) event.preventDefault(); }}
        onDrop={event => {
          if (!event.dataTransfer.files.length) return;
          event.preventDefault();
          void agregarArchivos(event.dataTransfer.files);
        }}>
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
            {textoReglas && <div><dt>{t("chat.reglas")}</dt><dd>{textoReglas}</dd></div>}
            <div className={styles.carpeta}><dt>{t("panelSesion.carpeta")}</dt><dd>{sesion.directory}</dd></div>
          </dl>
          <p id={datosEnvioId}>{t("chat.datosEnvio")}</p>
          <p>{t("chat.datosAcceso")}</p>
        </section> : <Boton className={styles.datosMostrar} variante="enlace" tamano="sm"
          onClick={() => setDatosVisible(true)}>{t("chat.datosMostrar")}</Boton>}
        {opcionesMenu.length > 0 && <MenuComandos id={idMenu} lista={opcionesMenu} activo={Math.min(indiceMenu, opcionesMenu.length - 1)} alElegir={elegirComando} />}
        <Campo como="textarea" aria-label={t("chat.mensaje")} aria-describedby={datosVisible ? `${datosEnvioId} ${ayudaId}` : ayudaId} placeholder={t("chat.placeholder")}
          className={styles.input} value={message} rows={1} maxLength={16000}
          onChange={event => { setMessage(event.target.value); setIndiceMenu(0); setMenuCerrado(false); }}
          aria-controls={opcionesMenu.length ? idMenu : undefined} aria-expanded={opcionesMenu.length ? true : undefined}
          aria-activedescendant={opcionesMenu.length ? `${idMenu}-${Math.min(indiceMenu, opcionesMenu.length - 1)}` : undefined}
          onKeyDown={event => {
            if (opcionesMenu.length) {
              const actual = Math.min(indiceMenu, opcionesMenu.length - 1);
              if (event.key === "ArrowDown") { event.preventDefault(); setIndiceMenu((actual + 1) % opcionesMenu.length); return; }
              if (event.key === "ArrowUp") { event.preventDefault(); setIndiceMenu((actual - 1 + opcionesMenu.length) % opcionesMenu.length); return; }
              if (event.key === "Tab" || (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing)) {
                event.preventDefault(); elegirComando(opcionesMenu[actual]!); return;
              }
              if (event.key === "Escape") { event.preventDefault(); setMenuCerrado(true); return; }
            }
            if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) {
              event.preventDefault();
              send();
            }
          }} />
        {adjuntos.length > 0 && <div className={styles.adjuntos}>
          <ul aria-label={t("adjuntos.titulo")}>
            {adjuntos.map(a => <li key={a.nombre}>
              <span>{a.nombre}</span>
              <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />}
                aria-label={t("adjuntos.quitar", a.nombre)} title={t("adjuntos.quitar", a.nombre)}
                onClick={() => setAdjuntos(actual => actual.filter(x => x !== a))} />
            </li>)}
          </ul>
          <p role="note">{t("adjuntos.aviso", details?.provider ?? t("chat.proveedorSinInformar"))}</p>
        </div>}
        {rechazo && <Aviso tono="atencion">{t(CLAVE_RECHAZO[rechazo.motivo], rechazo.nombre)}</Aviso>}
        <input ref={entrada} type="file" multiple hidden aria-label={t("adjuntos.elegir")}
          onChange={event => { if (event.target.files) void agregarArchivos(event.target.files); event.target.value = ""; }} />
        <Boton tamano="sm" icono={<Icono nombre="mas" />} disabled={desconectado} onClick={() => entrada.current?.click()}>{t("adjuntos.boton")}</Boton>
        {cola.length > 0 && <ul className={styles.cola} aria-label={t("chat.cola")}>
          {cola.map((texto, i) => <li key={i}>
            <span>{texto}</span>
            <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />}
              aria-label={t("chat.colaQuitar")} title={t("chat.colaQuitar")}
              onClick={() => setCola(actual => actual.filter((_, j) => j !== i))} />
          </li>)}
        </ul>}
        {busy ? <Boton className={styles.send} disabled={desconectado}
          onClick={() => void chatAPI.interrumpir(projectId, id).catch(() => setError("errorInterrupcion"))}>{t("chat.detener")}</Boton>
          : <Boton className={styles.send} type="submit" variante="primario" enCurso={sending}
            disabled={desconectado || !message.trim()}>{t("chat.envio")}</Boton>}
        {niveles.length > 1 && <SelectorPermisos projectId={projectId} id={id} niveles={niveles} actual={nivelActual}
          bloqueado={desconectado} alCambiar={setNivelActual} alFallar={() => setError("errorPermisos")} />}
        <SelectorModo />
        <SelectorModeloChat projectId={projectId} id={id} agente={sesion.agent} detalles={details} opciones={opciones} bloqueado={desconectado} />
        <p className={styles.meta} id={ayudaId}>{t("chat.teclado")}</p>
        {revisarPermiso ? <div className={styles.pending}>
          <Boton variante="enlace" tamano="sm" onClick={() => panel.current?.enfocarAccion()}>{t("chat.permiso")}</Boton>
        </div> : busy && <p role="status" className={styles.meta}>{t("chat.esperando")}</p>}
      </form>}
    </section>;
  const detallesSesion = <PanelSesion sesion={sesion} ref={panel} sinIdentidad detalles={[
      // El proveedor y el modelo ya están en «Qué datos recibe»; si se cierra ese aviso, se muestran acá.
      {etiqueta: t("chat.proveedor"), valor: datosVisible ? undefined : details?.provider},
      {etiqueta: t("chat.modelo"), valor: datosVisible ? undefined : details?.model},
      {etiqueta: t("chat.reglas"), valor: datosVisible ? undefined : textoReglas},
      {etiqueta: t("chat.esfuerzo"), valor: details?.effort ? etiquetaEsfuerzo(idioma, details.effort) : undefined},
      {etiqueta: t("chat.protocolo"), valor: details?.protocol},
      {etiqueta: t("chat.instalado"), valor: instalado ? t(`chat.tier.${instalado}` as ClaveTexto) : undefined},
    ]} acciones={<>
      {revisarPermiso && approval.kind === "question" && <PreguntaPendiente key={approval.id} solicitud={approval}
        responder={(requestId, respuestas) => chatAPI.responder(projectId, id, requestId, respuestas)}
        rechazar={requestId => chatAPI.decidir(projectId, id, requestId, "deny")} />}
      {revisarPermiso && approval.kind === "tool" && <HerramientaPendiente key={approval.id} solicitud={approval}
        decidir={(requestId, decision) => chatAPI.decidir(projectId, id, requestId, decision)} />}
      {revisarPermiso && !approval.kind && <PermisoPendiente key={approval.id} solicitud={approval}
        decidir={(requestId, decision) => chatAPI.decidir(projectId, id, requestId, decision)} />}
      {resultado && <EstadoDecision resultado={resultado} />}
      {loaded && !desconectado && canEdit && !approval && !resultado && <p>{t("chat.sinPermiso")}</p>}
      {perfil?.authProvider && <p>{t("chat.cuenta", perfil.authProvider)}</p>}
      {!canEdit && <p>{t("chat.lectura")}</p>}
      {sinPdf && sesion.agent === "claude" && <p>{t("chat.sinPdf")}</p>}
    </>} />;

  // La conversación nunca se oculta (perdería su estado); el panel de la sesión sí,
  // salvo con un permiso pendiente: la decisión tiene que seguir a la vista.
  return <div hidden={!visible}>
    <GrillaBloques clave={`active-stack.grilla.chat.${projectId}`} bloques={[
      { id: "conversacion", titulo: t("chat.conversacion"), contenido: conversacion, ancho: 8 },
      { id: "sesion", titulo: t("panelSesion.panel"), contenido: detallesSesion, ancho: 4,
        ocultable: true, siempreVisible: Boolean(revisarPermiso) },
      ...(modo === "detallado" ? [{ id: "seguimiento", titulo: t("seguimiento.titulo"), ancho: 4, ocultable: true,
        contenido: <Seguimiento agente={sesion.agent} tareas={tareas} costo={costo} trabajos={trabajos} /> },
        { id: "cambios", titulo: t("cambios.titulo"), ancho: 4, ocultable: true,
        contenido: <CambiosChat projectId={projectId} id={id} trabajando={busy} /> },
        ...(sesion.agent === "claude" ? [{ id: "transcripciones", titulo: t("transcripciones.titulo"), ancho: 4, ocultable: true,
          contenido: <Transcripciones projectId={projectId} /> }] : [])] : []),
    ]} />
  </div>;
}
