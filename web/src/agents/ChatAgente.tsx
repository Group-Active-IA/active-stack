import { useEffect, useEffectEvent, useId, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { EstadoDecision, PermisoPendiente, type DecisionCambio } from "../generic/chat/PermisoPendiente";
import { HerramientaPendiente, PlanPendiente, PreguntaPendiente } from "../generic/chat/SolicitudesAgente";
import { componentesMarkdown, ContextoMedia, EnlaceExternoChat, ImagenMedia, transformarUrl } from "../generic/chat/markdownSeguro";
import { ArtefactoTexto } from "../generic/chat/ArtefactoTexto";
import { useIdioma } from "../i18n/idioma";
import { etiquetaEsfuerzo } from "./modelosCodex";
import { modeloEnUso, nombreModeloEnUso } from "./modeloChat";
import { SelectorModeloChat, type OpcionesModeloChat } from "./SelectorModeloChat";
import { AnilloContexto } from "./AnilloContexto";
import { comandosFiltrados, insertarComando, MenuComandos } from "./MenuComandos";
import { insertarArchivo, MenuArchivos, useArchivos } from "./MenuArchivos";
import { MAX_IMAGEN, MAX_PAGINAS_ENTERO, MAX_PDF_ENTERO, contarPaginas, MAX_PAGINAS_IMAGEN, bytesUtf8, conAdjuntos, leerAdjunto, limitePdf, limitesTexto, paraEnviar, subidaPendiente, tokensAdjuntoPdf, tokensTexto, uploadsPara, type Adjunto, type MotivoRechazo } from "./adjuntos";
import { Miniatura } from "./Miniatura";
import { SelectorPermisos } from "./SelectorPermisos";
import { ProgresoPlanCodex, SelectorPlanCodex } from "./PlanCodex";
import { ObjetivoCodex, type EdicionObjetivo } from "./ObjetivoCodex";
import type { CambioObjetivoCodex, ObjetivoCodexEstado } from "./chatApi";
import type { ModoColaboracionCodex, PlanCodexEstado } from "./chatApi";
import { Aviso, Boton, Campo, EstadoCarga, Icono, Insignia, Pestanas } from "../ui";
import { aplicarEventos, aplicarSalidas } from "./eventosChat";
import { ErrorSubida, TurnoCambio, chatAPI, type EstadoComplementoPdf, type FalloTurno as Fallo, type MotivoFallo, type DecisionChat, type ComandoChat, type NivelPermiso, type SolicitudPendiente, type DetallesChat, type EventoChat, type ModeloInformado, type PerfilChat, type ReglasChat, type SesionChat, type TareaChat, type TrabajoChat } from "./chatApi";
import { useModo } from "../shell/modo";
import type { ClaveTexto } from "../i18n/es";
import { Transcripciones } from "./Transcripciones";
import { RevisionChat } from "./RevisionChat";
import { INSPECCIONES_CODEX, InspeccionCodex, inspeccionCodex, type TipoInspeccionCodex } from "./InspeccionCodex";
import { CambiosChat } from "./CambiosChat";
import { Seguimiento } from "./Seguimiento";
import { FalloTurno } from "./FalloTurno";
import { useDictado } from "./useDictado";
import { TarjetaSegura } from "./TarjetaSegura";
import styles from "./ChatAgente.module.css";

function recibirEstadoPlan(actual?: PlanCodexEstado, nuevo?: PlanCodexEstado) {
  return nuevo && (!actual || nuevo.revision > actual.revision) ? nuevo : actual;
}

const MAX_COLA = 5;
const TIPOS_CON_CONTENIDO = ["assistant.delta", "assistant.completed", "tool.used", "thinking", "turn.completed", "turn.failed", "turn.cancelled"];
const MOTIVOS_FALLO: readonly string[] = ["contextExceeded", "pdfRejected", "usageLimit", "rateLimited", "overloaded"];
type MensajeEnCola = {texto: string; archivos: Adjunto[]};

/** En Calmo se nombra el archivo, no toda su ruta; la ruta completa queda para Detallado. */
function nombreArchivo(ruta?: string) {
  if (!ruta) return "";
  const nombre = ruta.split(/[\/]/).filter(Boolean).at(-1);
  return nombre ? `«${nombre}»` : ruta;
}

const CLAVE_RECHAZO = {
  sensible: "adjuntos.rechazo.sensible", noAdmitido: "adjuntos.rechazo.noAdmitido", imagenGrande: "adjuntos.rechazo.imagenGrande",
  pdfGrande: "adjuntos.rechazo.pdfGrande", binario: "adjuntos.rechazo.binario", grande: "adjuntos.rechazo.grande",
  documento: "adjuntos.rechazo.documento", total: "adjuntos.rechazo.total", cantidad: "adjuntos.rechazo.cantidad", ilegible: "adjuntos.rechazo.ilegible",
  pdfSinTexto: "adjuntos.rechazo.pdfSinTexto", pdfPaginas: "adjuntos.rechazo.pdfPaginas", mensaje: "adjuntos.rechazo.mensaje",
  totalImagenes: "adjuntos.rechazo.totalImagenes", pdfTextoGrande: "adjuntos.rechazo.pdfTextoGrande",
  subidaGrande: "adjuntos.rechazo.subidaGrande", subidaNoSoportada: "adjuntos.rechazo.subidaNoSoportada", subidaFallo: "adjuntos.rechazo.subidaFallo",
} as const;

/** Lo que Claude recibe de un PDF: páginas y cómo las lee, con los tokens aproximados. */
function infoPdfAdjunto(agente: string, a: Adjunto, t: ReturnType<typeof useIdioma>["t"], numero: Intl.NumberFormat, modelo?: string, pdfListo = true): string {
  const paginas = a.paginas ?? 0;
  const conTexto = a.textoBytes !== undefined;
  if (paginas <= 0 && !conTexto) return "";
  const enteras = numero.format(paginas);
  // Sin el complemento de lectura de PDF solo recibe el texto, tenga las páginas que tenga.
  if (conTexto && !pdfListo) return t("adjuntos.infoPdfSoloTexto", agente, paginas, enteras, numero.format(tokensTexto(a.textoBytes ?? 0)));
  // Más de 100 páginas: busca en el texto completo y abre solo las páginas que necesita, así que no se estiman tokens.
  if (conTexto && paginas > MAX_PAGINAS_IMAGEN) return t("adjuntos.infoPdfMuchas", agente, enteras);
  if (paginas <= MAX_PAGINAS_ENTERO && (a.bytes ?? 0) <= MAX_PDF_ENTERO) return t("adjuntos.infoPdf", agente, paginas, enteras, numero.format(tokensAdjuntoPdf(a, modelo)));
  return t("adjuntos.infoPdfPartes", agente, enteras);
}

function DetalleHerramienta({clase, linea, diferir, children}: {
  clase: string; linea: ReactNode; diferir: boolean; children: ReactNode;
}) {
  const [abierto, setAbierto] = useState(false);
  return <details className={clase} onToggle={event => setAbierto(event.currentTarget.open)}>
    <summary>{linea}</summary>
    {(!diferir || abierto) && children}
  </details>;
}

export function ChatAgente({sesion, perfil, opciones, visible, suspendida, initialMessage, enviarAlAbrir, onSendInitial, onStop}: {
  sesion: SesionChat;
  opciones?: OpcionesModeloChat;
  perfil?: PerfilChat;
  visible: boolean;
  suspendida: boolean;
  initialMessage?: string;
  /** La persona ya confirmó el mensaje inicial (por ejemplo, abrir una fase de la fundación): se manda solo, una vez. */
  enviarAlAbrir?: boolean;
  onSendInitial: () => void;
  onStop: () => void;
}) {
  const { t, idioma } = useIdioma();
  const numero = new Intl.NumberFormat(idioma);
  const {projectId, id, agentName} = sesion;
  const logId = useId();
  const ayudaId = useId();
  const datosTituloId = useId();
  const datosEnvioId = useId();
  const estadoDictadoId = useId();
  const log = useRef<HTMLDivElement>(null);
  const raizChat = useRef<HTMLDivElement>(null);
  const cursor = useRef(0);
  const seguir = useRef(true);
  const falloRef = useRef<HTMLDivElement>(null);
  const completa = useRef(false);
  const [message, setMessage] = useState(initialMessage ?? "");
  const editorMensaje = useRef<HTMLTextAreaElement>(null);
  const [cursorMensaje, setCursorMensaje] = useState(0);
  const cursorPendiente = useRef<number | undefined>(undefined);
  const [inspeccion, setInspeccion] = useState<{tipo: TipoInspeccionCodex; version: number}>();
  const [objetivo, setObjetivo] = useState<ObjetivoCodexEstado>();
  const [edicionObjetivo, setEdicionObjetivo] = useState<EdicionObjetivo>();
  const [mostrarObjetivo, setMostrarObjetivo] = useState(false);
  const [cambiandoObjetivo, setCambiandoObjetivo] = useState(false);
  const [events, setEvents] = useState<EventoChat[]>([]);
  const [salidas, setSalidas] = useState<Record<string, EventoChat>>({});
  const [approval, setApproval] = useState<SolicitudPendiente>();
  const [resultado, setResultado] = useState<DecisionCambio>();
  // Lo último que se pidió: a una pregunta se le confirma «respuesta enviada», no «aprobación».
  const ultimoPedido = useRef<string | undefined>(undefined);
  const modo = useModo();
  const [comandos, setComandos] = useState<ComandoChat[]>([]);
  const [indiceMenu, setIndiceMenu] = useState(0);
  const [indiceArchivo, setIndiceArchivo] = useState(0);
  const [archivosCerrado, setArchivosCerrado] = useState(false);
  const [menuCerrado, setMenuCerrado] = useState(false);
  const [adjuntos, setAdjuntos] = useState<Adjunto[]>([]);
  const adjuntosBorrador = useRef(adjuntos);
  const [leyendoArchivos, setLeyendoArchivos] = useState(false);
  const leyendoArchivosRef = useRef(false);
  const [rechazo, setRechazo] = useState<{nombre: string; motivo: MotivoRechazo; limite?: number}>();
  const entrada = useRef<HTMLInputElement>(null);
  const [cola, setCola] = useState<MensajeEnCola[]>([]);
  const [falloCola, setFalloCola] = useState(false);
  const [instalado, setInstalado] = useState<string>();
  // Complemento de lectura de PDF del panel (solo Claude): sin él, Claude lee solo el texto de un PDF.
  const [complementoPdf, setComplementoPdf] = useState<EstadoComplementoPdf>();
  const [instalandoPdf, setInstalandoPdf] = useState(false);
  const [niveles, setNiveles] = useState<NivelPermiso[]>([]);
  const [modelos, setModelos] = useState<ModeloInformado[]>();
  const [nivelActual, setNivelActual] = useState<NivelPermiso>("ask");
  const [busy, setBusy] = useState(false);
  const [interrumpiendo, setInterrumpiendo] = useState(false);
  // Sondeo rápido solo mientras el agente trabaja; en reposo, espaciado para no gastar CPU.
  const activo = useRef(false);
  const [sending, setSending] = useState(false);
  const [esperandoInicio, setEsperandoInicio] = useState(false);
  const [eventosPendientes, setEventosPendientes] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [desconectado, setDesconectado] = useState(false);
  const [reintento, setReintento] = useState(0);
  const [error, setError] = useState<"error" | "errorEnvio" | "errorInterrupcion" | "errorPermisos" | "errorRedireccion" | "turnoCambio" | "errorPlan">();
  // Por qué falló el último turno (Claude lo explica) y, mientras tanto, en qué reintento va.
  const [fallo, setFallo] = useState<Fallo>();
  const [reintentando, setReintentando] = useState<{intento: number; maximo: number}>();
  const [turnoActivo, setTurnoActivo] = useState<string>();
  const [dropped, setDropped] = useState(false);
  const [ilegibles, setIlegibles] = useState(false);
  const [details, setDetails] = useState<DetallesChat>();
  const [reglas, setReglas] = useState<ReglasChat>();
  const [tareas, setTareas] = useState<TareaChat[]>();
  const [plan, setPlan] = useState<PlanCodexEstado>();
  const [cambiandoPlan, setCambiandoPlan] = useState(false);
  const solicitudPlan = useRef(false);
  const [costo, setCosto] = useState<number>();
  const [trabajos, setTrabajos] = useState<TrabajoChat[]>();
  const [contexto, setContexto] = useState<{used: number; window: number}>();
  const [guardada, setGuardada] = useState(false);
  const [conHooks, setConHooks] = useState(false);
  const [tokens, setTokens] = useState<{input: number; output: number; cacheWrite?: number; cacheRead?: number}>();
  // Compactar la conversación (Claude): en curso, o cómo terminó la última vez.
  const [compactando, setCompactando] = useState(false);
  // Claude contestó sin un documento que el modelo no pudo procesar (`turn.notice`): no es un fallo, pero hay que decirlo.
  const [medioRemovido, setMedioRemovido] = useState<string>();
  const [compactado, setCompactado] = useState<{ok: boolean; texto?: string}>();
  const canEdit = perfil?.approvals && perfil.diff;
  const revisarPermiso = canEdit && !desconectado && approval;
  const habilitarDictado = sesion.agent === "codex" && visible && !suspendida && sesion.running && loaded && !desconectado;
  const dictado = useDictado({
    habilitado: habilitarDictado, sesionId: id, idioma,
    alCompletar(texto) {
      const actual = editorMensaje.current?.value ?? message;
      const borrador = actual && !/\s$/.test(actual) ? `${actual} ${texto}` : actual + texto;
      if (bytesUtf8(conAdjuntos(borrador, adjuntos)) > limitesTexto(sesion.agent).mensaje) return false;
      setMessage(borrador);
      setIndiceMenu(0);
      setMenuCerrado(false);
      return true;
    },
    enfocar: () => editorMensaje.current?.focus(),
  });
  const parar = useEffectEvent(onStop);

  useEffect(() => {
    const stop = new AbortController();
    chatAPI.instalacion(projectId, id, stop.signal)
      .then(datos => {
        setInstalado(datos.installed && datos.tier ? datos.tier : undefined);
      })
      .catch(() => {});
    return () => stop.abort();
  }, [projectId, id]);

  // Al abrir un chat con archivos locales se consulta el complemento; mientras se descarga, se sondea hasta que termine.
  // Lo decide el controlador del agente (perfil.localFiles), no su nombre.
  const conArchivosLocales = Boolean(perfil?.localFiles);
  const necesitaComplemento = adjuntos.some(a => a.subida === "necesitaComplemento");
  const estadoComplemento = complementoPdf?.state;
  useEffect(() => {
    if (!conArchivosLocales) return;
    const stop = new AbortController();
    chatAPI.complementoPdf(stop.signal).then(setComplementoPdf).catch(() => {});
    return () => stop.abort();
  }, [conArchivosLocales, projectId, id]);
  useEffect(() => {
    if (!conArchivosLocales || estadoComplemento !== "downloading") return;
    const stop = new AbortController();
    const timer = setTimeout(() => chatAPI.complementoPdf(stop.signal).then(setComplementoPdf).catch(() => {}), 1000);
    return () => { stop.abort(); clearTimeout(timer); };
  }, [conArchivosLocales, estadoComplemento, complementoPdf]);

  // Un PDF sin texto esperaba el complemento: en cuanto está listo se sube solo, como uno normal.
  useEffect(() => {
    if (estadoComplemento !== "ready") return;
    for (const a of adjuntos.filter(x => x.subida === "necesitaComplemento")) {
      actualizarAdjunto(a.uid, {subida: "subiendo"});
      void contarPaginas(a.archivo!).then(paginas => {
        actualizarAdjunto(a.uid, {paginas});
        return subirAdjunto({...a, paginas, subida: "subiendo"});
      });
    }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [estadoComplemento, adjuntos]);

  async function instalarComplementoPdf() {
    setInstalandoPdf(true);
    try { setComplementoPdf(await chatAPI.instalarComplementoPdf()); }
    catch { setComplementoPdf(actual => ({state: "failed", reason: actual?.reason})); }
    finally { setInstalandoPdf(false); }
  }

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
            setEsperandoInicio(false);
            setError(undefined);
            setFallo(undefined);
            setMedioRemovido(undefined);
          }
          if (event.type === "turn.notice" && event.reason === "mediaRemoved") setMedioRemovido(event.text ?? "");
          if (event.type === "turn.retrying" && event.retry) setReintentando({intento: event.retry.attempt, maximo: event.retry.max});
          // Cuando llega contenido o termina el turno, el reintento ya pasó.
          else if (TIPOS_CON_CONTENIDO.includes(event.type)) setReintentando(undefined);
          if (["turn.completed", "turn.failed", "turn.cancelled"].includes(event.type)) { setBusy(false); setInterrumpiendo(false); setResultado(undefined); setReintentando(undefined); }
          if (event.type === "turn.failed") {
            setError("error");
            if (event.reason && MOTIVOS_FALLO.includes(event.reason)) {
              setFallo({motivo: event.reason as MotivoFallo, texto: event.text, resetsAt: event.resetsAt});
            } else if (event.text) setFallo({motivo: "other", texto: event.text});
          }
          if (event.type === "compact.started") { setCompactando(true); setCompactado(undefined); }
          if (event.type === "compact.finished") { setCompactando(false); setCompactado({ok: event.reason !== "failed", texto: event.text}); }
          if (["turn.completed", "turn.failed", "turn.cancelled"].includes(event.type)) setCompactando(false);
          if (event.type === "protocol.warning") setIlegibles(true);
          if (event.type === "approval.decision") setResultado(event);
          if (event.type === "approval.requested") setResultado(undefined);
        }
        // Mirror the manager's bounded replay window instead of accumulating a second unbounded transcript.
        if (next.events.length) {
          setEvents(previous => aplicarEventos(previous, next.events));
          setSalidas(previous => aplicarSalidas(previous, next.events));
        }
        if (next.busy !== undefined) { setBusy(next.busy); if (!next.busy) setInterrumpiendo(false); }
        setTurnoActivo(next.activeTurnId);
        if (next.busy || next.dropped || !next.running) setEsperandoInicio(false);
        setEventosPendientes(next.hasMore === true);
        activo.current = next.busy ?? activo.current;
        if (next.commands) setComandos(next.commands);
        setNiveles(next.permissionLevels ?? []);
        setModelos(next.models);
        setNivelActual(next.permissionMode ?? (next.readOnly ? "read" : (next.permissionLevels?.[0] ?? "ask")));
        if (next.pending) ultimoPedido.current = next.pending.kind;
        setApproval(next.pending);
        setDetails(next.details);
        setReglas(next.rules);
        setTareas(next.todos);
        if (next.planning) setPlan(actual => recibirEstadoPlan(actual, next.planning));
        actualizarObjetivo(next.goal);
        setCosto(next.costUsd);
        setTrabajos(next.jobs);
        setTokens(next.tokens);
        setContexto(next.context);
        setGuardada(next.persisted === true);
        setConHooks(next.hooks === true);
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
  }, [events, plan?.revision, visible]);

  // El fallo va al final de la conversación, justo después del mensaje al que se refiere: se lo trae a la vista.
  const hayFallo = Boolean((fallo && (error === "error" || error === "errorEnvio")) || (medioRemovido !== undefined && !busy));
  useLayoutEffect(() => {
    if (!hayFallo) return;
    seguir.current = true;
    if (log.current) log.current.scrollTop = log.current.scrollHeight;
    falloRef.current?.scrollIntoView?.({block: "nearest"});
  }, [hayFallo, fallo, medioRemovido]);

  // Al enviar desde la cola no hay un borrador asociado para limpiar o restaurar.
  async function enviarTexto(pedido: MensajeEnCola, escrito?: string) {
    const {texto, archivos} = pedido;
    setSending(true);
    setFallo(undefined);
    // El HTTP confirma el envío. El sondeo confirma que ese turno ya llegó al gestor.
    setEsperandoInicio(true);
    setError(undefined);
    try {
      const binarios = paraEnviar(archivos);
      const subidos = uploadsPara(archivos);
      await chatAPI.enviar(projectId, id, texto, binarios.length ? binarios : undefined, subidos.length ? subidos : undefined);
      seguir.current = true;
      if (escrito === undefined) setCola(actual => actual.filter(entrada => entrada !== pedido));
      else setMessage(current => current === escrito ? "" : current);
      if (initialMessage) onSendInitial();
    } catch {
      setEsperandoInicio(false);
      setError("errorEnvio");
      if (escrito === undefined) setFalloCola(true);
      else {
        setMessage(current => current || escrito);
        if (archivos.length) cambiarAdjuntos(actual => actual.length ? actual : archivos);
      }
    } finally { setSending(false); }
  }

  function cerrarFallo() {
    setFallo(undefined);
    setMedioRemovido(undefined);
    setError(actual => actual === "error" || actual === "errorEnvio" ? undefined : actual);
  }

  function cambiarAdjuntos(actualizar: (actuales: Adjunto[]) => Adjunto[]) {
    const siguientes = actualizar(adjuntosBorrador.current);
    adjuntosBorrador.current = siguientes;
    setAdjuntos(siguientes);
  }

  function actualizarAdjunto(uid: string | undefined, cambios: Partial<Adjunto>) {
    cambiarAdjuntos(actuales => actuales.map(a => a.uid === uid ? {...a, ...cambios} : a));
  }

  // El PDF de Claude se sube en cuanto se adjunta: el chat ya existe, así que no hay borrador sin chat.
  // El texto, si hay, sube primero; al terminar se descarta de la memoria.
  async function subirAdjunto(a: Adjunto) {
    try {
      let textFileId: string | undefined;
      if (a.textoExtraido) textFileId = (await chatAPI.subir(projectId, id, `${a.nombre}.txt`, "text", new Blob([a.textoExtraido], {type: "text/plain"}))).fileId;
      const {fileId} = await chatAPI.subir(projectId, id, a.nombre, "pdf", a.archivo!);
      actualizarAdjunto(a.uid, {fileId, textFileId, subida: "listo", textoExtraido: undefined});
    } catch (err) {
      actualizarAdjunto(a.uid, {subida: "error", textoExtraido: undefined});
      const motivo = err instanceof ErrorSubida ? err.motivo : "other";
      setRechazo({nombre: a.nombre, motivo: motivo === "tooLarge" ? "subidaGrande" : motivo === "unsupported" ? "subidaNoSoportada" : "subidaFallo",
        limite: err instanceof ErrorSubida ? err.limite : undefined});
    }
  }

  async function agregarArchivos(recibidos: FileList | File[], signal?: AbortSignal) {
    // Se copian ya: el selector de archivos vacía su lista apenas vuelve, antes de que termine cualquier espera.
    const lista = Array.from(recibidos);
    if (leyendoArchivosRef.current || signal?.aborted) return false;
    leyendoArchivosRef.current = true;
    setLeyendoArchivos(true);
    setRechazo(undefined);
    let agregado = false;
    try {
      // El complemento de lectura de PDF puede haber desaparecido desde que se abrió el chat (carpeta borrada):
      // se vuelve a consultar antes de leer un PDF, así no se da por listo algo que ya no está.
      let complemento = complementoPdf;
      if (conArchivosLocales && lista.some(a => a.type === "application/pdf" || a.name.toLowerCase().endsWith(".pdf"))) {
        const fresco = await chatAPI.complementoPdf(signal).catch(() => undefined);
        if (signal?.aborted) return false;
        if (fresco) { complemento = fresco; setComplementoPdf(fresco); }
      }
      for (const archivo of lista) {
        let base: Adjunto[];
        let resultado: Adjunto | MotivoRechazo;
        // Un envío o una redirección puede confirmar sus adjuntos mientras se lee el archivo.
        do {
          base = adjuntosBorrador.current;
          resultado = await leerAdjunto(archivo, base, perfil?.attachments, sesion.agent, perfil?.pdfText, complemento?.state === "ready", conArchivosLocales);
          if (signal?.aborted) return false;
        } while (base !== adjuntosBorrador.current);
        if (typeof resultado === "string") { setRechazo({nombre: archivo.name, motivo: resultado}); continue; }
        const combinados = [...base, resultado];
        const textoActual = editorMensaje.current?.value ?? message;
        if (bytesUtf8(conAdjuntos(textoActual, combinados)) > limitesTexto(sesion.agent).mensaje) {
          setRechazo({nombre: archivo.name, motivo: "mensaje"});
          continue;
        }
        cambiarAdjuntos(() => combinados);
        if (resultado.subida === "subiendo") void subirAdjunto(resultado);
        agregado = true;
      }
      return agregado;
    } finally {
      leyendoArchivosRef.current = false;
      setLeyendoArchivos(false);
    }
  }

  const [inicialEnviado, setInicialEnviado] = useState(false);
  useEffect(() => {
    if (!enviarAlAbrir || !initialMessage || inicialEnviado || !visible || !sesion.running || !loaded || desconectado || sending) return;
    setInicialEnviado(true);
    if (abrirInspeccion(initialMessage)) { onSendInitial(); return; }
    if (sesion.agent === "codex" && initialMessage.trim() === "/plan") void cambiarPlan("plan", true);
    else if (!comandoObjetivo(initialMessage)) void enviarTexto({texto: initialMessage, archivos: []}, initialMessage);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [enviarAlAbrir, initialMessage, inicialEnviado, visible, sesion.running, loaded, desconectado, sending]);

  // Mientras se instala el complemento de lectura de PDF el PDF espera: se envía cuando Claude ya puede ver sus páginas.
  const esperandoComplemento = conArchivosLocales && complementoPdf?.state === "downloading" && adjuntos.some(a => a.subida);
  // Una imagen o un PDF se pueden mandar sin texto.
  const hayQueEnviar = !leyendoArchivos && !subidaPendiente(adjuntos) && !esperandoComplemento &&
    (Boolean(message.trim()) || adjuntos.some(a => a.datos || a.fileId || a.tipo === "application/pdf")) &&
    bytesUtf8(conAdjuntos(message, adjuntos)) <= limitesTexto(sesion.agent).mensaje;

  // Redirigir un turno solo existe en Codex (ver los botones del compositor): sus adjuntos son texto o imágenes,
  // nunca un PDF subido, así que aquí no hay `uploads`.
  async function redirigir() {
    if (dictado.enCurso || !turnoActivo || sending || interrumpiendo || !hayQueEnviar || desconectado) return;
    const escrito = message;
    const adjuntosEnviados = adjuntos;
    const texto = conAdjuntos(escrito, adjuntosEnviados);
    const archivos = paraEnviar(adjuntosEnviados);
    setSending(true);
    setError(undefined);
    try {
      await chatAPI.redirigir(projectId, id, turnoActivo, texto, archivos.length ? archivos : undefined);
      seguir.current = true;
      setMessage(actual => actual === escrito ? "" : actual);
      cambiarAdjuntos(actual => actual.filter(archivo => !adjuntosEnviados.includes(archivo)));
    } catch (err) {
      setError(err instanceof TurnoCambio ? "turnoCambio" : "errorRedireccion");
    } finally {
      setSending(false);
    }
  }

  function interrumpir() {
    if (!busy || interrumpiendo) return;
    setInterrumpiendo(true);
    chatAPI.interrumpir(projectId, id).catch(() => { setInterrumpiendo(false); setError("errorInterrupcion"); });
  }
  const cancelarDictado = useEffectEvent(dictado.cancelar);
  useEffect(() => {
    if (!dictado.enCurso) return;
    const alTeclear = (event: KeyboardEvent) => {
      if (event.key !== "Escape" || event.defaultPrevented) return;
      event.preventDefault();
      event.stopPropagation();
      cancelarDictado();
    };
    window.addEventListener("keydown", alTeclear, true);
    return () => window.removeEventListener("keydown", alTeclear, true);
  }, [dictado.enCurso]);

  // Fuera del dictado, Esc interrumpe la respuesta si otro control no usó el atajo.
  const interrumpirRef = useRef(interrumpir);
  interrumpirRef.current = interrumpir;
  useEffect(() => {
    if (!visible || suspendida || !busy) return;
    const alTeclear = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !event.repeat && !event.defaultPrevented) interrumpirRef.current();
    };
    window.addEventListener("keydown", alTeclear);
    return () => window.removeEventListener("keydown", alTeclear);
  }, [visible, suspendida, busy]);

  function abrirInspeccion(texto: string) {
    const tipo = sesion.agent === "codex" ? inspeccionCodex(texto) : undefined;
    if (!tipo) return false;
    setInspeccion(actual => ({tipo, version: (actual?.version ?? 0) + 1}));
    setMessage("");
    return true;
  }

  const colaOcupada = busy || sending || esperandoInicio || eventosPendientes || !loaded || !sesion.running || desconectado || cambiandoPlan || cambiandoObjetivo;
  const modoBloqueadoPorObjetivo = cambiandoObjetivo || objetivo?.availability === "checking" || objetivo?.availability === "error" || objetivo?.goal?.status === "active";
  const planBloqueado = colaOcupada || dictado.enCurso || cola.length > 0 || modoBloqueadoPorObjetivo;

  async function cambiarPlan(modo: ModoColaboracionCodex, limpiarComando = false) {
    if (!plan?.available || planBloqueado || solicitudPlan.current) {
      setError("errorPlan");
      return;
    }
    solicitudPlan.current = true;
    setCambiandoPlan(true);
    setError(undefined);
    try {
      const estado = await chatAPI.planificar(projectId, id, modo);
      setPlan(actual => recibirEstadoPlan(actual, estado));
      if (limpiarComando) {
        setMessage(actual => actual.trim() === "/plan" ? "" : actual);
        if (initialMessage?.trim() === "/plan") onSendInitial();
      }
    } catch {
      setError("errorPlan");
    } finally {
      solicitudPlan.current = false;
      setCambiandoPlan(false);
    }
  }

  function actualizarObjetivo(nuevo?: ObjetivoCodexEstado) {
    if (nuevo) setObjetivo(actual => !actual || nuevo.revision >= actual.revision ? nuevo : actual);
  }

  function comandoObjetivo(entrada: string) {
    if (sesion.agent !== "codex") return false;
    const coincidencia = /^\/goal(?:\s+([\s\S]+))?$/.exec(entrada.trim());
    if (!coincidencia) return false;
    setMostrarObjetivo(true);
    if (coincidencia[1] || !objetivo?.goal) {
      setEdicionObjetivo({texto: coincidencia[1] ?? "", presupuesto: objetivo?.goal?.tokenBudget?.toString() ?? ""});
    }
    setMessage(actual => actual === entrada ? "" : actual);
    return true;
  }

  async function cambiarObjetivo(cambio: CambioObjetivoCodex) {
    setCambiandoObjetivo(true);
    try {
      actualizarObjetivo(await chatAPI.objetivo(projectId, id, cambio));
    } finally {
      setCambiandoObjetivo(false);
    }
  }

  function send() {
    if (dictado.enCurso || sending || solicitudPlan.current || !hayQueEnviar || !sesion.running || desconectado || !loaded) return;
    if (abrirInspeccion(message)) return;
    if (comandoObjetivo(message)) return;
    if (sesion.agent === "codex" && message.trim() === "/plan" && adjuntos.length === 0) {
      void cambiarPlan("plan", true);
      return;
    }
    // Con el agente trabajando, el mensaje espera su turno en vez de perderse.
    const texto = conAdjuntos(message, adjuntos);
    const archivos = adjuntos;
    cambiarAdjuntos(() => []);
    if (busy || esperandoInicio || eventosPendientes || cambiandoObjetivo || cola.length > 0) {
      if (cola.length < MAX_COLA) setCola(actual => [...actual, {texto, archivos}]);
      else cambiarAdjuntos(() => archivos);
      if (cola.length < MAX_COLA) setMessage("");
      return;
    }
    void enviarTexto({texto, archivos}, message);
  }

  useEffect(() => {
    const siguiente = cola[0];
    if (colaOcupada || falloCola || !siguiente) return;
    void enviarTexto(siguiente);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [colaOcupada, falloCola, cola]);

  function quitarDeLaCola(pedido: MensajeEnCola) {
    if (falloCola && cola[0] === pedido) {
      setFalloCola(false);
      setError(undefined);
    }
    setCola(actual => actual.filter(entrada => entrada !== pedido));
  }

  // Sin elección, el modelo que Claude resolvió: «Modelo: Predeterminado» no dice qué se usa de verdad.
  const nombreModelo = nombreModeloEnUso(modelos, details);
  const idModelo = modeloEnUso(modelos, details)?.resolved ?? details?.resolvedModel;
  const puedeCompactar = sesion.agent === "claude" && comandos.some(c => c.kind === "command" && c.name === "compact");
  const textoCompactado = !compactado ? undefined
    : compactado.ok ? t("chat.compactado")
      : /(not enough|no) messages/i.test(compactado.texto ?? "") ? t("chat.compactarPoco") : t("chat.compactarFallo", compactado.texto ?? "");
  // Aviso discreto cuando el contexto va casi lleno y se puede compactar.
  const pctContexto = contexto && contexto.window > 0 ? Math.min(100, Math.round(contexto.used / contexto.window * 100)) : 0;
  const comandosLocales: ComandoChat[] = sesion.agent === "codex" ? INSPECCIONES_CODEX.map(name => ({
    name, kind: "command", stack: false, description: t(`inspeccionCodex.${name}`),
  })) : [];
  const comandosDisponibles: ComandoChat[] = sesion.agent === "codex" && !comandos.some(c => c.name === "goal" && c.trigger !== "$")
    ? [...comandos, {name: "goal", kind: "command", stack: false, description: t("goal.comando")}]
    : comandos;
  const opcionesMenu = menuCerrado ? [] : comandosFiltrados([...comandosLocales, ...comandosDisponibles], message, cursorMensaje);
  const idMenu = `${logId}-menu`;
  // Menú de archivos («@ruta», solo Claude): no se abre mientras el de comandos está a la vista.
  const esClaude = sesion.agent === "claude";
  const hayMenuComandos = opcionesMenu.length > 0;
  const archivos = useArchivos(projectId, id, message, cursorMensaje, !esClaude || hayMenuComandos || archivosCerrado);
  const idArchivos = `${logId}-archivos`;
  const activoArchivo = Math.min(indiceArchivo, Math.max(archivos.length - 1, 0));
  function elegirArchivo(entrada: {path: string; dir?: boolean}) {
    const r = insertarArchivo(message, cursorMensaje, entrada.path, entrada.dir);
    setMessage(r.texto); setCursorMensaje(r.cursor); cursorPendiente.current = r.cursor;
    setIndiceArchivo(0);
  }
  function elegirComando(c: ComandoChat) {
    if (c.kind === "command" && abrirInspeccion(`/${c.name}`)) return;
    if (c.name === "goal" && c.trigger !== "$" && comandoObjetivo("/goal")) {
      setMessage("");
      setIndiceMenu(0);
      return;
    }
    const r = insertarComando(message, cursorMensaje, c);
    setMessage(r.texto); setCursorMensaje(r.cursor); cursorPendiente.current = r.cursor;
    setIndiceMenu(0);
  }
  // Devuelve el cursor a su lugar después de insertar el comando.
  useEffect(() => {
    const pos = cursorPendiente.current;
    if (pos === undefined) return;
    cursorPendiente.current = undefined;
    editorMensaje.current?.setSelectionRange(pos, pos);
  }, [message]);

  // El total incluye lo escrito y lo leído de la caché: es lo que el modelo procesó de verdad.
  const numeroTokens = new Intl.NumberFormat(idioma);
  const totalTokens = tokens ? tokens.input + tokens.output + (tokens.cacheWrite ?? 0) + (tokens.cacheRead ?? 0) : 0;
  const desgloseTokens = tokens && (tokens.cacheWrite || tokens.cacheRead)
    ? t("chat.tokensDesglose", numeroTokens.format(tokens.input), numeroTokens.format(tokens.cacheWrite ?? 0), numeroTokens.format(tokens.cacheRead ?? 0), numeroTokens.format(tokens.output))
    : undefined;
  const textoReglas = !reglas ? undefined : !reglas.present ? t("chat.reglasSin")
    : t(reglas.truncated ? "chat.reglasRecortadas" : "chat.reglasEnUso", reglas.file, String(Math.max(1, Math.round((reglas.bytes ?? 0) / 1024))));
  const decidir = (requestId: string, decision: DecisionChat) => chatAPI.decidir(projectId, id, requestId, decision);
  // Los pedidos del agente van dentro de la conversación, donde la persona está mirando.
  const pedidos = <>
    {revisarPermiso && approval.kind === "question" && <PreguntaPendiente key={approval.id} solicitud={approval}
      responder={(requestId, respuestas) => chatAPI.responder(projectId, id, requestId, respuestas)}
      rechazar={requestId => decidir(requestId, "deny")} />}
    {revisarPermiso && approval.kind === "tool" && <HerramientaPendiente key={approval.id} solicitud={approval} decidir={decidir} recordar={sesion.agent === "claude"} />}
    {revisarPermiso && approval.kind === "plan" && <PlanPendiente key={approval.id} solicitud={approval} decidir={decidir} />}
    {revisarPermiso && !approval.kind && <PermisoPendiente key={approval.id} solicitud={approval} decidir={decidir} />}
    {resultado && (ultimoPedido.current === "question" && resultado.decision === "allow"
      ? <Aviso tono="info">{t("pregunta.enviada")}</Aviso> : <EstadoDecision resultado={resultado} />)}
  </>;
  // Aviso del complemento de lectura de PDF, arriba del cuadro de mensaje.
  const textoComplemento = !conArchivosLocales || !complementoPdf?.state || complementoPdf.state === "ready" ? undefined
    : complementoPdf.state === "downloading" ? t("pdf.complemento.instalando", sesion.agentName, Math.round(complementoPdf.progress ?? 0))
    : t(`pdf.complemento.${necesitaComplemento && complementoPdf.state === "unsupported" ? "sinTextoUnsupported"
      : necesitaComplemento ? "sinTexto" : complementoPdf.state}` as "pdf.complemento.missing", sesion.agentName);
  const textoRechazo = !rechazo ? undefined
    : rechazo.motivo === "grande" || rechazo.motivo === "total" || rechazo.motivo === "mensaje"
      ? t(CLAVE_RECHAZO[rechazo.motivo], rechazo.nombre, limitesTexto(sesion.agent)[rechazo.motivo === "grande" ? "archivo" : rechazo.motivo] >> 10)
    : rechazo.motivo === "pdfGrande" ? t(CLAVE_RECHAZO.pdfGrande, rechazo.nombre, limitePdf(perfil?.pdfText) >> 20)
    : rechazo.motivo === "subidaGrande" ? t(CLAVE_RECHAZO.subidaGrande, rechazo.nombre, (rechazo.limite ?? limitePdf()) >> 20)
    : t(CLAVE_RECHAZO[rechazo.motivo], rechazo.nombre);
  const conversacion = <section className={styles.panel}>
      {!loaded && !desconectado && <EstadoCarga etiqueta={t("chat.carga")} />}
      {desconectado && <div className={styles.actions}>
        <Aviso tono="error">{t("chat.desconectado")}</Aviso>
        <Boton onClick={() => setReintento(n => n + 1)}>{t("chat.reconectar")}</Boton>
      </div>}
      {error && !(error === "error" && fallo) && <Aviso tono="error">{t(`chat.${error}`)}</Aviso>}
      {dropped && <Aviso tono="atencion">{t("chat.perdidos")}</Aviso>}
      {ilegibles && <Aviso tono="atencion">{t("chat.formatoDesconocido")}</Aviso>}
      {sesion.running && (nivelActual === "bypassPermissions" || nivelActual === "danger-full-access") &&
        <Aviso tono="atencion">{t("chat.permisos.avisoOmitir")}</Aviso>}
      {sesion.agent === "codex" && <ObjetivoCodex estado={objetivo} conectado={loaded && sesion.running && !desconectado}
        ocupado={colaOcupada || cola.length > 0} edicion={edicionObjetivo} actualizarEdicion={setEdicionObjetivo}
        mostrar={mostrarObjetivo} cerrar={() => { setMostrarObjetivo(false); setEdicionObjetivo(undefined); }} cambiar={cambiarObjetivo} />}
      <div id={logId} ref={log} className={styles.messages} role="log" aria-label={t("chat.conversacion")} tabIndex={0}
        onScroll={e => {
          const area = e.currentTarget;
          seguir.current = area.scrollHeight - area.scrollTop - area.clientHeight < 32;
        }}>
        <ContextoMedia.Provider value={{projectId, chatId: id}}><div className={styles.columna}>
          {loaded && events.length === 0 && <p className={styles.empty}>{t("chat.vacio")}</p>}
          {events.map((event, indice) => {
            if (event.type === "thinking") {
              return <details key={event.sequence} className={`${styles.pensamiento} ${event.parent ? styles.subagente : ""}`}>
                <summary>{t("chat.pensamiento")}</summary>
                <p className={styles.literal}>{event.text}</p>
              </details>;
            }
            if (event.type === "tool.used") {
              const accion = t(`chat.herramienta.${["Read", "Edit", "Write", "Glob", "Bash", "Task", "TaskCreate", "TaskUpdate", "AskUserQuestion", "Monitor", "TaskStop", "Skill", "WebSearch", "Compact", "ImageGen"].includes(event.text ?? "") ? event.text : "otra"}` as ClaveTexto);
              const salida = event.id ? salidas[event.id] : undefined;
              const etiqueta = modo === "detallado"
                ? [event.text, event.reason].filter(Boolean).join(" · ")
                : `${accion} ${nombreArchivo(event.reason)}`;
              const linea = <>
                <Icono nombre="herramienta" clase={styles.herramientaIcono} />
                {salida?.commandStatus ? t(`chat.comando.${salida.commandStatus}`) : etiqueta}
                {salida?.exitCode !== undefined && ` · ${t("chat.comando.codigo", String(salida.exitCode))}`}
                {salida?.failed && !salida.commandStatus && !salida.output && <span className={styles.salidaError}>{t("chat.herramientaFallo")}</span>}
              </>;
              const clase = `${styles.herramienta} ${event.parent ? styles.subagente : ""}`;
              if (!event.detail && !salida?.output && !salida?.images?.length && !salida?.textArtifacts?.length && !salida?.artifactUnavailable && !salida?.webSearch) return <p key={event.sequence} className={clase}>{linea}</p>;
              const diferir = sesion.agent === "codex" && Boolean(salida?.images?.length || salida?.textArtifacts?.length);
              return <DetalleHerramienta key={event.sequence} clase={`${clase} ${styles.herramientaDetalle}`}
                linea={linea} diferir={diferir}>
                {event.detail && <pre className={styles.salida} aria-label={t("chat.herramientaComando")}>{event.detail}</pre>}
                {salida?.output && <pre className={`${styles.salida} ${salida.failed ? styles.salidaError : ""}`} aria-label={t("chat.herramientaSalida")}>
                  {salida.output}{salida.truncated ? `\n${t("chat.herramientaRecortada")}` : ""}
                </pre>}
                {salida?.webSearch && (salida.webSearch.sources?.length
                  ? <ul className={styles.fuentesWeb} aria-label={t("chat.fuentesWeb")}>
                    {salida.webSearch.sources.map(({url, host, title}, index) => <li key={index}>
                      {url ? <EnlaceExternoChat href={url}>{title || host}</EnlaceExternoChat> : <span>{title || host}</span>}
                      {title && <span>{host}</span>}
                      {!url && <span>{t("chat.direccionFuenteOmitida")}</span>}
                    </li>)}
                  </ul>
                  : <p className={styles.fuentesWeb}>{t("chat.sinFuentesWeb")}</p>)}
                {salida?.images?.map((imagen, n) => <ImagenMedia key={imagen.id} id={imagen.id} projectId={projectId} chatId={id}
                  alt={t("chat.herramientaImagen", String(n + 1))}
                  anotacion={sesion.agent === "codex" && sesion.running && imagen.mime === "image/png" && perfil?.attachments?.includes("image/png")
                    ? {maxBytes: MAX_IMAGEN, adjuntar: async (file, signal) => {
                      const ok = await agregarArchivos([file], signal);
                      if (ok) editorMensaje.current?.focus();
                      return ok;
                    }}
                    : undefined} />)}
                {salida?.textArtifacts?.map(({name, text}, n) => <ArtefactoTexto key={`${name}-${n}`} nombre={name} texto={text}
                  claseVista={styles.salida} />)}
                {salida?.artifactUnavailable && <p>{t("chat.artefactoNoDisponible")}</p>}
              </DetalleHerramienta>;
            }
            if (event.type === "history.compacted") {
              return <p key={event.sequence} className={styles.compactada} role="separator" aria-label={t("chat.conversacionCompactada")}>
                <span>{t("chat.conversacionCompactada")}</span>
              </p>;
            }
            if (event.type === "edit.declined") {
              return <Aviso key={event.sequence} tono="atencion">{event.detail
                ? t("permiso.noMostradoArchivo", event.detail) : t("permiso.noMostrado")}</Aviso>;
            }
            const user = event.type === "user.message";
            const seguido = indice > 0 && events[indice - 1].type === event.type;
            return <div key={event.id ?? event.sequence} className={`${styles.message} ${event.parent ? styles.subagente : ""} ${user ? styles.user : ""} ${seguido ? styles.seguido : ""}`}>
              {!seguido && <strong className={`${styles.author} ${styles.soloLectores}`}>{user ? t("chat.usuario") : agentName}</strong>}
              <TarjetaSegura aviso={t("chat.pasoNoMostrado")}>
                {user ? <>
                  {event.reason === "steerAccepted" && <p className={styles.literal}>{t("chat.redireccionAceptada")}</p>}
                  {event.text && <p className={styles.literal}>{event.text}</p>}
                  {event.historyImage && <p className={styles.literal}>📎 {t("chat.imagenGuardada")}</p>}
                </>
                  : <Markdown skipHtml remarkPlugins={[remarkGfm]} components={componentesMarkdown} urlTransform={transformarUrl}>{event.text}</Markdown>}
              </TarjetaSegura>
            </div>;
          })}
          {busy && !revisarPermiso && events.at(-1)?.type !== "assistant.completed" && events.at(-1)?.type !== "assistant.delta" && <div className={`${styles.message} ${styles.escribiendo}`} role="status" aria-label={t("chat.escribiendo")}>
            <span /><span /><span />
          </div>}
          {plan && <ProgresoPlanCodex plan={plan} bloqueado={planBloqueado} cambiar={modo => void cambiarPlan(modo)} />}
          {(hayFallo) && <div ref={falloRef}>
          {fallo && (error === "error" || error === "errorEnvio") &&
            <FalloTurno fallo={fallo} onCerrar={cerrarFallo} />}
          {medioRemovido !== undefined && !busy && <FalloTurno fallo={{motivo: "mediaRemoved", texto: medioRemovido || undefined}} onCerrar={cerrarFallo} />}
          </div>}
          {pedidos}
        </div></ContextoMedia.Provider>
      </div>
      {inspeccion && <InspeccionCodex key={inspeccion.version} tipo={inspeccion.tipo} projectId={projectId} id={id}
        proveedor={details?.provider} modelo={nombreModelo} carpeta={sesion.directory} trabajando={busy}
        diagnosticoHabilitado={sesion.running && !desconectado}
        permiso={nivelActual === "read-only" || nivelActual === "workspace-write" || nivelActual === "danger-full-access"
          ? t(`chat.permisos.${nivelActual}`) : t("chat.proveedorSinInformar")}
        cerrar={() => { setInspeccion(undefined); editorMensaje.current?.focus(); }} />}
      {loaded && !sesion.running && <p className={styles.meta} role="status">{t("chat.terminado")}</p>}
      {/* El complemento de lectura de PDF es de todo el chat, no de un archivo: su aviso va arriba del cuadro. */}
      {loaded && sesion.running && textoComplemento && adjuntos.some(a => a.subida) && <div className={styles.avisoSobreEntrada}>
        <Aviso tono="atencion" accion={(complementoPdf?.state === "missing" || complementoPdf?.state === "failed") &&
          <Boton tamano="sm" enCurso={instalandoPdf} disabled={instalandoPdf} onClick={() => void instalarComplementoPdf()}>
            {t(complementoPdf.state === "failed" ? "pdf.complemento.reintentar" : "pdf.complemento.instalar")}</Boton>}>{textoComplemento}</Aviso>
      </div>}
      {loaded && sesion.running && <form className={styles.composer} onSubmit={event => {event.preventDefault(); send();}}
        onDragOver={event => { if (event.dataTransfer.types.includes("Files")) event.preventDefault(); }}
        onDrop={event => {
          if (!event.dataTransfer.files.length) return;
          event.preventDefault();
          void agregarArchivos(event.dataTransfer.files);
        }}>
        {opcionesMenu.length > 0 && <MenuComandos id={idMenu} lista={opcionesMenu} activo={Math.min(indiceMenu, opcionesMenu.length - 1)} alElegir={elegirComando} />}
        {archivos.length > 0 && <MenuArchivos id={idArchivos} lista={archivos} activo={activoArchivo} alElegir={elegirArchivo} />}
        {cola.length > 0 && <ul className={styles.cola} aria-label={t("chat.cola")}>
          {cola.map((pedido, i) => <li key={i}>
            <span>{pedido.texto || pedido.archivos.map(a => a.nombre).join(", ")}</span>
            {falloCola && i === 0 && <Boton variante="fantasma" tamano="sm" disabled={colaOcupada}
              onClick={() => setFalloCola(false)}>{t("chat.colaReintentar")}</Boton>}
            <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />} disabled={sending && i === 0}
              aria-label={t("chat.colaQuitar")} title={t("chat.colaQuitar")}
              onClick={() => quitarDeLaCola(pedido)} />
          </li>)}
        </ul>}
        <Campo como="textarea" ref={editorMensaje} aria-label={t("chat.mensaje")} aria-describedby={`${datosEnvioId} ${ayudaId}`} placeholder={t("chat.placeholderMaqueta")}
          className={styles.input} value={message} rows={1}
          onChange={event => {
            // El límite se cuenta en bytes UTF-8 (lo que mide el servidor), junto con los archivos adjuntos.
            if (bytesUtf8(conAdjuntos(event.target.value, adjuntos)) > limitesTexto(sesion.agent).mensaje) return;
            setMessage(event.target.value); setCursorMensaje(event.target.selectionStart); setIndiceMenu(0); setMenuCerrado(false); setIndiceArchivo(0); setArchivosCerrado(false); }}
          onSelect={event => setCursorMensaje(event.currentTarget.selectionStart)}
          onPaste={event => {
            // Excel y Word copian el texto junto con una imagen del mismo texto: si hay
            // texto, se pega el texto. Solo se adjunta cuando vienen archivos solos.
            const pegados = Array.from(event.clipboardData.files);
            if (!pegados.length || event.clipboardData.getData("text/plain")) return;
            event.preventDefault();
            void agregarArchivos(pegados);
          }}
          aria-controls={opcionesMenu.length ? idMenu : archivos.length ? idArchivos : undefined}
          aria-expanded={opcionesMenu.length || archivos.length ? true : undefined}
          aria-activedescendant={opcionesMenu.length ? `${idMenu}-${Math.min(indiceMenu, opcionesMenu.length - 1)}` : archivos.length ? `${idArchivos}-${activoArchivo}` : undefined}
          onKeyDown={event => {
            if (opcionesMenu.length) {
              const actual = Math.min(indiceMenu, opcionesMenu.length - 1);
              if (event.key === "ArrowDown") { event.preventDefault(); setIndiceMenu((actual + 1) % opcionesMenu.length); return; }
              if (event.key === "ArrowUp") { event.preventDefault(); setIndiceMenu((actual - 1 + opcionesMenu.length) % opcionesMenu.length); return; }
              if (event.key === "Tab" || (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing)) {
                event.preventDefault(); elegirComando(opcionesMenu[actual]!); return;
              }
              if (event.key === "Escape") { event.preventDefault(); setMenuCerrado(true); return; }
            } else if (archivos.length) {
              if (event.key === "ArrowDown") { event.preventDefault(); setIndiceArchivo((activoArchivo + 1) % archivos.length); return; }
              if (event.key === "ArrowUp") { event.preventDefault(); setIndiceArchivo((activoArchivo - 1 + archivos.length) % archivos.length); return; }
              if (event.key === "Tab" || (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing)) {
                event.preventDefault(); elegirArchivo(archivos[activoArchivo]!); return;
              }
              if (event.key === "Escape") { event.preventDefault(); setArchivosCerrado(true); return; }
            }
            if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) {
              event.preventDefault();
              send();
            }
          }} />
        {(adjuntos.length > 0 || rechazo) && <div className={styles.adjuntos}>
          <ul aria-label={t("adjuntos.titulo")}>
            {adjuntos.map((a, i) => {
              return <li key={`${i}-${a.nombre}`}>
                {a.archivo && a.tipo?.startsWith("image/") && <Miniatura archivo={a.archivo} />}
                <span className={styles.adjuntoNombre}>{a.nombre}</span>
                {a.subida && <span className={styles.infoPdf} role="status">{(esperandoComplemento && a.subida !== "error" && a.subida !== "necesitaComplemento"
                  ? [a.paginas ? t("adjuntos.paginas", a.paginas, numero.format(a.paginas)) : "", t("adjuntos.esperandoComplemento")]
                  : [infoPdfAdjunto(sesion.agentName, a, t, numero, idModelo, !complementoPdf || complementoPdf.state === "ready"), t(`adjuntos.subida.${a.subida}`)]).filter(Boolean).join(" · ")}</span>}
                <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />}
                  aria-label={t("adjuntos.quitar", a.nombre)} title={t("adjuntos.quitar", a.nombre)}
                  disabled={leyendoArchivos}
                  onClick={() => cambiarAdjuntos(actual => actual.filter(x => x !== a))} />
              </li>;
            })}
            {/* Lo que no se pudo adjuntar queda en la misma lista, en rojo, con el motivo. */}
            {rechazo && <li className={styles.adjRechazo}>
              {rechazo.nombre && <span className={styles.adjuntoNombre}>{rechazo.nombre}</span>}
              <span className={styles.infoPdf} role="alert">{textoRechazo}</span>
              <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />}
                aria-label={t("adjuntos.cerrarAviso")} title={t("adjuntos.cerrarAviso")} onClick={() => setRechazo(undefined)} />
            </li>}
          </ul>
          {adjuntos.some(a => a.tipo === "application/pdf" && !a.datos && !a.subida) && <p>{t("adjuntos.avisoPdfTexto")}</p>}
        </div>}
        <input ref={entrada} type="file" multiple hidden aria-label={t("adjuntos.elegir")}
          onChange={event => { if (event.target.files) void agregarArchivos(event.target.files); event.target.value = ""; }} />
        <div className={styles.fila}>
          <Boton tamano="sm" className={styles.chipBoton} icono={<Icono nombre="clip" />} disabled={desconectado}
            enCurso={leyendoArchivos} aria-label={t("adjuntos.boton")} title={t("adjuntos.boton")}
            onClick={() => entrada.current?.click()}><span className={styles.chipEtiqueta}>{t("adjuntos.boton")}</span></Boton>
          {leyendoArchivos && <span role="status">{t("adjuntos.leyendo")}</span>}
          {sesion.agent === "codex" && <>
            <Boton tamano="sm" className={styles.chipBoton} disabled={!habilitarDictado || dictado.estado === "preparandoPaquete" || (dictado.enCurso && dictado.estado !== "escuchando")}
              onClick={dictado.estado === "escuchando" ? dictado.terminar : () => void dictado.iniciar()}>
              {t(dictado.enCurso ? "dictado.terminar" : "dictado.iniciar")}
            </Boton>
            {dictado.enCurso && <Boton tamano="sm" variante="fantasma" onClick={dictado.cancelar}>{t("dictado.cancelar")}</Boton>}
          </>}
          <SelectorModeloChat projectId={projectId} id={id} agente={sesion.agent} detalles={details} opciones={opciones} informados={modelos} bloqueado={desconectado} activo={visible && !suspendida && !desconectado} />
          {niveles.length > 1 && <SelectorPermisos projectId={projectId} id={id} niveles={niveles} actual={nivelActual}
            bloqueado={desconectado || modoBloqueadoPorObjetivo} alCambiar={setNivelActual} alFallar={() => setError("errorPermisos")} />}
          {plan && <SelectorPlanCodex plan={plan} bloqueado={planBloqueado} cambiar={modo => void cambiarPlan(modo)} />}
          {busy && sesion.agent === "codex" && <>
            <Boton tamano="sm" type="submit" disabled={desconectado || sending || !hayQueEnviar || cola.length >= MAX_COLA}>{t("chat.encolar")}</Boton>
            {turnoActivo && <Boton tamano="sm" disabled={dictado.enCurso || desconectado || sending || !hayQueEnviar || interrumpiendo}
              onClick={() => void redirigir()}>{t("chat.redirigir")}</Boton>}
          </>}
          {puedeCompactar && <AnilloContexto pct={pctContexto} conocido={Boolean(contexto && contexto.window > 0)} compactando={compactando}
            bloqueado={desconectado || busy || sending || esperandoInicio || !sesion.running}
            alCompactar={() => void enviarTexto({texto: "/compact", archivos: []})} />}
          {busy ? <Boton className={styles.send} disabled={desconectado || interrumpiendo} title={t("chat.detenerAtajo")}
            onClick={interrumpir}>{interrumpiendo ? t("chat.interrumpiendo") : t("chat.detener")}</Boton>
            : <Boton className={styles.send} type="submit" variante="primario" enCurso={sending}
              disabled={desconectado || cambiandoPlan || !hayQueEnviar || dictado.enCurso}>{t("chat.envio")}</Boton>}
        </div>
        {dictado.estado !== "inactivo" && <p id={estadoDictadoId} role="status" className={styles.meta}>{t(`dictado.${dictado.estado}`)}</p>}
        {dictado.ofrecerPaquete && <Boton tamano="sm" className={styles.chipBoton} disabled={!habilitarDictado}
          aria-describedby={estadoDictadoId} onClick={() => void dictado.prepararPaquete()}>{t("dictado.activarPaquete")}</Boton>}
        {plan?.mode === "plan" && <p role="note" className={styles.meta}>{t("chat.planSoloLectura")}</p>}
        <p className={styles.soloLectores} id={ayudaId}>{t("chat.teclado")}</p>
        {busy && !revisarPermiso && <p role="status" className={styles.meta}>
          {reintentando ? t("chat.reintentando", reintentando.intento, reintentando.maximo) : t("chat.esperando")}</p>}
        <div className={styles.pie}>
        <details className={styles.datos}>
          <summary id={datosTituloId}>{t("chat.datosTitulo")}</summary>
          <dl>
            <div><dt>{t("panelSesion.agente")}</dt><dd>{agentName}</dd></div>
            <div><dt>{t("chat.proveedor")}</dt><dd>{details?.provider || t("chat.proveedorSinInformar")}</dd></div>
            {nombreModelo && <div><dt>{t("chat.modelo")}</dt><dd>{nombreModelo}</dd></div>}
            {textoReglas && <div><dt>{t("chat.reglas")}</dt><dd>{textoReglas}</dd></div>}
            <div className={styles.carpeta}><dt>{t("panelSesion.carpeta")}</dt><dd>{sesion.directory}</dd></div>
          </dl>
          <p id={datosEnvioId}>{t("chat.datosEnvio")}</p>
          {adjuntos.length > 0 && <p role="note">{t("adjuntos.aviso", details?.provider ?? t("chat.proveedorSinInformar"))}</p>}
          <p>{t("chat.datosAcceso")}</p>
        </details>
        {guardada && <Insignia tono="info">{t(sesion.agent === "codex" ? "sesiones.chatGuardadoCodex" : "sesiones.chatGuardado")}</Insignia>}
        {conHooks && <Insignia tono="atencion">{t("sesiones.chatHooks")}</Insignia>}
        {puedeCompactar && (compactando || textoCompactado) && <span role="status" className={styles.meta}>{compactando ? t("chat.compactando") : textoCompactado}</span>}
        </div>
      </form>}
    </section>;
  const detallesSesion = <dl className={styles.detallesSesion}>
    {[
      {etiqueta: t("chat.proveedor"), valor: details?.provider},
      {etiqueta: t("chat.modelo"), valor: nombreModelo},
      {etiqueta: t("chat.reglas"), valor: textoReglas},
      {etiqueta: t("chat.esfuerzo"), valor: details?.effort ? etiquetaEsfuerzo(idioma, details.effort)
        : details?.defaultEffort ? t("chat.predeterminadoCon", etiquetaEsfuerzo(idioma, details.defaultEffort)) : undefined},
      {etiqueta: t("chat.protocolo"), valor: details?.protocol},
      {etiqueta: t("chat.instalado"), valor: instalado ? t(`chat.tier.${instalado}` as ClaveTexto) : undefined},
      {etiqueta: t("panelSesion.carpeta"), valor: sesion.directory},
    ].map(({etiqueta, valor}) => valor && <div key={etiqueta}><dt>{etiqueta}</dt><dd>{valor}</dd></div>)}
    {perfil?.authProvider && <p>{t("chat.cuenta", perfil.authProvider)}</p>}
    {!canEdit && <p>{t("chat.lectura")}</p>}
  </dl>;

  // La conversación nunca se oculta (perdería su estado). El inspector, con sus pestañas, solo en modo Detallado.
  // El chat ocupa lo que queda de la ventana debajo de lo que tenga arriba (título, pestañas, datos en Detallado),
  // sin reservar un alto fijo: así no sobra un vacío ni la página hace su propio scroll.
  useLayoutEffect(() => {
    const raiz = raizChat.current;
    if (!raiz || !visible) return;
    const medir = () => {
      // Posición en el documento, no en la ventana: si no, al desplazar la página el chat crece y se puede seguir bajando.
      const libre = Math.round(window.innerHeight - (raiz.getBoundingClientRect().top + window.scrollY) - 40);
      const valor = `${Math.max(libre, 320)}px`;
      if (raiz.style.getPropertyValue("--alto-chat") !== valor) raiz.style.setProperty("--alto-chat", valor);
    };
    medir();
    window.addEventListener("resize", medir);
    const observador = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(medir);
    if (raiz.parentElement) observador?.observe(raiz.parentElement);
    return () => { window.removeEventListener("resize", medir); observador?.disconnect(); };
  }, [visible]);
  return <div hidden={!visible} className={styles.chat} ref={raizChat}>
    <div className={styles.principal}>
      {modo === "detallado" && <ul className={styles.datosDetalle} aria-label={t("chat.datosSesion")}>
        <li>{`${t("chat.chipModelo")}: ${nombreModelo ?? t("sesiones.predeterminado")}`}</li>
        <li title={contexto && contexto.window > 0 ? t("chat.datoContextoDetalle", numeroTokens.format(contexto.used), numeroTokens.format(contexto.window)) : t("chat.datoContextoMotivo")}>{contexto && contexto.window > 0 ? t("chat.datoContextoUsado", Math.min(100, Math.round(contexto.used / contexto.window * 100))) : t("chat.datoContexto")}</li>
        <li title={desgloseTokens ?? t("chat.datoTokensNota")}>{tokens ? t("chat.datoTokens", numeroTokens.format(totalTokens)) : t("chat.datoSinTokens")}</li>
        {costo !== undefined && <li>{t("chat.datoCosto", new Intl.NumberFormat(idioma, {style: "currency", currency: "USD", maximumFractionDigits: 4}).format(costo))}</li>}
      </ul>}
      {conversacion}
    </div>
    {modo === "detallado" && <aside className={styles.inspector} aria-label={t("chat.inspector")}>
      <Pestanas etiqueta={t("chat.inspector")} pestanas={[
        {id: "cambios", etiqueta: t("inspector.cambios"), contenido: <CambiosChat projectId={projectId} id={id} trabajando={busy} />},
        {id: "todo", etiqueta: t("inspector.todo"), contenido: <Seguimiento agente={sesion.agent} parte="todo" tareas={tareas} />},
        {id: "agentes", etiqueta: t("inspector.agentes"), contenido: <Seguimiento agente={sesion.agent} parte="agentes" trabajos={trabajos} informaSubagentes={perfil?.subagents} />},
        {id: "jobs", etiqueta: t("inspector.jobs"), contenido: <Seguimiento agente={sesion.agent} parte="jobs" trabajos={trabajos} />},
        {id: "revision", etiqueta: t("inspector.revision"), contenido: <RevisionChat projectId={projectId} id={id} trabajando={busy} />},
        {id: "sesion", etiqueta: t("inspector.sesion"), contenido: <>{detallesSesion}<Seguimiento agente={sesion.agent} parte="costo" costo={costo} /></>},
        ...(sesion.agent === "claude" ? [{id: "anteriores", etiqueta: t("inspector.anteriores"), contenido: <Transcripciones projectId={projectId} />}] : []),
      ]} />
    </aside>}
  </div>;
}
