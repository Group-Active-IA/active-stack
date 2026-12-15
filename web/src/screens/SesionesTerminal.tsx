import { useEffect, useId, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { fetchAPI } from "../generic/api";
import { claveIdentidadTrabajo, type TrabajoDatos } from "./Trabajo";
import { ObjetivoSesion } from "./ObjetivoSesion";
import { borrarObjetivo, leerObjetivo } from "./preferenciasGUI";
import { etiquetaEsfuerzo, OpcionesChatCodex, useCatalogoCodex } from "../agents/modelosCodex";
import { CalendarioCodex } from "./CalendarioCodex";
import { SelectorModo } from "../shell/SelectorModo";
import { CambiarModelo } from "./CambiarModelo";
import { useCatalogoTerminal } from "./useCatalogoTerminal";
import { ChatAgente } from "../agents/ChatAgente";
import { nombreDeModelo } from "../agents/modeloChat";
import { chatAPI, ErrorInicioChat, type PerfilChat, type PredeterminadosClaude, type SesionChat, type TranscripcionResumen } from "../agents/chatApi";
import { TrasladoChat } from "./TrasladoChat";
import { Transcripciones } from "../agents/Transcripciones";
import { PanelSesion } from "./PanelSesion";
import { GrillaBloques } from "../grilla/GrillaBloques";
import { GuardarSesion } from "./GuardarSesion";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import { Aviso, Boton, Campo, EstadoCarga, Insignia } from "../ui";
import { Icono } from "../ui/Icono";
import { ConfirmarCierreSesion } from "./ConfirmarCierreSesion";
import { ErrorCarpetaCompartida, terminalAPI, type CarpetaTrabajo, type DirectorioSesion, type EntregaSesion, type TamanoTerminal, type UnidadTrabajo, type SesionTerminal } from "./terminalApi";
import { SeleccionCarpeta } from "./SeleccionCarpeta";
import { medirTerminal, TerminalMedicion, TerminalViewport } from "./TerminalViewport";
import estilos from "./SesionesTerminal.module.css";
import { elegirSonido, mostrarChat, sonidoActivo, useAvisos } from "../shell/avisos";

type Sesion = SesionTerminal | SesionChat;
type ClaveErrorChat = Extract<ClaveTexto, `sesiones.causasChat.${string}`>;
interface SolicitudSesion {
  agente: string;
  nombre: string;
  workItem?: UnidadTrabajo;
  model?: string;
  effort?: string;
  shareClaudeQuota?: true;
  carpeta: DirectorioSesion;
  compartir: boolean;
  ruta: string;
  borrador?: {texto: string; ficha?: string};
  persist?: boolean;
  resumeId?: string;
  profile?: string;
  conversation?: string;
  resumeResumen?: Omit<TranscripcionResumen, "modified">;
  hooks?: boolean;
  confirmHooks?: boolean;
}

function sesionesDe(datos: Awaited<ReturnType<typeof terminalAPI.listar>>): Sesion[] {
  return [...datos.sessions, ...(datos.chatSessions ?? []).map(s => ({...s, kind: "chat" as const}))];
}

function sesionCercana(lista: Sesion[], id: string) {
  const indice = lista.findIndex(s => s.id === id);
  const derecha = lista.slice(indice + 1);
  const izquierda = lista.slice(0, indice).reverse();
  const siguienteActiva = derecha.findIndex(s => s.running);
  const previaActiva = izquierda.findIndex(s => s.running);
  if (previaActiva >= 0 && (siguienteActiva < 0 || previaActiva < siguienteActiva)) return izquierda[previaActiva].id;
  return (derecha[siguienteActiva] ?? derecha[0] ?? izquierda[0])?.id ?? "";
}

function PanelTerminal({sesion, visible, suspendida, historial, alParar, contexto}: {
  sesion: SesionTerminal; visible: boolean; suspendida: boolean; historial: number; alParar: () => void; contexto: ReactNode;
}) {
  const { t } = useIdioma();
  const [desconectada,setDesconectada] = useState(false);
  const [incompleta,setIncompleta] = useState(false);
  const [reintento,setReintento] = useState(0);
  const terminal = <div className={estilos.bloqueTerminal}>
    {desconectada && <><Aviso tono="atencion">{t("sesiones.interrumpida")}</Aviso>
      <Boton onClick={() => setReintento(n => n+1)}>{t("sesiones.reconectar")}</Boton></>}
    {incompleta && <Aviso tono="atencion">{t("sesiones.incompleta")}</Aviso>}
    <TerminalViewport key={sesion.archived ? historial : 0} sesion={sesion} etiqueta={t("sesiones.terminal")} visible={visible && !suspendida}
      reintento={reintento} alError={() => setDesconectada(true)} alConectar={() => setDesconectada(false)}
      alPerderSalida={() => setIncompleta(true)} alParar={alParar} />
    {!sesion.running && <p role="status">{sesion.archived ? t("sesiones.historial") : t("sesiones.finalizada")}</p>}
  </div>;
  return <div hidden={!visible}>
    <GrillaBloques clave={`active-stack.grilla.terminal.${sesion.projectId}`} bloques={[
      {id: "terminal", titulo: t("sesiones.terminal"), contenido: terminal, ancho: 8},
      {id: "sesion", titulo: t("panelSesion.panel"), contenido: contexto, ancho: 4, ocultable: true},
    ]} />
  </div>;
}

export function SesionesTerminal({projectId, chatId, fichaId, contexto, alSesion}: {projectId: string; chatId?: string; fichaId?: string; contexto?: ReactNode; alSesion?: (abierta: boolean) => void}) {
  const { t, idioma } = useIdioma();
  const [objetivo, setObjetivo] = useState(() => leerObjetivo(projectId));
  const [desdeObjetivo, setDesdeObjetivo] = useState(false);
  const [fichaOmitida, setFichaOmitida] = useState<string>();
  const [lista, setLista] = useState<Sesion[] | null>(null);
  const [programas, setProgramas] = useState<{id:string; name:string}[]>([]);
  const [soportado, setSoportado] = useState(true);
  const [actual, setActual] = useState("");
  const [visitadas, setVisitadas] = useState(() => new Set<string>());
  const [agente, setAgente] = useState("");
  const [modelos, setModelos] = useState<Record<string, string[]>>({});
  const [nombresModelo, setNombresModelo] = useState<Record<string, string>>({});
  const [preferenciaModelo, setPreferenciaModelo] = useState<{agente?: string; modelo?: string}>();
  const [esfuerzos, setEsfuerzos] = useState<Record<string, string[]>>({});
  const [modelo, setModelo] = useState("");
  const [esfuerzo, setEsfuerzo] = useState("");
  const [catalogos, setCatalogos] = useState<string[]>([]);
  const [agentePrograma, setAgentePrograma] = useState("");
  const [conversacion, setConversacion] = useState("");
  const [fichaResuelta, setFichaResuelta] = useState<{projectId: string; id: string; ficha?: UnidadTrabajo}>();
  const [mostrando, setMostrando] = useState(false);
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState(false);
  const [workspace, setWorkspace] = useState<CarpetaTrabajo>();
  const [recuperacionTraslado, setRecuperacionTraslado] = useState<{id:string; path:string}>();
  const [carpeta, setCarpeta] = useState<DirectorioSesion>("current");
  const [captura,setCaptura] = useState(false);
  const [cupoDisponible, setCupoDisponible] = useState(false);
  const [compartirCupo, setCompartirCupo] = useState(false);
  const ayudaCupo = useId();
  const [historial,setHistorial] = useState(0);
  const [perfiles, setPerfiles] = useState<Record<string, PerfilChat>>({});
  const [niveles, setNiveles] = useState<Record<string, string>>({});
  const [usarChat,setUsarChat] = useState(false);
  const ofreceCupo = cupoDisponible && agente === "claude" && !usarChat;
  const chatCodex = usarChat && agente === "codex" && perfiles.codex?.chat;
  const catalogoCodex = useCatalogoCodex(mostrando && chatCodex ? projectId : undefined);
  const [arrancandoChat, setArrancandoChat] = useState(false);
  const [guardarChat, setGuardarChat] = useState(false);
  const [retomarId, setRetomarId] = useState("");
  const [guardadas, setGuardadas] = useState<TranscripcionResumen[]>();
  const [historialCodex, setHistorialCodex] = useState(false);
  const idHistorial = useId();
  const idVacio = useId();
  const [guardadaElegida, setGuardadaElegida] = useState<SolicitudSesion["resumeResumen"]>();
  const [hooksChat, setHooksChat] = useState(true);
  const [hooksProyecto, setHooksProyecto] = useState(true);
  const [confirmarHooks, setConfirmarHooks] = useState<SolicitudSesion>();
  const opcionesClaude = mostrando && usarChat && agente === "claude" && Boolean(perfiles.claude?.chat);
  const opcionesCodex = mostrando && Boolean(chatCodex && perfiles.codex?.resume);
  const opcionesGuardado = opcionesClaude || opcionesCodex;
  const retomandoCodex = opcionesCodex && Boolean(retomarId);
  // Codex conserva la carpeta del hilo guardado. En una sesión nueva sin worktree,
  // el ingreso a una carpeta ya ocupada se sigue confirmando.
  const decidirAMano = !retomandoCodex && Boolean(workspace && workspace.shared > 0 && !workspace.createAllowed);
  const automatico = !retomandoCodex && Boolean(workspace) && !decidirAMano;
  const [falloChat, setFalloChat] = useState<{solicitud: SolicitudSesion; razon: string; clave: ClaveErrorChat}>();
  const [borradorObjetivo, setBorradorObjetivo] = useState<{id: string; texto: string; ficha?: string; auto?: boolean}>();
  const clave = `active-stack.terminal-selection.${projectId ?? ""}`;
  const [cierre, setCierre] = useState<{id: string; nombre: string; accion: "detener" | "olvidar"}>();
  const [cerrandoId, setCerrandoId] = useState("");
  const medida = useRef<HTMLDivElement>(null);
  const pestanas = useRef<HTMLDivElement>(null);
  const restaurarFoco = useRef(false);

  function seleccionar(id:string) {
    setActual(id); setError(false);
    if (id) setVisitadas(anteriores => anteriores.has(id) ? anteriores : new Set(anteriores).add(id));
    sessionStorage.setItem(clave,id);
  }

  // Lo que Claude usará sin elección, según su configuración: se pide al abrir el formulario y al cambiar agente o hooks.
  const [predeterminadosClaude, setPredeterminadosClaude] = useState<PredeterminadosClaude>();
  const hooksPredeterminados = usarChat ? hooksChat : true;
  useEffect(() => {
    if (!mostrando || agente !== "claude" || !projectId) { setPredeterminadosClaude(undefined); return; }
    const control = new AbortController();
    chatAPI.predeterminadosClaude(projectId, hooksPredeterminados, control.signal)
      .then(datos => setPredeterminadosClaude(datos))
      .catch(() => { if (!control.signal.aborted) setPredeterminadosClaude(undefined); });
    return () => control.abort();
  }, [mostrando, agente, projectId, hooksPredeterminados]);

  useEffect(() => {
    if (!opcionesClaude || !projectId) return;
    const control = new AbortController();
    chatAPI.ajustesProyecto(projectId, control.signal).then(datos => {
      if (!datos || datos.available === false) return;
      setHooksChat(datos.hooks); setHooksProyecto(datos.hooks);
    }).catch(() => undefined);
    return () => control.abort();
  }, [opcionesClaude, projectId]);

  useEffect(() => {
    // La lista de Claude sale de su propio historial en esta máquina, no de nuestra copia: se ve sin «Guardar».
    if (!opcionesClaude || !projectId) return;
    const control = new AbortController();
    setGuardadas(undefined);
    chatAPI.transcripciones(projectId, {signal:control.signal}).then(({transcripts}) => {
      if (!control.signal.aborted) setGuardadas(transcripts);
    }).catch(() => {
      if (!control.signal.aborted) setGuardadas([]);
    });
    return () => control.abort();
  }, [opcionesClaude, projectId]);

  useLayoutEffect(() => {
    if (!restaurarFoco.current) return;
    restaurarFoco.current = false;
    const siguiente = pestanas.current?.querySelector<HTMLButtonElement>('[aria-pressed="true"], [data-nueva]:first-child');
    siguiente?.focus();
  }, [lista]);

  useEffect(() => {
    const control = new AbortController();
    void terminalAPI.listar(projectId, control.signal).then(datos => {
      if (control.signal.aborted) return;
      const sesiones = sesionesDe(datos);
      setLista(sesiones);
      setPerfiles(datos.chatDrivers ?? {});
      setNiveles(datos.permissionTiers ?? {});
      setWorkspace(datos.workspace);
      if (datos.workspace?.createAllowed && datos.workspace.shared > 0) setCarpeta("isolated");
      setProgramas(datos.programs);
      setSoportado(datos.supported);
      setModelos(datos.models ?? {});
      setNombresModelo(datos.modelNames ?? {});
      setEsfuerzos(datos.efforts ?? {});
      setCatalogos(datos.catalogs ?? []);
      setPreferenciaModelo({agente:datos.defaultAgent, modelo:datos.defaultModel});
      const preferido = datos.programs.find(p => p.id === (objetivo?.agente || datos.defaultAgent));
      setAgente(preferido?.id ?? datos.programs[0]?.id ?? "");
      // Una fase de la fundación abierta en chat deja su primer mensaje listo, confirmado por la persona.
      const claveInicial = `active-stack.chat-inicial.${projectId}`;
      try {
        const inicial = JSON.parse(sessionStorage.getItem(claveInicial) ?? "null") as {id?: string; texto?: string} | null;
        if (inicial?.id && inicial.texto && sesiones.some(item => item.kind === "chat" && item.id === inicial.id)) {
          setBorradorObjetivo({id: inicial.id, texto: inicial.texto, auto: true});
        }
        sessionStorage.removeItem(claveInicial);
      } catch { sessionStorage.removeItem(claveInicial); }
      const anterior = sessionStorage.getItem(clave);
      const enlazada = sesiones.find(item => item.kind === "chat" && item.id === chatId);
      seleccionar(enlazada?.id ?? sesiones.find(item => item.id === anterior)?.id ?? sesiones[0]?.id ?? "");
      setCaptura(datos.captureEnabled === true);
      setCupoDisponible(datos.claudeQuotaCapture === true);
    }, () => {
      if (!control.signal.aborted) { setLista([]); setError(true); }
    });
    return () => control.abort();
  }, [projectId, chatId]);

  useEffect(() => {
    if (!fichaId || fichaId === fichaOmitida) return;
    const control = new AbortController();
    const params = new URLSearchParams({id: projectId});
    const confirmed = sessionStorage.getItem(claveIdentidadTrabajo(projectId));
    if (confirmed) params.set("confirmed", confirmed);
    const guardar = (ficha?: UnidadTrabajo) => {
      if (!control.signal.aborted) setFichaResuelta({projectId, id: fichaId, ficha});
    };
    void fetchAPI(`/api/v1/projects/work?${params}`, {signal:control.signal})
      .then(async response => {
        if (!response.ok) throw new Error("work");
        const {identity} = await response.json() as TrabajoDatos;
        const ficha = identity?.ok && identity.team_mode === true && identity.me
          ? identity.fichas?.find(item => item.id === fichaId)
          : undefined;
        if (!ficha?.title.trim()) return guardar();
        const mode = ficha.mode?.trim().toUpperCase();
        guardar({id:ficha.id, title:ficha.title.trim(), mode:mode === "SDD" || mode === "ODD" ? mode : undefined});
      })
      .catch(() => guardar());
    return () => control.abort();
  }, [projectId, fichaId, fichaOmitida]);

  const consultada = lista?.find(s => s.id === actual);
  const avisos = useAvisos();
  const [sonido, setSonido] = useState(sonidoActivo);
  useEffect(() => {
    mostrarChat(actual);
    return () => mostrarChat("");
  }, [actual]);
  const claveEntrega = consultada?.workItem?.id ? `${consultada.id}:${consultada.running}` : "";
  const [entrega, setEntrega] = useState<{clave: string; datos: EntregaSesion}>();
  useEffect(() => {
    if (!claveEntrega || !consultada) return;
    const control = new AbortController();
    void terminalAPI.entrega(projectId, consultada.id, control.signal)
      .then(datos => { if (!control.signal.aborted) setEntrega({clave: claveEntrega, datos}); }, () => undefined);
    return () => control.abort();
    // Se vuelve a leer cuando cambia la sesión o termina (el handoff se escribe durante el trabajo).
  }, [claveEntrega, projectId]);

  // Avisa a la cabecera si hay una sesión a la vista, para compactarla solo entonces.
  const opcionesTerminal = useCatalogoTerminal(projectId, mostrando && !usarChat && catalogos.includes(agente) ? agente : undefined);
  const haySesion = Boolean(lista?.some(s => s.id === actual));
  useEffect(() => { alSesion?.(haySesion); }, [alSesion, haySesion]);
  useEffect(() => () => alSesion?.(false), [alSesion]);
  if (!lista) return <EstadoCarga etiqueta={t("sesiones.carga")} />;
  const seleccionada = lista.find(s => s.id === actual);
  const sesionTerminal = seleccionada?.kind === "chat" ? undefined : seleccionada;
  const observada = entrega && entrega.clave === claveEntrega ? entrega.datos : undefined;
  const modoSesion = observada?.mode ?? (seleccionada ? (seleccionada.workItem?.mode ?? (seleccionada.kind === "chat" ? undefined : seleccionada.mode)) : undefined);
  const fuenteModo = observada?.mode && observada.source ? (observada.source === "handoff" && observada.handoffPath
    ? t("modo.fuente.handoff", observada.handoffPath) : observada.source === "ficha" ? t("modo.fuente.ficha") : t("modo.fuente.sesion")) : undefined;
  const proyecto = projectId;
  const chatActivo = seleccionada?.kind === "chat";
  const fichaVisible = fichaId && fichaId !== fichaOmitida ? fichaId : undefined;
  const consultaFicha = fichaResuelta?.projectId === projectId && fichaResuelta.id === fichaVisible
    ? fichaResuelta : undefined;
  const ficha = consultaFicha?.ficha;
  const sesionFicha = ficha && (seleccionada?.workItem?.id === ficha.id ? seleccionada :
    lista.find(s => s.running && s.workItem?.id === ficha.id));
  const enSesionFicha = Boolean(sesionFicha && sesionFicha.id === actual);
  const problemaPendiente = fichaVisible ? ficha && t("sesiones.trabajo", ficha.id, ficha.title) : objetivo?.problema;
  const puedeAbrirTerminal = soportado && falloChat &&
    !(falloChat.solicitud.agente === "codex" && falloChat.solicitud.resumeId) &&
    !["agent_missing", "busy", "project_unavailable", "shared_directory", "workspace_unavailable"].includes(falloChat.razon);
  const puedePreparar = Boolean(problemaPendiente && !sesionFicha && soportado && programas.length);
  // El chat de Claude y el de Codex cambian en caliente; la terminal de Claude, reiniciando su conversación.
  // Los chats lo hacen junto a su cuadro de texto; acá queda la terminal, que no tiene uno.
  // El servidor solo informa agentSessionId en las terminales que sabe reanudar.
  const puedeCambiarModelo = (s: Sesion) => s.kind !== "chat" && Boolean(s.agentSessionId);
  const agentesDelPrograma = opcionesTerminal.catalogo?.agents ?? [];
  const conversaciones = opcionesTerminal.conversaciones;
  const conversacionElegida = conversaciones.some(c => c.id === conversacion) ? conversacion : "";
  const modelosDelAgente = agente === "codex" ? [] : opcionesTerminal.catalogo?.models.length ? opcionesTerminal.catalogo.models : modelos[agente] ?? [];
  // Claude: cada modelo trae sus niveles y el esfuerzo que le da la configuración (Opus 4.8 puede tener otro que Sonnet 5.5).
  const esfuerzoDelModeloClaude = agente !== "claude" ? undefined : predeterminadosClaude?.models?.[modelo || (predeterminadosClaude.modelId ?? "")];
  const esfuerzosDelAgente = agente === "codex" ? [] : esfuerzoDelModeloClaude ? esfuerzoDelModeloClaude.levels : esfuerzos[agente] ?? [];
  const esfuerzoPredeterminadoClaude = agente !== "claude" ? undefined : esfuerzoDelModeloClaude ? esfuerzoDelModeloClaude.default : predeterminadosClaude?.effort;
  const modeloCodex = catalogoCodex.resultado?.modelos?.find(item => item.id === modelo);
  const esfuerzoCodex = modeloCodex?.efforts.find(item => item.id === esfuerzo);
  const consultandoSeleccionCodex = Boolean(chatCodex && modelo && !catalogoCodex.resultado);
  const modeloPredeterminado = preferenciaModelo?.agente === agente ? preferenciaModelo?.modelo : undefined;
  const agenteObjetivo = programas.find(p => p.id === objetivo?.agente) ?? programas.find(p => p.id === agente) ?? programas[0];
  function limpiarObjetivo() {
    borrarObjetivo(proyecto);
    setObjetivo(null);
    setDesdeObjetivo(false);
  }
  function quitarObjetivoVisible() {
    if (fichaVisible) {
      setFichaOmitida(fichaVisible);
      setDesdeObjetivo(false);
    } else {
      limpiarObjetivo();
    }
  }

  function incorporar(nueva: Sesion) {
    setLista(anteriores => [...(anteriores ?? []), nueva]);
    seleccionar(nueva.id);
    setMostrando(false);
    setFalloChat(undefined);
    if (nueva.running && !nueva.isolated) {
      setWorkspace(dato => dato ? {...dato, shared: dato.shared + 1} : dato);
      if (workspace?.createAllowed) setCarpeta("isolated");
    }
  }

  async function iniciarChat(solicitud: SolicitudSesion) {
    setOcupado(true); setArrancandoChat(true); setMostrando(false); setFalloChat(undefined); setConfirmarHooks(undefined); setError(false);
    setHistorialCodex(false);
    try {
      const {id, running, session} = await chatAPI.iniciar(proyecto, solicitud.agente, solicitud.carpeta, solicitud.compartir, solicitud.workItem, solicitud.model, solicitud.effort,
        {persist: solicitud.persist, resumeId: solicitud.resumeId, hooks: solicitud.hooks, confirmHooks: solicitud.confirmHooks});
      if (solicitud.borrador) setBorradorObjetivo({id, ...solicitud.borrador});
      incorporar({kind:"chat", ...(session ?? {id, running, projectId:proyecto,
        directory:solicitud.ruta, agent:solicitud.agente, agentName:solicitud.nombre, workItem:solicitud.workItem, isolated:solicitud.carpeta === "isolated"})});
    } catch (e) {
      const causa = e instanceof ErrorInicioChat ? e.razon : "agent_start";
      const razon = causa === "not_found" && solicitud.resumeId ? "resume_unavailable" : causa;
      if (razon === "confirm_hooks") { setConfirmarHooks(solicitud); return; }
      const clave = `sesiones.causasChat.${razon}` as const;
      setFalloChat({solicitud, razon, clave: esClaveTexto(clave) ? clave : "sesiones.causasChat.agent_start"});
    } finally { setOcupado(false); setArrancandoChat(false); }
  }

  function limpiarGuardado() {
    setGuardarChat(false);
    setRetomarId("");
    setGuardadas(undefined);
    setHistorialCodex(false);
    setGuardadaElegida(undefined);
  }

  async function recuperarOpciones(solicitud: SolicitudSesion, chat: boolean) {
    setOcupado(true); setError(false);
    setAgente(solicitud.agente);
    setModelo(chat || solicitud.agente !== "codex" ? solicitud.model ?? "" : "");
    setEsfuerzo(chat ? solicitud.effort ?? "" : "");
    setUsarChat(chat);
    if (solicitud.agente === "codex") {
      setGuardarChat(chat && Boolean(solicitud.persist));
      setRetomarId(chat ? solicitud.resumeId ?? "" : "");
      setGuardadaElegida(chat ? solicitud.resumeResumen : undefined);
    }
    setCompartirCupo(!chat && solicitud.shareClaudeQuota === true);
    setAgentePrograma(solicitud.profile ?? "");
    setConversacion(solicitud.conversation ?? "");
    setCarpeta(solicitud.carpeta);
    setFalloChat(undefined);
    setMostrando(true);
    try {
      const datos = await terminalAPI.listar(proyecto, AbortSignal.timeout(3000));
      setCupoDisponible(datos.claudeQuotaCapture === true);
      if (datos.workspace) {
        setWorkspace(datos.workspace);
        if (!datos.workspace.createAllowed) setCarpeta("current");
      }
    } catch { setError(true); } finally { setOcupado(false); }
  }

  async function abrirTerminal(solicitud: SolicitudSesion, recuperando = false) {
    setOcupado(true); setError(false);
    try {
      const size = await medirTerminal(medida.current);
      const nueva = await terminalAPI.abrir(proyecto, solicitud.agente, solicitud.workItem, size, {
        directoryChoice: workspace || recuperando ? solicitud.carpeta : undefined,
        allowShared: workspace || recuperando ? solicitud.compartir : undefined,
        model: solicitud.agente === "codex" ? undefined : solicitud.model,
        effort: solicitud.agente === "codex" ? undefined : solicitud.effort,
        shareClaudeQuota: solicitud.shareClaudeQuota,
        profile: solicitud.profile,
        conversation: solicitud.conversation,
      });
      incorporar(nueva);
    } catch (e) {
      if (e instanceof ErrorCarpetaCompartida) {
        await recuperarOpciones(solicitud, false);
      } else setError(true);
    } finally { setOcupado(false); }
  }

  // Relanza la misma conversación de Claude en su carpeta; la pestaña vieja se reemplaza.
  async function reanudar(s: SesionTerminal, cambio?: {model?: string; effort?: string}) {
    if (ocupado) return;
    setOcupado(true); setError(false);
    try {
      // Sin formulario abierto no hay nodo para medir: se usa el tamaño por defecto y la
      // terminal se ajusta sola al mostrarse.
      const size = await medirTerminal(medida.current).catch(() => ({} as Partial<TamanoTerminal>));
      const nueva = await terminalAPI.reanudar(proyecto, s.id, size, cambio);
      setLista(actuales => (actuales ?? []).filter(x => x.id !== s.id));
      setVisitadas(anteriores => new Set([...anteriores].filter(id => id !== s.id)));
      incorporar(nueva);
    } catch (e) {
      // Un cambio de modelo avisa en su propio control; sin cambio, el error es de la pantalla.
      if (cambio) throw e;
      setError(true);
    } finally { setOcupado(false); }
  }

  // En una reanudación, el servidor selecciona la carpeta del hilo.
  const carpetaVista: DirectorioSesion = conversacionElegida || (opcionesGuardado && retomarId) ? "current" : carpeta;

  async function abrir(desdeHistorial?: TranscripcionResumen) {
    if (ocupado || !agente || consultandoSeleccionCodex) return;
    const resumen = opcionesCodex ? desdeHistorial ?? guardadaElegida : undefined;
    const resumeId = opcionesGuardado ? desdeHistorial?.id ?? (retomarId || undefined) : undefined;
    const retomaCodex = opcionesCodex && Boolean(resumeId);
    if (desdeHistorial) {
      setRetomarId(desdeHistorial.id);
      setGuardadaElegida(desdeHistorial);
    }
    const solicitud = {agente, workItem: desdeObjetivo ? ficha : undefined,
      model: chatCodex ? modeloCodex?.id : modelosDelAgente.includes(modelo) ? modelo : undefined,
      effort: chatCodex ? esfuerzoCodex?.id : esfuerzosDelAgente.includes(esfuerzo) ? esfuerzo : undefined,
      shareClaudeQuota: ofreceCupo && compartirCupo ? true as const : undefined,
      carpeta: workspace && !retomaCodex ? carpetaVista : "current" as const,
      nombre: programas.find(p => p.id === agente)?.name ?? agente, ruta: resumen?.directory ?? workspace?.directory ?? "",
      compartir: !retomaCodex && Boolean(workspace && carpetaVista === "current" && workspace.shared > 0),
      borrador: desdeObjetivo && problemaPendiente ? {texto: problemaPendiente, ficha: fichaVisible} : undefined,
      persist: opcionesGuardado && guardarChat && !resumeId ? true : undefined,
      resumeId,
      profile: agentesDelPrograma.includes(agentePrograma) ? agentePrograma : undefined,
      conversation: conversacionElegida || undefined,
      resumeResumen: resumen,
      hooks: opcionesClaude && hooksChat !== hooksProyecto ? hooksChat : undefined};
    if (usarChat && perfiles[agente]?.chat) await iniciarChat(solicitud);
    else await abrirTerminal(solicitud);
  }

  function retomarChatGuardado(sesion: SesionChat) {
    if (ocupado || !sesion.agentSessionId) return;
    void iniciarChat({agente: sesion.agent, nombre: sesion.agentName, carpeta: "current", compartir: false,
      ruta: sesion.directory, resumeId: sesion.agentSessionId, workItem: sesion.workItem,
      resumeResumen: {id: sesion.agentSessionId, directory: sesion.directory, branch: sesion.branch}});
  }

  async function consultarSesiones(anteriores: Sesion[]) {
    try {
      const datos = await terminalAPI.listar(proyecto, AbortSignal.timeout(3000));
      const vivas = new Set(sesionesDe(datos).filter(s => s.running).map(s => s.id));
      return anteriores.map(s => s.running === vivas.has(s.id) ? s : {...s, running: vivas.has(s.id)});
    } catch {
      return anteriores;
    }
  }

  async function pedirCierre(s: Sesion, nombre: string) {
    if (ocupado) return;
    let anteriores = lista ?? [];
    if (s.running && s.id !== actual) {
      setOcupado(true);
      anteriores = await consultarSesiones(anteriores);
      setLista(anteriores);
      setOcupado(false);
    }
    const corre = anteriores.find(item => item.id === s.id)?.running;
    setCierre({id: s.id, nombre, accion: corre ? "detener" : "olvidar"});
  }

  // Detener termina el proceso y deja la sesión a la vista (terminada); olvidar la quita y borra su historial.
  async function detener(id: string, anteriores = lista ?? []) {
    if (ocupado) return;
    setOcupado(true); setError(false); setCerrandoId(id);
    try {
      const detenida = anteriores.find(s => s.id === id);
      if (detenida?.kind === "chat") await chatAPI.detener(proyecto, id);
      else await terminalAPI.detener(proyecto, id);
      if (detenida && !detenida.isolated) setWorkspace(dato => dato ? { ...dato, shared: Math.max(0, dato.shared - 1) } : dato);
      setLista(anteriores.map(s => s.id === id ? {...s, running: false} : s));
    } catch { setError(true); } finally { setOcupado(false); setCerrandoId(""); }
  }

  async function cerrar(id: string, anteriores = lista ?? []) {
    if (ocupado) return;
    setOcupado(true); setError(false); setCerrandoId(id);
    try {
      const cerrada = anteriores.find(s => s.id === id);
      if (cerrada?.kind === "chat") await chatAPI.cerrar(proyecto, id);
      else await terminalAPI.cerrar(proyecto, id);
      if (cerrada?.running && !cerrada.isolated) setWorkspace(dato => dato ? { ...dato, shared: Math.max(0, dato.shared - 1) } : dato);
      const vigentes = actual === id && anteriores.some(s => s.running && s.id !== id)
        ? await consultarSesiones(anteriores) : anteriores;
      setVisitadas(anteriores => new Set([...anteriores].filter(visitada => visitada !== id)));
      restaurarFoco.current = true;
      setLista(vigentes.filter(s => s.id !== id));
      if (actual === id) seleccionar(sesionCercana(vigentes, id));
    } catch { setError(true); } finally { setOcupado(false); setCerrandoId(""); }
  }

  const guardado = <GuardarSesion projectId={proyecto} activo={captura} alCambiar={(activar,borrar) => {
    setCaptura(activar);
    if (borrar) setHistorial(n => n+1);
  }} />;
  const datosChat = seleccionada?.kind === "chat" && <ul className={estilos.etiquetas} aria-label={t("contexto.etiqueta")}>
      <li><Insignia tono={seleccionada.running ? "ok" : "neutro"}>{seleccionada.running ? t("sesiones.activa") : t("sesiones.terminada")}</Insignia></li>
      <li><Insignia tono="neutro">{t("contexto.rama")}: {seleccionada.branch ?? t("contexto.sinDato")}</Insignia></li>
      <li><Insignia tono="neutro">{seleccionada.isolated ? t("contexto.espacioWorktree") : t("contexto.espacioProyecto")}</Insignia></li>
      {seleccionada.workItem && <li><Insignia tono="info">{seleccionada.workItem.id} · {seleccionada.workItem.title}</Insignia></li>}
      {modoSesion && <li><Insignia tono="info">{modoSesion === "foundation" ? t("panelSesion.fundacion") : modoSesion}</Insignia></li>}
      {perfiles[seleccionada.agent]?.broadPermissions && <li><Insignia tono="atencion">{t("contexto.permisosAmplios")}</Insignia></li>}
    </ul>;
  const puedeNueva = !ocupado && soportado && programas.length > 0;
  // El mismo pedido abre el formulario desde la barra o desde la pantalla vacía.
  const alternarNueva = () => {
    if (agente === "codex") limpiarGuardado();
    setFalloChat(undefined); setDesdeObjetivo(false); setModelo(""); setEsfuerzo(""); setCompartirCupo(false); setMostrando(!mostrando);
  };
  return <div className={estilos.pantalla}>
    <div className={estilos.barra}>
    <div ref={pestanas} role="group" aria-label={t("sesiones.activos")} className={estilos.sesiones}>
      {lista.map((s, i) => {
        const nombre = [s.workItem?.id, s.agentName, s.kind === "chat" ? t("sesiones.chat") : undefined, s.kind !== "chat" && s.seq ? s.seq : i+1].filter(Boolean).join(" · ");
        const actividad = s.kind === "chat" ? avisos.actividad.get(s.id) ?? s.activity : undefined;
        const nuevo = avisos.sinLeer.has(s.id);
        const estado = s.running ? (actividad === "working" || actividad === "blocked" ? t(`sesiones.actividad.${actividad}`) : t("sesiones.activa")) : s.kind !== "chat" && s.archived ? t("sesiones.archivada") : t("sesiones.terminada");
        const idEstado = `estado-sesion-${s.id}`;
        return <div className={estilos.pestana} key={s.id}>
          <Boton aria-pressed={s.id === actual} aria-label={nombre} aria-describedby={idEstado}
            disabled={ocupado} onClick={() => seleccionar(s.id)}>
            <span>
              <span aria-hidden="true" className={`${estilos.punto} ${nuevo ? estilos.puntoNuevo : s.running ? estilos.puntoActivo : ""}`} />
              {nombre}
              <span id={idEstado} className={estilos.estadoSesion}>
                {estado}{nuevo && <strong className={estilos.sinLeer}> · {t("sesiones.sinLeer")}</strong>}
              </span>
            </span>
          </Boton>
          <Boton variante="fantasma" icono={<Icono nombre="cerrar" />}
            aria-label={t(s.running ? "sesiones.detener" : "sesiones.olvidar", nombre)}
            title={t(s.running ? "sesiones.detener" : "sesiones.olvidar", nombre)} disabled={ocupado}
            onClick={() => void pedirCierre(s, nombre)} />
        </div>;
      })}
      <Boton data-nueva icono={<Icono nombre="agregar" />} disabled={!puedeNueva} onClick={alternarNueva}>{t("sesiones.nueva")}</Boton>
      <Boton variante="fantasma" role="switch" aria-checked={sonido} icono={<Icono nombre={sonido ? "campana" : "campanaApagada"} />}
        aria-label={`${t("sesiones.sonido")}: ${t(sonido ? "sesiones.sonidoSi" : "sesiones.sonidoNo")}`} title={t("sesiones.sonidoAyuda")}
        onClick={() => { setSonido(!sonido); elegirSonido(!sonido); }} />
    </div>
    {datosChat}
    {/* «Calmo / Detallado» solo cambia lo que muestra el chat: aparece con un chat a la vista. */}
    {seleccionada?.kind === "chat" && <span className={estilos.modo}><SelectorModo /></span>}
    </div>
    {/* El calendario programa tareas de Codex sin una sesión abierta: se ve solo cuando no hay ninguna sesión a la vista. */}
    {perfiles.codex?.chat && !seleccionada &&
      <CalendarioCodex key={projectId} projectId={projectId} />}
    {cierre && <ConfirmarCierreSesion
      titulo={t(cierre.accion === "detener" ? "sesiones.detener" : "sesiones.olvidar", cierre.nombre)}
      detalle={t(cierre.accion === "detener" ? "detenerSesion.detalle" : "cerrarSesion.detalle")}
      etiqueta={t(cierre.accion === "detener" ? "detenerSesion.confirmar" : "cerrarSesion.confirmar")}
      cancelar={() => setCierre(undefined)} confirmar={() => {
      setCierre(undefined);
      void (cierre.accion === "detener" ? detener(cierre.id) : cerrar(cierre.id));
    }} />}
    {((mostrando && !usarChat) || puedeAbrirTerminal) && <TerminalMedicion nodo={medida} />}
    {arrancandoChat && <EstadoCarga etiqueta={t("sesiones.conectando")} />}
    {falloChat && <section className={estilos.panel}>
      <h2>{t("sesiones.falloChat", falloChat.solicitud.nombre)}</h2>
      <Aviso tono="error">{t(falloChat.clave)}</Aviso>
      {falloChat.solicitud.ruta && <p className={estilos.carpeta}>{falloChat.solicitud.ruta}</p>}
      <div className={estilos.sesiones}>
        {!["shared_directory", "invalid_model", "resume_unavailable"].includes(falloChat.razon) &&
          <Boton disabled={ocupado} onClick={() => void iniciarChat(falloChat.solicitud)}>{t("sesiones.reintentarChat")}</Boton>}
        {falloChat.razon === "shared_directory" && falloChat.solicitud.agente === "codex" && falloChat.solicitud.resumeId &&
          <Boton disabled={ocupado} onClick={() => void iniciarChat({...falloChat.solicitud, compartir: true})}>{t("sesiones.retomarCompartida")}</Boton>}
        {puedeAbrirTerminal && <Boton variante="primario" enCurso={ocupado}
          onClick={() => void abrirTerminal(falloChat.solicitud, true)}>{falloChat.solicitud.carpeta === "isolated" ? t("sesiones.abrirWorktree") : t("sesiones.abrirTerminal")}</Boton>}
        <Boton disabled={ocupado} onClick={() => void recuperarOpciones(falloChat.solicitud, true)}>{t("sesiones.editarChat")}</Boton>
        <Boton disabled={ocupado} onClick={() => setFalloChat(undefined)}>{t("accion.cancelar")}</Boton>
      </div>
    </section>}
    {confirmarHooks && <section className={estilos.panel} role="alertdialog" aria-labelledby="confirmar-hooks-titulo">
      <h2 id="confirmar-hooks-titulo">{t("sesiones.hooksConfirmarTitulo")}</h2>
      <Aviso tono="atencion">{t("sesiones.hooksConfirmar")}</Aviso>
      <div className={estilos.sesiones}>
        <Boton variante="primario" disabled={ocupado} onClick={() => void iniciarChat({...confirmarHooks, confirmHooks: true})}>{t("sesiones.hooksConfirmarSi")}</Boton>
        <Boton disabled={ocupado} onClick={() => void iniciarChat({...confirmarHooks, hooks: false})}>{t("sesiones.hooksConfirmarNo")}</Boton>
        <Boton disabled={ocupado} onClick={() => setConfirmarHooks(undefined)}>{t("accion.cancelar")}</Boton>
      </div>
    </section>}
    {fichaVisible && !consultaFicha && <EstadoCarga etiqueta={t("sesiones.buscandoFicha")} />}
    {fichaVisible && consultaFicha && !ficha && <Aviso tono="atencion">{t("sesiones.fichaNoDisponible", fichaVisible)}</Aviso>}
    {problemaPendiente && (!chatActivo || (ficha && !enSesionFicha)) && !mostrando &&
      <ObjetivoSesion problema={problemaPendiente} agente={agenteObjetivo?.name} ficha={ficha}
      vinculada={enSesionFicha} ir={sesionFicha && !enSesionFicha ? () => seleccionar(sesionFicha.id) : undefined}
      traspaso={Boolean(agenteObjetivo && perfiles[agenteObjetivo.id]?.chat)} preparar={puedePreparar ? () => {
        if (agente === "codex" || agenteObjetivo.id === "codex") limpiarGuardado();
        setAgente(agenteObjetivo.id);
        setModelo("");
        setEsfuerzo("");
        setCompartirCupo(false);
        setUsarChat(Boolean(perfiles[agenteObjetivo.id]?.chat));
        setDesdeObjetivo(true);
        setMostrando(true);
      } : undefined} quitar={quitarObjetivoVisible} />}
    {error && <Aviso tono="error">{t("sesiones.error")}</Aviso>}
    {!error && (!soportado ? <Aviso tono="atencion">{t("sesiones.noSoportado")}</Aviso>
      : programas.length === 0 ? <Aviso tono="info">{t("sesiones.noInstalado")}</Aviso> : null)}
    {mostrando && <form className={estilos.panel} onSubmit={e => {e.preventDefault(); if (!decidirAMano) void abrir();}}>
      <h2>{t("sesiones.nueva")}</h2>
      {/* Lo habitual a la vista (agente y clase); modelo, esfuerzo y cupo, plegados. */}
      <div className={estilos.nuevaFila}>
        <Campo como="select" etiqueta={t("sesiones.agente")} value={agente} onChange={e => {
          if (agente === "codex" || e.target.value === "codex") limpiarGuardado();
          setAgente(e.target.value); setModelo(""); setEsfuerzo(""); setCompartirCupo(false); setUsarChat(false);
          setAgentePrograma(""); setConversacion("");
        }}>
          {programas.map(programa => <option key={programa.id} value={programa.id}>{programa.name}</option>)}
        </Campo>
        {perfiles[agente]?.chat && <Campo como="select" etiqueta={t("sesiones.clase")} value={usarChat ? "chat" : "terminal"} onChange={e => {
          if (agente === "codex" && e.target.value === "terminal") limpiarGuardado();
          setCompartirCupo(false); setUsarChat(e.target.value === "chat");
        }}>
          <option value="terminal">{t("sesiones.elegirTerminal")}</option><option value="chat">{t("sesiones.chat")}</option>
        </Campo>}
      </div>
      {desdeObjetivo && ficha && <p>{ficha.id} · {ficha.title}{ficha.mode && ` · ${ficha.mode}`}</p>}
      {(modelosDelAgente.length > 0 || agentesDelPrograma.length > 0 || conversaciones.length > 0 || esfuerzosDelAgente.length > 0 || chatCodex || ofreceCupo || (workspace?.createAllowed && !decidirAMano)) && <details className={estilos.opciones}>
        <summary>{t("sesiones.masOpciones")}</summary>
        <div className={estilos.opcionesCuerpo}>
          {workspace?.createAllowed && !decidirAMano && !retomandoCodex && <fieldset className={estilos.dondeTrabajar}>
            <legend>{t("carpetaTrabajo.carpeta")}</legend>
            <label><input type="radio" name="donde-trabajar" checked={carpeta === "current"} onChange={() => setCarpeta("current")} />{t("carpetaTrabajo.actual")}</label>
            <label><input type="radio" name="donde-trabajar" checked={carpeta === "isolated"} onChange={() => setCarpeta("isolated")} />{t("carpetaTrabajo.separada")}</label>
          </fieldset>}
          {agentesDelPrograma.length > 0 && <Campo como="select" etiqueta={t("sesiones.agentePrograma")} value={agentePrograma} onChange={e => setAgentePrograma(e.target.value)}>
            <option value="">{t("sesiones.predeterminado")}</option>
            {agentesDelPrograma.map(opcion => <option key={opcion} value={opcion}>{opcion}</option>)}
          </Campo>}
          {conversaciones.length > 0 && <Campo como="select" etiqueta={t("sesiones.continuar")} value={conversacionElegida} onChange={e => setConversacion(e.target.value)}>
            <option value="">{t("sesiones.retomarNueva")}</option>
            {conversaciones.map(item => <option key={item.id} value={item.id}>{item.title.slice(0, 60) || item.id.slice(0, 12)} · {new Date(item.updated).toLocaleString(idioma)}</option>)}
          </Campo>}
          {opcionesTerminal.recortada && <p className={estilos.ayudaModelo}>{t("sesiones.continuarRecortada")}</p>}
          {modelosDelAgente.length > 0 && <Campo como="select" etiqueta={t("sesiones.modelo")} value={modelo} onChange={e => setModelo(e.target.value)}>
            <option value="">{agente === "claude" && predeterminadosClaude?.model ? t("chat.predeterminadoCon", predeterminadosClaude.model)
              : <>{t("sesiones.predeterminado")}{modeloPredeterminado && ` · ${nombreDeModelo(modeloPredeterminado, nombresModelo)}`}</>}</option>
            {modelosDelAgente.map(opcion => <option key={opcion} value={opcion}>{nombreDeModelo(opcion, nombresModelo)}</option>)}
          </Campo>}
          {esfuerzosDelAgente.length > 0 && <Campo como="select" etiqueta={t("sesiones.cambio.esfuerzo")} value={esfuerzosDelAgente.includes(esfuerzo) ? esfuerzo : ""} onChange={e => setEsfuerzo(e.target.value)}>
            <option value="">{esfuerzoPredeterminadoClaude
              ? t("chat.predeterminadoCon", etiquetaEsfuerzo(idioma, esfuerzoPredeterminadoClaude)) : t("sesiones.predeterminado")}</option>
            {esfuerzosDelAgente.map(opcion => <option key={opcion} value={opcion}>{etiquetaEsfuerzo(idioma, opcion)}</option>)}
          </Campo>}
          {/* Si el modelo no sale de la configuración de esta máquina, se dice qué manda sobre ella. */}
          {agente === "claude" && !modelo && predeterminadosClaude?.model && ["env", "local", "project"].includes(predeterminadosClaude.source) &&
            <p className={estilos.ayudaModelo}>{t(predeterminadosClaude.source === "env" ? "sesiones.modeloDeVariable" : "sesiones.modeloDelProyecto", predeterminadosClaude.model)}</p>}
          {chatCodex && <OpcionesChatCodex resultado={catalogoCodex.resultado} reintentar={catalogoCodex.reintentar}
            opcionRetirada={Boolean(modelo && !modeloCodex || esfuerzo && !esfuerzoCodex)} modelo={modeloCodex} esfuerzo={esfuerzoCodex?.id ?? ""}
            cambiarModelo={id => {setModelo(id); setEsfuerzo("");}} cambiarEsfuerzo={setEsfuerzo} />}
          {ofreceCupo && <div className={estilos.cupoConsentimiento}>
            <label><input type="checkbox" checked={compartirCupo} onChange={e => setCompartirCupo(e.target.checked)}
              aria-describedby={ayudaCupo} disabled={ocupado} />{t("sesiones.compartirCupo")}</label>
            <p id={ayudaCupo}>{t("sesiones.explicarCupo")}</p>
          </div>}
        </div>
      </details>}
      {opcionesTerminal.fallo && <Aviso tono="info">{t("sesiones.sinCatalogo")}</Aviso>}
      {perfiles[agente]?.chat && usarChat && <Aviso tono="info">{t("sesiones.ventana")}</Aviso>}
      {opcionesGuardado && <fieldset className={estilos.opcionesChat}>
        {opcionesClaude && <div className={estilos.opcion}>
          <label><input type="checkbox" checked={hooksChat} onChange={e => setHooksChat(e.target.checked)} disabled={ocupado}
            aria-describedby={`${idVacio}-hooks`} /><span>{t("sesiones.hooksChat")}</span></label>
          <p id={`${idVacio}-hooks`}>{t("sesiones.hooksChatAyuda")}</p>
        </div>}
        <div className={estilos.opcion}>
          <label><input type="checkbox" checked={guardarChat || Boolean(retomarId)} disabled={ocupado || Boolean(retomarId)}
            onChange={e => {setGuardarChat(e.target.checked); if (!e.target.checked) setRetomarId("");}} /><span>{t("sesiones.guardarChat")}</span></label>
        </div>
        {(guardarChat || retomarId) && <>
          <Aviso tono="info">{t(opcionesCodex ? "sesiones.guardarChatAvisoCodex" : "sesiones.guardarChatAviso")}</Aviso>
        </>}
        {opcionesClaude && <>
          {guardadas === undefined ? <p>{t("sesiones.retomarCarga")}</p> : guardadas.length > 0 &&
            <Campo como="select" etiqueta={t("sesiones.retomar")} value={retomarId} onChange={e => setRetomarId(e.target.value)} disabled={ocupado}>
              <option value="">{t("sesiones.retomarNueva")}</option>
              {guardadas.map(item => <option key={item.id} value={item.id}>{item.preview ? item.preview.slice(0, 60) : item.id.slice(0, 8)} · {new Date(item.modified).toLocaleString(idioma)}</option>)}
            </Campo>}
        </>}
        {retomandoCodex && <>
          <dl className={estilos.franja}>
            <div><dt>{t("sesiones.retomar")}</dt><dd>{guardadaElegida?.preview || retomarId.slice(0, 8)}</dd></div>
            {guardadaElegida?.directory && <div><dt>{t("carpetaTrabajo.carpeta")}</dt><dd>{guardadaElegida.directory}</dd></div>}
            {guardadaElegida?.branch && <div><dt>{t("contexto.rama")}</dt><dd>{guardadaElegida.branch}</dd></div>}
          </dl>
          <Boton tamano="sm" onClick={limpiarGuardado}>{t("sesiones.retomarNueva")}</Boton>
        </>}
        {opcionesCodex && <>
          <Boton tamano="sm" variante="fantasma" aria-expanded={historialCodex} aria-controls={idHistorial}
            onClick={() => setHistorialCodex(!historialCodex)}>{t(historialCodex ? "transcripciones.ocultar" : "transcripciones.abrir")}</Boton>
          {historialCodex && <div id={idHistorial}>
            <Transcripciones projectId={projectId} agent="codex" alRetomar={item => void abrir(item)} />
          </div>}
        </>}
      </fieldset>}
      {opcionesClaude && retomarId && carpeta === "isolated" && <Aviso tono="info">{t("sesiones.retomarCarpetaActual")}</Aviso>}
      {automatico && carpetaVista === "isolated" && <Aviso tono="info">{t(workspace && workspace.shared > 0 ? "carpetaTrabajo.automaticaOcupada" : "carpetaTrabajo.automaticaElegida")}</Aviso>}
      {automatico && carpetaVista === "current" && workspace && workspace.shared > 0 && <Aviso tono="atencion">{t("carpetaTrabajo.avisar")}</Aviso>}
      {decidirAMano && workspace && <SeleccionCarpeta estado={workspace} seleccion={carpetaVista} cambiar={setCarpeta} ocupado={ocupado || consultandoSeleccionCodex} continuar={abrir} />}
      <div className={estilos.sesiones}>
        {!decidirAMano && <Boton variante="primario" type="submit" enCurso={ocupado} disabled={consultandoSeleccionCodex}>{usarChat ? t("sesiones.iniciarChat") : t("sesiones.iniciar")}</Boton>}
        <Boton onClick={() => {setDesdeObjetivo(false); setMostrando(false);}} disabled={ocupado}>{t("accion.cancelar")}</Boton>
      </div>
    </form>}
    {sesionTerminal && <dl className={estilos.franja} aria-label={t("contexto.etiqueta")}>
      {contexto}
      <div><dt>{t("contexto.estado")}</dt><dd>{sesionTerminal.running ? t("sesiones.activa") : t("sesiones.terminada")}</dd></div>
      {!sesionTerminal.running && sesionTerminal.agentSessionId &&
        <div><dt>{t("sesiones.reanudar")}</dt><dd>
          <Boton tamano="sm" disabled={ocupado} title={t("sesiones.reanudarAyuda")} aria-label={t("sesiones.reanudarAccion")}
            onClick={() => void reanudar(sesionTerminal)}>{t("sesiones.reanudarBoton")}</Boton>
        </dd></div>}
      {sesionTerminal.running && puedeCambiarModelo(sesionTerminal) && <div><dt>{t("sesiones.modelo")}</dt><dd>
        <CambiarModelo key={sesionTerminal.id} proyecto={proyecto} agente={sesionTerminal.agent} terminal
          modelos={modelos[sesionTerminal.agent] ?? []} nombres={nombresModelo} esfuerzos={esfuerzos[sesionTerminal.agent] ?? []}
          aplicar={cambio => reanudar(sesionTerminal, cambio)} />
      </dd></div>}
      <div><dt>{t("contexto.rama")}</dt><dd>{sesionTerminal.branch ?? t("contexto.sinDato")}</dd></div>
      {sesionTerminal.workItem && <div><dt>{t("panelSesion.ficha")}</dt><dd>{sesionTerminal.workItem.id} · {sesionTerminal.workItem.title}</dd></div>}
      {modoSesion && <div><dt>{t("panelSesion.modo")}</dt><dd>{modoSesion === "foundation" ? t("panelSesion.fundacion") : modoSesion}{fuenteModo && <span className={estilos.secundarioFranja}> · {fuenteModo}</span>}</dd></div>}
      {!modoSesion && sesionTerminal.workItem && <div><dt>{t("panelSesion.modo")}</dt><dd>{t("modo.sinDecidir")}</dd></div>}
      {niveles[sesionTerminal.agent] && <div><dt>{t("contexto.permisos")}</dt><dd>
        <Insignia tono={niveles[sesionTerminal.agent] === "bypass" ? "error" : "neutro"}>{t(
          niveles[sesionTerminal.agent] === "bypass" ? "contexto.nivel.bypass"
            : niveles[sesionTerminal.agent] === "estricto" ? "contexto.nivel.estricto" : "contexto.nivel.balanceado")}</Insignia>
        <span className={estilos.secundarioFranja}> · {t("contexto.nivelFuente")}</span>
      </dd></div>}
      <div><dt>{t("contexto.espacio")}</dt><dd>{sesionTerminal.isolated ? t("contexto.espacioWorktree") : t("contexto.espacioProyecto")}</dd></div>
    </dl>}
    {seleccionada?.directory && seleccionada.directory !== workspace?.directory &&
      <p className={estilos.rutaSesion}>{t("sesiones.carpeta")} <strong>{seleccionada.directory}</strong></p>}
    {recuperacionTraslado && seleccionada?.id === recuperacionTraslado.id && <Aviso tono="info">
      {t("traslado.recuperacion")} <strong>{recuperacionTraslado.path}</strong>
    </Aviso>}
    {seleccionada?.kind === "chat" && seleccionada.agent === "codex" && !seleccionada.running && !mostrando && !falloChat && !arrancandoChat &&
      (seleccionada.persisted && seleccionada.agentSessionId
        ? <div>
          <div className={estilos.sesiones}><Boton tamano="sm" disabled={ocupado}
            onClick={() => retomarChatGuardado(seleccionada)}>{t("sesiones.retomarGuardada")}</Boton></div>
          <TrasladoChat key={seleccionada.id} projectId={proyecto} id={seleccionada.id} ocupado={ocupado}
            alTrasladar={(nueva, recuperacion) => {
              setRecuperacionTraslado(recuperacion ? {id:nueva.id, path:recuperacion} : undefined);
              setLista(actuales => (actuales ?? []).map(s => s.id === seleccionada.id ? nueva : s));
              setVisitadas(anteriores => new Set([...anteriores].filter(id => id !== seleccionada.id).concat(nueva.id)));
              seleccionar(nueva.id);
            }} />
        </div>
        : <Aviso tono="info">{t("sesiones.retomarEfimera")}</Aviso>)}
    {lista.map(s => s.kind === "chat" && visitadas.has(s.id) && <ChatAgente key={s.id} sesion={s} perfil={perfiles[s.agent]}
      opciones={{modelos: modelos[s.agent] ?? [], esfuerzos: esfuerzos[s.agent] ?? [], nombres: nombresModelo}}
      visible={s.id === actual} suspendida={s.id === cerrandoId}
      initialMessage={borradorObjetivo?.id === s.id ? borradorObjetivo.texto : undefined}
      enviarAlAbrir={borradorObjetivo?.id === s.id && borradorObjetivo.auto === true} onSendInitial={() => {
        if (borradorObjetivo?.ficha) {
          setFichaOmitida(borradorObjetivo.ficha);
          setDesdeObjetivo(false);
        } else {
          limpiarObjetivo();
        }
        setBorradorObjetivo(undefined);
      }}
      onStop={() => setLista(items => items?.map(item => item.id === s.id && item.running ? {...item,running:false} : item) ?? [])} />)}
    {lista.map(s => s.kind !== "chat" && visitadas.has(s.id) && <PanelTerminal key={s.id} sesion={s} historial={historial}
      visible={s.id === actual} suspendida={s.id === cerrandoId} alParar={() => {
        if (s.running) setLista(actuales => actuales?.map(item => item.id === s.id ? {...item,running:false} : item) ?? []);
      }} contexto={<div className={estilos.contexto}>
        <PanelSesion sesion={s} detalles={[{etiqueta:t("sesiones.cambio.alIniciar"), valor:s.model},
          {etiqueta:t("sesiones.cambio.esfuerzo"), valor:s.effort ? etiquetaEsfuerzo(idioma, s.effort) : undefined}]} />{s.id === actual && guardado}
      </div>} />)}
    {!seleccionada && !falloChat && !arrancandoChat && <>{!mostrando && <section className={estilos.vacio} aria-labelledby={`${idVacio}-t`}>
      <h2 id={`${idVacio}-t`}>{t("sesiones.vacio")}</h2>
      <p>{t("sesiones.vacioDetalle")}</p>
    </section>}{guardado}</>}
  </div>;
}
