import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { ObjetivoSesion } from "./ObjetivoSesion";
import { borrarObjetivo, leerObjetivo } from "./preferenciasGUI";
import { ChatAgente, type PerfilChat } from "../agents/ChatAgente";
import { GuardarSesion } from "./GuardarSesion";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga } from "../ui";
import { Icono } from "../ui/Icono";
import { ConfirmarCierreSesion } from "./ConfirmarCierreSesion";
import { ErrorCarpetaCompartida, terminalAPI, type CarpetaTrabajo, type DirectorioSesion, type ModoTrabajo, type SesionTerminal } from "./terminalApi";
import { SeleccionCarpeta } from "./SeleccionCarpeta";
import { medirTerminal, TerminalMedicion, TerminalViewport } from "./TerminalViewport";
import estilos from "./SesionesTerminal.module.css";

const textos = {
  es: {
    carga:"Cargando sesiones",
    nueva:"Nueva sesión", clase:"Interfaz de sesión", chat:"Chat", elegirTerminal:"Terminal", ventana:"Este chat enviará los mensajes al proveedor configurado en el agente.", agente:"Agente detectado", modo:"Modo de trabajo", iniciar:"Abrir terminal",
    cerrar: (nombre: string) => `Cerrar sesión ${nombre}`,
    cancelar:"Cancelar", vacio:"Todavía no hay sesiones abiertas.", activos:"Sesiones del proyecto",
    terminal:"Agente en terminal", carpeta:"Carpeta", accion:"Acción", finalizada:"La terminal terminó.",
    error:"No se pudo completar la operación de terminal.", noInstalado:"No se detectó un agente con CLI interactiva.",
    noSoportado:"La terminal integrada no está verificada para este entorno.", sdd:"Vinculá un change para consultar su progreso.",
    oddTitulo:"Criterios de entrega", odd:"Revisá los criterios acordados para esta sesión.",
    reconectar:"Reconectar", interrumpida:"Conexión interrumpida. Podés reconectar.",
    incompleta:"El búfer descartó parte de la salida anterior.", historial:"Sesión anterior", volverAbrir:"Nueva sesión",
  },
  en: {
    carga:"Loading sessions",
    nueva:"New session", clase:"Session interface", chat:"Chat", elegirTerminal:"Terminal", ventana:"This chat sends messages to the provider configured in the agent.", agente:"Detected agent", modo:"Work mode", iniciar:"Open terminal",
    cerrar: (nombre: string) => `Close session ${nombre}`,
    cancelar:"Cancel", vacio:"No open sessions yet.", activos:"Project sessions",
    terminal:"Agent terminal", carpeta:"Folder", accion:"Action", finalizada:"The terminal exited.",
    error:"The terminal operation could not be completed.", noInstalado:"No interactive agent CLI was detected.",
    noSoportado:"The integrated terminal is unverified for this environment.", sdd:"Link a change to see its task progress.",
    oddTitulo:"Delivery criteria", odd:"Review the criteria agreed for this session.",
    reconectar:"Reconnect", interrumpida:"Connection interrupted. You can reconnect.",
    incompleta:"The buffer dropped some earlier output.", historial:"Past session", volverAbrir:"New session",
  },
} as const;

function sesionCercana(lista: SesionTerminal[], id: string) {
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
    <p className={estilos.carpeta}>{t.carpeta}: {sesion.directory}{sesion.branch ? " · " + sesion.branch : ""}</p>
    {desconectada && <><Aviso tono="atencion">{t.interrumpida}</Aviso>
      <Boton onClick={() => setReintento(n => n+1)}>{t.reconectar}</Boton></>}
    {incompleta && <Aviso tono="atencion">{t.incompleta}</Aviso>}
    <TerminalViewport key={sesion.archived ? historial : 0} sesion={sesion} etiqueta={t.terminal} visible={visible && !suspendida}
      reintento={reintento} alError={() => setDesconectada(true)} alConectar={() => setDesconectada(false)}
      alPerderSalida={() => setIncompleta(true)} alParar={alParar} />
    {!sesion.running && <p role="status">{sesion.archived ? t.historial : t.finalizada}</p>}
  </section>;
}

