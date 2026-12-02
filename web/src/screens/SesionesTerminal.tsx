import { useEffect, useState } from "react";
import { ObjetivoSesion } from "./ObjetivoSesion";
import { borrarObjetivo, leerObjetivo } from "./preferenciasGUI";
import { ChatAgente, type PerfilChat } from "../agents/ChatAgente";
import { GuardarSesion } from "./GuardarSesion";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga } from "../ui";
import { ErrorCarpetaCompartida, terminalAPI, type CarpetaTrabajo, type DirectorioSesion, type ModoTrabajo, type SesionTerminal } from "./terminalApi";
import { SeleccionCarpeta } from "./SeleccionCarpeta";
import { TerminalViewport } from "./TerminalViewport";
import estilos from "./SesionesTerminal.module.css";

const textos = {
  es: {
    proyecto:"Elegí un proyecto registrado para iniciar una sesión.", volver:"Ver proyectos", carga:"Cargando sesiones",
    nueva:"Nueva sesión", clase:"Interfaz de sesión", chat:"Chat", elegirTerminal:"Terminal", ventana:"Este chat enviará los mensajes al proveedor configurado en el agente.", cerrar:"Cerrar terminal", agente:"Agente detectado", modo:"Modo de trabajo", iniciar:"Abrir terminal",
    cancelar:"Cancelar", vacio:"Todavía no hay sesiones abiertas.", activos:"Sesiones del proyecto",
    terminal:"Agente en terminal", carpeta:"Carpeta", accion:"Acción", finalizada:"La terminal terminó.",
    error:"No se pudo completar la operación de terminal.", noInstalado:"No se detectó un agente con CLI interactiva.",
    noSoportado:"La terminal integrada no está verificada para este entorno.", sdd:"Vinculá un change para consultar su progreso.",
    oddTitulo:"Criterios de entrega", odd:"Revisá los criterios acordados para esta sesión.",
    reconectar:"Reconectar", interrumpida:"Conexión interrumpida. Podés reconectar.",
    incompleta:"El búfer descartó parte de la salida anterior.", historial:"Sesión anterior", volverAbrir:"Nueva sesión",
  },
  en: {
    proyecto:"Choose a registered project to start a session.", volver:"View projects", carga:"Loading sessions",
    nueva:"New session", clase:"Session interface", chat:"Chat", elegirTerminal:"Terminal", ventana:"This chat sends messages to the provider configured in the agent.", cerrar:"Close terminal", agente:"Detected agent", modo:"Work mode", iniciar:"Open terminal",
    cancelar:"Cancel", vacio:"No open sessions yet.", activos:"Project sessions",
    terminal:"Agent terminal", carpeta:"Folder", accion:"Action", finalizada:"The terminal exited.",
    error:"The terminal operation could not be completed.", noInstalado:"No interactive agent CLI was detected.",
    noSoportado:"The integrated terminal is unverified for this environment.", sdd:"Link a change to see its task progress.",
    oddTitulo:"Delivery criteria", odd:"Review the criteria agreed for this session.",
    reconectar:"Reconnect", interrumpida:"Connection interrupted. You can reconnect.",
    incompleta:"The buffer dropped some earlier output.", historial:"Past session", volverAbrir:"New session",
  },
} as const;

