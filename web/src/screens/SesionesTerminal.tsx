import { useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { claveIdentidadTrabajo, type TrabajoDatos } from "./Trabajo";
import { ObjetivoSesion } from "./ObjetivoSesion";
import { borrarObjetivo, leerObjetivo } from "./preferenciasGUI";
import { OpcionesChatCodex, useCatalogoCodex } from "../agents/modelosCodex";
import { ChatAgente } from "../agents/ChatAgente";
import { chatAPI, ErrorInicioChat, type PerfilChat, type SesionChat } from "../agents/chatApi";
import { PanelSesion } from "./PanelSesion";
import { GuardarSesion } from "./GuardarSesion";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { Icono } from "../ui/Icono";
import { ConfirmarCierreSesion } from "./ConfirmarCierreSesion";
import { ErrorCarpetaCompartida, terminalAPI, type CarpetaTrabajo, type DirectorioSesion, type UnidadTrabajo, type SesionTerminal } from "./terminalApi";
import { SeleccionCarpeta } from "./SeleccionCarpeta";
import { medirTerminal, TerminalMedicion, TerminalViewport } from "./TerminalViewport";
import estilos from "./SesionesTerminal.module.css";

const textos = {
  es: {
    compartirCupo:"Compartir cupo con el panel",
    explicarCupo:"La línea de estado de esta terminal se usa para compartir el cupo de 5 horas y 7 días. Los datos quedan en este panel.",
    carga:"Cargando sesiones", iniciarChat:"Abrir chat", conectando:"Conectando con el agente",
    reintentarChat:"Reintentar chat", editarChat:"Cambiar opciones", abrirTerminal:"Abrir en terminal", abrirWorktree:"Abrir terminal en un worktree nuevo",
    falloChat: (name: string) => `No se pudo iniciar el chat de ${name}`,
    causasChat: {
      agent_missing: "No se encontró la CLI. Instalála o revisá el PATH y volvé a intentarlo.",
      agent_launch: "No se pudo ejecutar la CLI. Comprobá que abra desde la terminal.",
      agent_protocol: "La CLI no respondió con un protocolo compatible. Actualizala o abrila en terminal.",
      agent_subscription: "No hay una sesión de suscripción activa. Iniciá sesión en la CLI y volvé a intentar el chat.",
      agent_policy: "La CLI no pudo verificar los permisos requeridos para el chat. Podés usar la terminal.",
      invalid_model: "El modelo o el esfuerzo elegido ya no está disponible. Cambiá las opciones del chat.",
      agent_start: "La CLI no pudo iniciar el chat. Probá de nuevo o abrí la terminal para comprobar el agente.",
      project_unavailable: "La carpeta del proyecto no está disponible. Verificá que exista y sea accesible.",
      workspace_unavailable: "No se pudo crear el worktree. Revisá el repositorio o elegí la carpeta actual.",
      busy: "Se alcanzó el límite de sesiones. Cerrá una y volvé a intentarlo.",
      shared_directory: "Otra sesión está usando esta carpeta. Revisá las opciones para compartirla o crear un worktree.",
      conflict: "El panel rechazó el arranque por un conflicto. Revisá las sesiones abiertas y volvé a intentarlo.",
    },
    nueva:"Nueva sesión", clase:"Interfaz de sesión", chat:"Chat", elegirTerminal:"Terminal", ventana:"Este chat enviará los mensajes y el contenido de los archivos del proyecto que lea al proveedor configurado en el agente.", agente:"Agente detectado", iniciar:"Abrir terminal",
    cerrar: (nombre: string) => `Cerrar sesión ${nombre}`,
    cancelar:"Cancelar", vacio:"Todavía no hay sesiones abiertas.", activos:"Sesiones del proyecto",
    terminal:"Agente en terminal", carpeta:"Carpeta", finalizada:"La terminal terminó.",
    modelo:"Modelo", predeterminado:"Predeterminado", activa:"Activa", terminada:"Finalizada", archivada:"Historial",
    buscandoFicha:"Consultando la ficha",
    fichaNoDisponible:(id:string) => `No se pudo vincular la ficha ${id}. Revisá la asignación en Trabajo.`,
    trabajo:(ficha:UnidadTrabajo) => `Trabajar en la ficha ${ficha.id} · ${ficha.title}`,
    error:"No se pudo completar la operación de terminal.", noInstalado:"No se detectó un agente con CLI interactiva.",
    noSoportado:"La terminal integrada no está verificada para este entorno.",
    reconectar:"Reconectar", interrumpida:"Conexión interrumpida. Podés reconectar.",
    incompleta:"El búfer descartó parte de la salida anterior.", historial:"Sesión anterior", volverAbrir:"Nueva sesión",
  },
  en: {
    compartirCupo:"Share quota with the panel",
    explicarCupo:"The status line in this terminal shares the 5-hour and 7-day quota. The data stays in this panel.",
    carga:"Loading sessions", iniciarChat:"Open chat", conectando:"Connecting to the agent",
    reintentarChat:"Retry chat", editarChat:"Change options", abrirTerminal:"Open in terminal", abrirWorktree:"Open terminal in a new worktree",
    falloChat: (name: string) => `Could not start chat with ${name}`,
    causasChat: {
      agent_missing: "The CLI was not found. Install it or check your PATH and try again.",
      agent_launch: "The CLI could not run. Check that it opens from your terminal.",
      agent_protocol: "The CLI did not respond with a compatible protocol. Update it or open it in a terminal.",
      agent_subscription: "There is no active subscription session. Sign in from the CLI and retry chat.",
      agent_policy: "The CLI could not verify the permissions required for chat. You can use the terminal.",
      invalid_model: "The selected model or effort is no longer available. Change the chat options.",
      agent_start: "The CLI could not start chat. Try again or open a terminal to check the agent.",
      project_unavailable: "The project folder is unavailable. Check that it exists and is accessible.",
      workspace_unavailable: "The worktree could not be created. Check the repository or choose the current folder.",
      busy: "The session limit was reached. Close a session and try again.",
      shared_directory: "Another session is using this folder. Review the options to share it or create a worktree.",
      conflict: "A conflict prevented the panel from starting chat. Check open sessions and try again.",
    },
    nueva:"New session", clase:"Session interface", chat:"Chat", elegirTerminal:"Terminal", ventana:"This chat sends messages and the contents of the project files it reads to the provider configured in the agent.", agente:"Detected agent", iniciar:"Open terminal",
    cerrar: (nombre: string) => `Close session ${nombre}`,
    cancelar:"Cancel", vacio:"No open sessions yet.", activos:"Project sessions",
    terminal:"Agent terminal", carpeta:"Folder", finalizada:"The terminal exited.",
    modelo:"Model", predeterminado:"Default", activa:"Active", terminada:"Ended", archivada:"History",
    buscandoFicha:"Looking up the work item",
    fichaNoDisponible:(id:string) => `Could not link ${id}. Check the assignment in Work.`,
    trabajo:(ficha:UnidadTrabajo) => `Work on ${ficha.id} · ${ficha.title}`,
    error:"The terminal operation could not be completed.", noInstalado:"No interactive agent CLI was detected.",
    noSoportado:"The integrated terminal is unverified for this environment.",
    oddTitulo:"Delivery criteria", odd:"Review the criteria agreed for this session.",
    reconectar:"Reconnect", interrumpida:"Connection interrupted. You can reconnect.",
    incompleta:"The buffer dropped some earlier output.", historial:"Past session", volverAbrir:"New session",
  },
} as const;

type Sesion = SesionTerminal | SesionChat;
type RazonChat = keyof typeof textos.es.causasChat;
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

function PanelTerminal({sesion, visible, suspendida, historial, alParar}: {
  sesion: SesionTerminal; visible: boolean; suspendida: boolean; historial: number; alParar: () => void;
}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const [desconectada,setDesconectada] = useState(false);
  const [incompleta,setIncompleta] = useState(false);
  const [reintento,setReintento] = useState(0);
  return <section className={estilos.panel} hidden={!visible}>
    <h2>{t.terminal}</h2>
    {desconectada && <><Aviso tono="atencion">{t.interrumpida}</Aviso>
      <Boton onClick={() => setReintento(n => n+1)}>{t.reconectar}</Boton></>}
    {incompleta && <Aviso tono="atencion">{t.incompleta}</Aviso>}
    <TerminalViewport key={sesion.archived ? historial : 0} sesion={sesion} etiqueta={t.terminal} visible={visible && !suspendida}
      reintento={reintento} alError={() => setDesconectada(true)} alConectar={() => setDesconectada(false)}
      alPerderSalida={() => setIncompleta(true)} alParar={alParar} />
    {!sesion.running && <p role="status">{sesion.archived ? t.historial : t.finalizada}</p>}
  </section>;
}

export function SesionesTerminal({projectId, chatId, fichaId}: {projectId: string; chatId?: string; fichaId?: string}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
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
  const [preferenciaModelo, setPreferenciaModelo] = useState<{agente?: string; modelo?: string}>();
  const [modelo, setModelo] = useState("");
  const [esfuerzo, setEsfuerzo] = useState("");
  const [fichaResuelta, setFichaResuelta] = useState<{projectId: string; id: string; ficha?: UnidadTrabajo}>();
  const [mostrando, setMostrando] = useState(false);
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState(false);
  const [workspace, setWorkspace] = useState<CarpetaTrabajo>();
  const [carpeta, setCarpeta] = useState<DirectorioSesion>("current");
  const [captura,setCaptura] = useState(false);
  const [cupoDisponible, setCupoDisponible] = useState(false);
  const [compartirCupo, setCompartirCupo] = useState(false);
  const ayudaCupo = useId();
  const [historial,setHistorial] = useState(0);
  const [perfiles, setPerfiles] = useState<Record<string, PerfilChat>>({});
  const [usarChat,setUsarChat] = useState(false);
  const ofreceCupo = cupoDisponible && agente === "claude" && !usarChat;
  const chatCodex = usarChat && agente === "codex" && perfiles.codex?.chat;
  const catalogoCodex = useCatalogoCodex(mostrando && chatCodex ? projectId : undefined);
  const [arrancandoChat, setArrancandoChat] = useState(false);
  const [falloChat, setFalloChat] = useState<{solicitud: SolicitudSesion; razon: RazonChat}>();
  const [borradorObjetivo, setBorradorObjetivo] = useState<{id: string; texto: string; ficha?: string}>();
  const clave = `active-stack.terminal-selection.${projectId ?? ""}`;
  const [cierre, setCierre] = useState<{id: string; nombre: string}>();
  const [cerrandoId, setCerrandoId] = useState("");
  const medida = useRef<HTMLDivElement>(null);
  const pestanas = useRef<HTMLDivElement>(null);
  const restaurarFoco = useRef(false);

  function seleccionar(id:string) {
    setActual(id); setError(false);
    if (id) setVisitadas(anteriores => anteriores.has(id) ? anteriores : new Set(anteriores).add(id));
    sessionStorage.setItem(clave,id);
  }

  useLayoutEffect(() => {
    if (!restaurarFoco.current) return;
    restaurarFoco.current = false;
    const siguiente = pestanas.current?.querySelector<HTMLButtonElement>('[aria-pressed="true"], [data-nueva]:only-child');
    siguiente?.focus();
  }, [lista]);

  useEffect(() => {
    const control = new AbortController();
    void terminalAPI.listar(projectId, control.signal).then(datos => {
      if (control.signal.aborted) return;
      const sesiones = sesionesDe(datos);
      setLista(sesiones);
      setPerfiles(datos.chatDrivers ?? {});
      setWorkspace(datos.workspace);
      if (datos.workspace?.createAllowed && datos.workspace.shared > 0) setCarpeta("isolated");
      setProgramas(datos.programs);
      setSoportado(datos.supported);
      setModelos(datos.models ?? {});
      setPreferenciaModelo({agente:datos.defaultAgent, modelo:datos.defaultModel});
      const preferido = datos.programs.find(p => p.id === (objetivo?.agente || datos.defaultAgent));
      setAgente(preferido?.id ?? datos.programs[0]?.id ?? "");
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

  if (!lista) return <EstadoCarga etiqueta={t.carga} />;
  const seleccionada = lista.find(s => s.id === actual);
  const sesion = seleccionada?.kind === "chat" ? undefined : seleccionada;
  const proyecto = projectId;
  const chatActivo = seleccionada?.kind === "chat";
  const fichaVisible = fichaId && fichaId !== fichaOmitida ? fichaId : undefined;
  const consultaFicha = fichaResuelta?.projectId === projectId && fichaResuelta.id === fichaVisible
    ? fichaResuelta : undefined;
  const ficha = consultaFicha?.ficha;
  const sesionFicha = ficha && (seleccionada?.workItem?.id === ficha.id ? seleccionada :
    lista.find(s => s.running && s.workItem?.id === ficha.id));
  const enSesionFicha = Boolean(sesionFicha && sesionFicha.id === actual);
  const problemaPendiente = fichaVisible ? ficha && t.trabajo(ficha) : objetivo?.problema;
  const puedeAbrirTerminal = soportado && falloChat &&
    !["agent_missing", "busy", "project_unavailable", "shared_directory", "workspace_unavailable"].includes(falloChat.razon);
  const puedePreparar = Boolean(problemaPendiente && !sesionFicha && soportado && programas.length);
  const modelosDelAgente = agente === "codex" ? [] : modelos[agente] ?? [];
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
    setOcupado(true); setArrancandoChat(true); setMostrando(false); setFalloChat(undefined); setError(false);
    try {
      const {id, running, session} = await chatAPI.iniciar(proyecto, solicitud.agente, solicitud.carpeta, solicitud.compartir, solicitud.workItem, solicitud.model, solicitud.effort);
      if (solicitud.borrador) setBorradorObjetivo({id, ...solicitud.borrador});
      incorporar({kind:"chat", ...(session ?? {id, running, projectId:proyecto,
        directory:solicitud.ruta, agent:solicitud.agente, agentName:solicitud.nombre, workItem:solicitud.workItem, isolated:solicitud.carpeta === "isolated"})});
    } catch (e) {
      const razon = e instanceof ErrorInicioChat && Object.hasOwn(t.causasChat, e.razon) ? e.razon as RazonChat : "agent_start";
      setFalloChat({solicitud, razon});
    } finally { setOcupado(false); setArrancandoChat(false); }
  }

  async function recuperarOpciones(solicitud: SolicitudSesion, chat: boolean) {
    setOcupado(true); setError(false);
    setAgente(solicitud.agente);
    setModelo(chat || solicitud.agente !== "codex" ? solicitud.model ?? "" : "");
    setEsfuerzo(chat ? solicitud.effort ?? "" : "");
    setUsarChat(chat);
    setCompartirCupo(!chat && solicitud.shareClaudeQuota === true);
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
        shareClaudeQuota: solicitud.shareClaudeQuota,
      });
      incorporar(nueva);
    } catch (e) {
      if (e instanceof ErrorCarpetaCompartida) {
        await recuperarOpciones(solicitud, false);
      } else setError(true);
    } finally { setOcupado(false); }
  }

  async function abrir() {
    if (ocupado || !agente || consultandoSeleccionCodex) return;
    const solicitud = {agente, workItem: desdeObjetivo ? ficha : undefined,
      model: chatCodex ? modeloCodex?.id : modelosDelAgente.includes(modelo) ? modelo : undefined,
      effort: chatCodex ? esfuerzoCodex?.id : undefined,
      shareClaudeQuota: ofreceCupo && compartirCupo ? true as const : undefined,
      carpeta: workspace ? carpeta : "current" as const,
      nombre: programas.find(p => p.id === agente)?.name ?? agente, ruta: workspace?.directory ?? "",
      compartir: Boolean(workspace && carpeta === "current" && workspace.shared > 0),
      borrador: desdeObjetivo && problemaPendiente ? {texto: problemaPendiente, ficha: fichaVisible} : undefined};
    if (usarChat && perfiles[agente]?.chat) await iniciarChat(solicitud);
    else await abrirTerminal(solicitud);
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
    if (anteriores.find(item => item.id === s.id)?.running) setCierre({id: s.id, nombre});
    else await cerrar(s.id, anteriores);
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
  return <div className={estilos.pantalla}>
    <div ref={pestanas} role="group" aria-label={t.activos} className={estilos.sesiones}>
      {lista.map((s, i) => {
        const nombre = [s.workItem?.id, s.agentName, s.kind === "chat" ? t.chat : undefined, i+1].filter(Boolean).join(" · ");
        const estado = s.running ? t.activa : s.kind !== "chat" && s.archived ? t.archivada : t.terminada;
        const idEstado = `estado-sesion-${s.id}`;
        return <div className={estilos.pestana} key={s.id}>
          <Boton aria-pressed={s.id === actual} aria-label={nombre} aria-describedby={idEstado}
            disabled={ocupado} onClick={() => seleccionar(s.id)}>
            <span>{nombre}<span id={idEstado} className={estilos.estadoSesion}>{estado}</span></span>
          </Boton>
          <Boton variante="fantasma" icono={<Icono nombre="cerrar" />}
            aria-label={t.cerrar(nombre)} title={t.cerrar(nombre)} disabled={ocupado}
            onClick={() => void pedirCierre(s, nombre)} />
        </div>;
      })}
      <Boton data-nueva disabled={ocupado || !soportado || !programas.length}
        onClick={() => {setFalloChat(undefined); setDesdeObjetivo(false); setModelo(""); setEsfuerzo(""); setCompartirCupo(false); setMostrando(!mostrando);}}>{t.nueva}</Boton>
    </div>
    {cierre && <ConfirmarCierreSesion titulo={t.cerrar(cierre.nombre)} cancelar={() => setCierre(undefined)} confirmar={() => {
      setCierre(undefined);
      void cerrar(cierre.id);
    }} />}
    {((mostrando && !usarChat) || puedeAbrirTerminal) && <TerminalMedicion nodo={medida} />}
    {arrancandoChat && <EstadoCarga etiqueta={t.conectando} />}
    {falloChat && <section className={estilos.panel}>
      <h2>{t.falloChat(falloChat.solicitud.nombre)}</h2>
      <Aviso tono="error">{t.causasChat[falloChat.razon]}</Aviso>
      {falloChat.solicitud.ruta && <p className={estilos.carpeta}>{falloChat.solicitud.ruta}</p>}
      <div className={estilos.sesiones}>
        {falloChat.razon !== "shared_directory" && falloChat.razon !== "invalid_model" && <Boton disabled={ocupado} onClick={() => void iniciarChat(falloChat.solicitud)}>{t.reintentarChat}</Boton>}
        {puedeAbrirTerminal && <Boton variante="primario" enCurso={ocupado}
          onClick={() => void abrirTerminal(falloChat.solicitud, true)}>{falloChat.solicitud.carpeta === "isolated" ? t.abrirWorktree : t.abrirTerminal}</Boton>}
        <Boton disabled={ocupado} onClick={() => void recuperarOpciones(falloChat.solicitud, true)}>{t.editarChat}</Boton>
        <Boton disabled={ocupado} onClick={() => setFalloChat(undefined)}>{t.cancelar}</Boton>
      </div>
    </section>}
    {fichaVisible && !consultaFicha && <EstadoCarga etiqueta={t.buscandoFicha} />}
    {fichaVisible && consultaFicha && !ficha && <Aviso tono="atencion">{t.fichaNoDisponible(fichaVisible)}</Aviso>}
    {problemaPendiente && (!chatActivo || (ficha && !enSesionFicha)) && !mostrando &&
      <ObjetivoSesion problema={problemaPendiente} agente={agenteObjetivo?.name} ficha={ficha}
      vinculada={enSesionFicha} ir={sesionFicha && !enSesionFicha ? () => seleccionar(sesionFicha.id) : undefined}
      traspaso={Boolean(agenteObjetivo && perfiles[agenteObjetivo.id]?.chat)} preparar={puedePreparar ? () => {
        setAgente(agenteObjetivo.id);
        setModelo("");
        setEsfuerzo("");
        setCompartirCupo(false);
        setUsarChat(Boolean(perfiles[agenteObjetivo.id]?.chat));
        setDesdeObjetivo(true);
        setMostrando(true);
      } : undefined} quitar={quitarObjetivoVisible} />}
    {error && <Aviso tono="error">{t.error}</Aviso>}
    {!error && (!soportado ? <Aviso tono="atencion">{t.noSoportado}</Aviso>
      : programas.length === 0 ? <Aviso tono="info">{t.noInstalado}</Aviso> : null)}
    {mostrando && <form className={estilos.panel} onSubmit={e => {e.preventDefault(); if (!workspace) void abrir();}}>
      <h2>{t.nueva}</h2>
      <Campo como="select" etiqueta={t.agente} value={agente} onChange={e => {setAgente(e.target.value); setModelo(""); setEsfuerzo(""); setCompartirCupo(false); setUsarChat(false);}}>
        {programas.map(programa => <option key={programa.id} value={programa.id}>{programa.name}</option>)}
      </Campo>
      {modelosDelAgente.length > 0 && <Campo como="select" etiqueta={t.modelo} value={modelo} onChange={e => setModelo(e.target.value)}>
        <option value="">{t.predeterminado}{modeloPredeterminado && ` · ${modeloPredeterminado}`}</option>
        {modelosDelAgente.map(opcion => <option key={opcion}>{opcion}</option>)}
      </Campo>}
      {desdeObjetivo && ficha && <p>{ficha.id} · {ficha.title}{ficha.mode && ` · ${ficha.mode}`}</p>}
      {perfiles[agente]?.chat && <Campo como="select" etiqueta={t.clase} value={usarChat ? "chat" : "terminal"} onChange={e => {setCompartirCupo(false); setUsarChat(e.target.value === "chat");}}>
        <option value="terminal">{t.elegirTerminal}</option><option value="chat">{t.chat}</option>
      </Campo>}
      {chatCodex && <OpcionesChatCodex resultado={catalogoCodex.resultado} reintentar={catalogoCodex.reintentar}
        opcionRetirada={Boolean(modelo && !modeloCodex || esfuerzo && !esfuerzoCodex)} modelo={modeloCodex} esfuerzo={esfuerzoCodex?.id ?? ""}
        cambiarModelo={id => {setModelo(id); setEsfuerzo("");}} cambiarEsfuerzo={setEsfuerzo} />}
      {perfiles[agente]?.chat && usarChat && <Aviso tono="info">{t.ventana}</Aviso>}
      {ofreceCupo && <div className={estilos.cupoConsentimiento}>
        <label><input type="checkbox" checked={compartirCupo} onChange={e => setCompartirCupo(e.target.checked)}
          aria-describedby={ayudaCupo} disabled={ocupado} />{t.compartirCupo}</label>
        <p id={ayudaCupo}>{t.explicarCupo}</p>
      </div>}
      {workspace && <SeleccionCarpeta estado={workspace} seleccion={carpeta} cambiar={setCarpeta} ocupado={ocupado || consultandoSeleccionCodex} continuar={abrir} />}
      <div className={estilos.sesiones}>
        {!workspace && <Boton variante="primario" type="submit" enCurso={ocupado} disabled={consultandoSeleccionCodex}>{usarChat ? t.iniciarChat : t.iniciar}</Boton>}
        <Boton onClick={() => {setDesdeObjetivo(false); setMostrando(false);}} disabled={ocupado}>{t.cancelar}</Boton>
      </div>
    </form>}
    {seleccionada?.directory && <p className={estilos.rutaSesion}>
      {t.carpeta} <strong>{seleccionada.directory}{seleccionada.branch ? ` · ${seleccionada.branch}` : ""}</strong>
    </p>}
    {lista.map(s => s.kind === "chat" && visitadas.has(s.id) && <ChatAgente key={s.id} sesion={s} perfil={perfiles[s.agent]}
      visible={s.id === actual} suspendida={s.id === cerrandoId}
      initialMessage={borradorObjetivo?.id === s.id ? borradorObjetivo.texto : undefined} onSendInitial={() => {
        if (borradorObjetivo?.ficha) {
          setFichaOmitida(borradorObjetivo.ficha);
          setDesdeObjetivo(false);
        } else {
          limpiarObjetivo();
        }
        setBorradorObjetivo(undefined);
      }}
      onStop={() => setLista(items => items?.map(item => item.id === s.id && item.running ? {...item,running:false} : item) ?? [])} />)}
    <div className={estilos.columnas} hidden={!sesion}>
      {lista.map(s => s.kind !== "chat" && visitadas.has(s.id) && <PanelTerminal key={s.id} sesion={s} historial={historial}
        visible={s.id === actual} suspendida={s.id === cerrandoId} alParar={() => {
          if (s.running) setLista(actuales => actuales?.map(item => item.id === s.id ? {...item,running:false} : item) ?? []);
        }} />)}
      {sesion && <div className={estilos.contexto}><PanelSesion key={sesion.id} sesion={sesion} detalles={[{etiqueta:t.modelo, valor:sesion.model}]} />{guardado}</div>}
    </div>
    {!seleccionada && !falloChat && !arrancandoChat && <>{!mostrando && <p>{t.vacio}</p>}{guardado}</>}
  </div>;
}