export function SesionesTerminal({projectId}: {projectId: string}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const [objetivo, setObjetivo] = useState(() => leerObjetivo(projectId));
  const [desdeObjetivo, setDesdeObjetivo] = useState(false);
  const [lista, setLista] = useState<SesionTerminal[] | null>(null);
  const [programas, setProgramas] = useState<{id:string; name:string}[]>([]);
  const [soportado, setSoportado] = useState(true);
  const [actual, setActual] = useState("");
  const [visitadas, setVisitadas] = useState(() => new Set<string>());
  const [agente, setAgente] = useState("");
  const [modo, setModo] = useState<ModoTrabajo>("SDD");
  const [mostrando, setMostrando] = useState(false);
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState(false);
  const [workspace, setWorkspace] = useState<CarpetaTrabajo>();
  const [carpeta, setCarpeta] = useState<DirectorioSesion>("current");
  const [captura,setCaptura] = useState(false);
  const [historial,setHistorial] = useState(0);
  const [perfiles, setPerfiles] = useState<Record<string, PerfilChat>>({});
  const [usarChat,setUsarChat] = useState(false);
  const [chat,setChat] = useState<{projectId:string; directoryChoice:DirectorioSesion; allowShared:boolean; agentId:string; agentName:string; perfil:PerfilChat}>();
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
      const size = await medirTerminal(medida.current);
      const nueva = await terminalAPI.abrir(proyecto, agente, modo, size, workspace ? carpeta : undefined,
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

  async function consultarSesiones(anteriores: SesionTerminal[]) {
    try {
      const {sessions} = await terminalAPI.listar(proyecto, AbortSignal.timeout(3000));
      const vivas = new Set(sessions.filter(s => s.running).map(s => s.id));
      return anteriores.map(s => s.running === vivas.has(s.id) ? s : {...s, running: vivas.has(s.id)});
    } catch {
      return anteriores;
    }
  }

  async function pedirCierre(s: SesionTerminal, nombre: string) {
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
      await terminalAPI.cerrar(proyecto, id);
      const cerrada = anteriores.find(s => s.id === id);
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
        const nombre = `${s.agentName} · ${i+1}`;
        return <div className={estilos.pestana} key={s.id}>
          <Boton aria-pressed={s.id === actual && !chatActivo} disabled={ocupado}
            variante={s.id === actual && !chatActivo ? "primario" : "secundario"} onClick={() => {setChat(undefined); seleccionar(s.id);}}>
            {nombre}
          </Boton>
          <Boton aria-label={t.cerrar(nombre)} title={t.cerrar(nombre)} disabled={ocupado}
            onClick={() => void pedirCierre(s, nombre)}><Icono nombre="cerrar" /></Boton>
        </div>;
      })}
      <Boton data-nueva disabled={ocupado || !soportado || !programas.length || Boolean(chatActivo)} onClick={() => setMostrando(!mostrando)}>{t.nueva}</Boton>
    </div>
    {cierre && <ConfirmarCierreSesion titulo={t.cerrar(cierre.nombre)} cancelar={() => setCierre(undefined)} confirmar={() => {
      setCierre(undefined);
      void cerrar(cierre.id);
    }} />}
    {mostrando && !usarChat && <TerminalMedicion nodo={medida} />}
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
    <div className={estilos.columnas} hidden={!sesion || Boolean(chatActivo)}>
      {lista.filter(s => visitadas.has(s.id)).map(s => <PanelTerminal key={s.id} sesion={s} historial={historial}
        visible={s.id === actual && !chatActivo} suspendida={s.id === cerrandoId} alParar={() => {
          if (s.running) setLista(actuales => actuales?.map(item => item.id === s.id ? {...item,running:false} : item) ?? []);
        }} />)}
      {sesion && <div className={estilos.contexto}>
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
      </div>}
    </div>
    {!chatActivo && !sesion && <>{!mostrando && <p>{t.vacio}</p>}{guardado}</>}
  </div>;
}