export function SesionesTerminal({projectId}: {projectId: string | null}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const [objetivo, setObjetivo] = useState(() => leerObjetivo(projectId));
  const [desdeObjetivo, setDesdeObjetivo] = useState(false);
  const [lista, setLista] = useState<SesionTerminal[] | null>(null);
  const [programas, setProgramas] = useState<{id:string; name:string}[]>([]);
  const [soportado, setSoportado] = useState(true);
  const [actual, setActual] = useState("");
  const [agente, setAgente] = useState("");
  const [modo, setModo] = useState<ModoTrabajo>("SDD");
  const [mostrando, setMostrando] = useState(false);
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState(false);
  const [workspace, setWorkspace] = useState<CarpetaTrabajo>();
  const [carpeta, setCarpeta] = useState<DirectorioSesion>("current");
  const [captura,setCaptura] = useState(false);
  const [desconectada,setDesconectada] = useState(false);
  const [incompleta,setIncompleta] = useState(false);
  const [reintento,setReintento] = useState(0);
  const [historial,setHistorial] = useState(0);
  const [perfiles, setPerfiles] = useState<Record<string, PerfilChat>>({});
  const [usarChat,setUsarChat] = useState(false);
  const [chat,setChat] = useState<{projectId:string; directoryChoice:DirectorioSesion; allowShared:boolean; agentId:string; agentName:string; perfil:PerfilChat}>();
  const clave = `active-stack.terminal-selection.${projectId ?? ""}`;

  function seleccionar(id:string) {
    setActual(id); setError(false); setDesconectada(false); setIncompleta(false);
    sessionStorage.setItem(clave,id);
  }

  useEffect(() => {
    if (!projectId) return;
    const control = new AbortController();
    void terminalAPI.listar(projectId, control.signal).then(datos => {
      if (control.signal.aborted) return;
      setLista(datos.sessions);
      setPerfiles(datos.chatDrivers ?? {});
      setWorkspace(datos.workspace);
      if (datos.workspace?.createAllowed && datos.workspace.shared > 0) setCarpeta("isolated");
      setProgramas(datos.programs);
      setSoportado(datos.supported);
      const preferido = datos.programs.find(p => p.id === (objetivo?.agente || datos.defaultAgent));
      setAgente(preferido?.id ?? datos.programs[0]?.id ?? "");
      const anterior = sessionStorage.getItem(clave);
      seleccionar(datos.sessions.find(item => item.id === anterior)?.id ?? datos.sessions[0]?.id ?? "");
      setCaptura(datos.captureEnabled === true);
    }, () => {
      if (!control.signal.aborted) { setLista([]); setError(true); }
    });
    return () => control.abort();
  }, [projectId]);

  if (!projectId) return <><Aviso tono="info">{t.proyecto}</Aviso><a href="#/proyectos">{t.volver}</a></>;
  if (!lista) return <EstadoCarga etiqueta={t.carga} />;
  const sesion = lista.find(s => s.id === actual);
  const proyecto = projectId;
  const chatActivo = chat?.projectId === proyecto ? chat : undefined;
  const puedePreparar = Boolean(objetivo && soportado && !chatActivo && programas.length);
  const agenteObjetivo = programas.find(p => p.id === objetivo?.agente) ?? programas.find(p => p.id === agente) ?? programas[0];
  function limpiarObjetivo() {
    borrarObjetivo(proyecto);
    setObjetivo(null);
    setDesdeObjetivo(false);
  }

  async function abrir() {
    if (ocupado || !agente) return;
    const perfil = perfiles[agente];
    if (usarChat && perfil?.chat) {
      setChat({projectId: proyecto, agentId: agente, agentName: programas.find(p => p.id === agente)?.name ?? agente, perfil, directoryChoice: workspace ? carpeta : "current", allowShared: Boolean(workspace && carpeta === "current" && workspace.shared > 0)});
      setMostrando(false);
      return;
    }
    setOcupado(true); setError(false);
    try {
      const nueva = await terminalAPI.abrir(proyecto, agente, modo, workspace ? carpeta : undefined,
        workspace ? carpeta === "current" && workspace.shared > 0 : undefined);
      setLista(anteriores => [...(anteriores ?? []), nueva]); seleccionar(nueva.id); setMostrando(false);
      if (!nueva.isolated) {
        setWorkspace(dato => dato ? { ...dato, shared: dato.shared + 1 } : dato);
        if (workspace?.createAllowed) setCarpeta("isolated");
      }
    } catch (e) {
      if (e instanceof ErrorCarpetaCompartida) {
        const controlador = new AbortController();
        try {
          const datos = await terminalAPI.listar(proyecto, controlador.signal);
          if (datos.workspace) {
            setWorkspace(datos.workspace);
            setCarpeta(datos.workspace.createAllowed ? "isolated" : "current");
          }
        } catch { setError(true); }
      } else setError(true);
    } finally { setOcupado(false); }
  }

  async function cerrar(id: string) {
    if (ocupado) return;
    setOcupado(true); setError(false);
    try {
      await terminalAPI.cerrar(id);
      const cerrada = lista?.find(s => s.id === id);
      if (cerrada?.running && !cerrada.isolated) setWorkspace(dato => dato ? { ...dato, shared: Math.max(0, dato.shared - 1) } : dato);
      const siguientes = lista?.filter(s => s.id !== id) ?? [];
      setLista(siguientes); seleccionar(siguientes[0]?.id ?? "");
    } catch { setError(true); } finally { setOcupado(false); }
  }

  const guardado = <GuardarSesion projectId={proyecto} activo={captura} alCambiar={(activar,borrar) => {
    setCaptura(activar);
    if (borrar) setHistorial(n => n+1);
  }} />;
  return <>
    <div role="group" aria-label={t.activos} className={estilos.sesiones}>
      {lista.map((s, i) => <Boton key={s.id} aria-pressed={s.id === actual}
        variante={s.id === actual ? "primario" : "secundario"} onClick={() => {setChat(undefined); seleccionar(s.id);}}>
        {s.agentName} · {i+1}
      </Boton>)}
      <Boton disabled={!soportado || !programas.length || Boolean(chatActivo)} onClick={() => setMostrando(!mostrando)}>{t.nueva}</Boton>
    </div>
    {chatActivo && <ChatAgente key={proyecto} projectId={proyecto} agentId={chatActivo.agentId} agentName={chatActivo.agentName} perfil={chatActivo.perfil} directoryChoice={chatActivo.directoryChoice} allowShared={chatActivo.allowShared}
      initialMessage={desdeObjetivo ? objetivo?.problema : undefined} onSendInitial={limpiarObjetivo}
      onClose={() => setChat(undefined)} onTerminal={() => {setChat(undefined); setAgente(chatActivo.agentId); setUsarChat(false); setMostrando(true);}} />}
    {objetivo && !chatActivo && <ObjetivoSesion problema={objetivo.problema} agente={agenteObjetivo?.name}
      traspaso={agenteObjetivo?.id === "claude"} preparar={puedePreparar ? () => {
        setAgente(agenteObjetivo.id);
        setUsarChat(agenteObjetivo.id === "claude");
        setDesdeObjetivo(true);
        setMostrando(true);
      } : undefined} quitar={limpiarObjetivo} />}
    {error && <Aviso tono="error">{t.error}</Aviso>}
    {!error && (!soportado ? <Aviso tono="atencion">{t.noSoportado}</Aviso>
      : programas.length === 0 ? <Aviso tono="info">{t.noInstalado}</Aviso> : null)}
    {mostrando && <form className={estilos.panel} onSubmit={e => {e.preventDefault(); if (!workspace) void abrir();}}>
      <h2>{t.nueva}</h2>
      <label>{t.agente}<select value={agente} onChange={e => {setAgente(e.target.value); setUsarChat(false);}}>
        {programas.map(programa => <option key={programa.id} value={programa.id}>{programa.name}</option>)}
      </select></label>
      <label>{t.modo}<select value={modo} onChange={e => setModo(e.target.value === "ODD" ? "ODD" : "SDD")}>
        <option>SDD</option><option>ODD</option>
      </select></label>
      {perfiles[agente]?.chat && <label>{t.clase}<select value={usarChat ? "chat" : "terminal"} onChange={e => setUsarChat(e.target.value === "chat")}>
        <option value="terminal">{t.elegirTerminal}</option><option value="chat">{t.chat}</option>
      </select></label>}
      {perfiles[agente]?.chat && usarChat && <Aviso tono="info">{t.ventana}</Aviso>}
      {workspace && <SeleccionCarpeta estado={workspace} seleccion={carpeta} cambiar={setCarpeta} ocupado={ocupado} continuar={abrir} />}
      <div className={estilos.sesiones}>
        {!workspace && <Boton variante="primario" type="submit" enCurso={ocupado}>{t.iniciar}</Boton>}
        <Boton onClick={() => setMostrando(false)} disabled={ocupado}>{t.cancelar}</Boton>
      </div>
    </form>}
    {!chatActivo && (sesion ? <div className={estilos.columnas}>
      <section className={estilos.panel}>
        <h2>{t.terminal}</h2>
        <p className={estilos.carpeta}>{t.carpeta}: {sesion.directory}{sesion.branch ? " · " + sesion.branch : ""}</p>
        {desconectada && <><Aviso tono="atencion">{t.interrumpida}</Aviso>
          <Boton onClick={() => setReintento(n => n+1)}>{t.reconectar}</Boton></>}
        {incompleta && <Aviso tono="atencion">{t.incompleta}</Aviso>}
        <TerminalViewport key={`${sesion.id}:${sesion.archived ? historial : 0}`} sesion={sesion} etiqueta={t.terminal}
          reintento={reintento} alError={() => setDesconectada(true)} alConectar={() => setDesconectada(false)}
          alPerderSalida={() => setIncompleta(true)}
          alParar={() => setLista(actuales => actuales?.map(s => s.id === sesion.id ? {...s,running:false} : s) ?? [])} />
        {!sesion.running && <p role="status">{sesion.archived ? t.historial : t.finalizada}</p>}
        {!sesion.archived && <Boton enCurso={ocupado} onClick={() => void cerrar(sesion.id)}>{t.cerrar}</Boton>}
      </section>
      <div className={estilos.contexto}>
        {guardado}
        <section className={estilos.panel}>
          <h2>{t.accion}</h2>
          {sesion.mode === "foundation"
            ? <p>{idioma === "es" ? "Pedido de fundación" : "Foundation request"}</p>
            : <>
              <p>{t.modo}: <strong>{sesion.mode}</strong></p>
              {sesion.mode === "SDD" ? <><h3>OpenSpec</h3><p>{t.sdd}</p></>
                : <><h3>{t.oddTitulo}</h3><p>{t.odd}</p></>}
            </>}
        </section>
      </div>
    </div> : <>{!mostrando && <p>{t.vacio}</p>}{guardado}</>)}
  </>;
}
