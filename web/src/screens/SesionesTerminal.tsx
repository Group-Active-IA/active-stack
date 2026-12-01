import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga } from "../ui";
import { ErrorCarpetaCompartida, terminalAPI, type CarpetaTrabajo, type DirectorioSesion, type ModoTrabajo, type SesionTerminal } from "./terminalApi";
import { SeleccionCarpeta } from "./SeleccionCarpeta";
import { TerminalViewport } from "./TerminalViewport";
import estilos from "./SesionesTerminal.module.css";

const textos = {
  es: {
    proyecto:"Elegí un proyecto registrado para iniciar una sesión.", volver:"Ver proyectos", carga:"Cargando sesiones",
    nueva:"Nueva sesión", cerrar:"Cerrar terminal", agente:"Agente detectado", modo:"Modo de trabajo", iniciar:"Abrir terminal",
    cancelar:"Cancelar", vacio:"Todavía no hay sesiones abiertas.", activos:"Sesiones del proyecto",
    terminal:"Agente en terminal", carpeta:"Carpeta", accion:"Acción", finalizada:"La terminal terminó.",
    error:"No se pudo completar la operación de terminal.", noInstalado:"No se detectó un agente con CLI interactiva.",
    noSoportado:"La terminal integrada no está verificada para este entorno.", sdd:"Vinculá un change para consultar su progreso.",
    oddTitulo:"Criterios de entrega", odd:"Revisá los criterios acordados para esta sesión.",
  },
  en: {
    proyecto:"Choose a registered project to start a session.", volver:"View projects", carga:"Loading sessions",
    nueva:"New session", cerrar:"Close terminal", agente:"Detected agent", modo:"Work mode", iniciar:"Open terminal",
    cancelar:"Cancel", vacio:"No open sessions yet.", activos:"Project sessions",
    terminal:"Agent terminal", carpeta:"Folder", accion:"Action", finalizada:"The terminal exited.",
    error:"The terminal operation could not be completed.", noInstalado:"No interactive agent CLI was detected.",
    noSoportado:"The integrated terminal is unverified for this environment.", sdd:"Link a change to see its task progress.",
    oddTitulo:"Delivery criteria", odd:"Review the criteria agreed for this session.",
  },
} as const;

export function SesionesTerminal({projectId}: {projectId: string | null}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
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

  useEffect(() => {
    if (!projectId) return;
    const control = new AbortController();
    void terminalAPI.listar(projectId, control.signal).then(datos => {
      if (control.signal.aborted) return;
      setLista(datos.sessions);
      setWorkspace(datos.workspace);
      if (datos.workspace?.createAllowed && datos.workspace.shared > 0) setCarpeta("isolated");
      setProgramas(datos.programs);
      setSoportado(datos.supported);
      setAgente(datos.programs[0]?.id ?? "");
      setActual(datos.sessions[0]?.id ?? "");
    }, () => {
      if (!control.signal.aborted) { setLista([]); setError(true); }
    });
    return () => control.abort();
  }, [projectId]);

  if (!projectId) return <><Aviso tono="info">{t.proyecto}</Aviso><a href="#/proyectos">{t.volver}</a></>;
  if (!lista) return <EstadoCarga etiqueta={t.carga} />;
  const sesion = lista.find(s => s.id === actual);
  const proyecto = projectId;

  async function abrir() {
    if (ocupado || !agente) return;
    setOcupado(true); setError(false);
    try {
      const nueva = await terminalAPI.abrir(proyecto, agente, modo, workspace ? carpeta : undefined,
        workspace ? carpeta === "current" && workspace.shared > 0 : undefined);
      setLista(anteriores => [...(anteriores ?? []), nueva]); setActual(nueva.id); setMostrando(false);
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
      setLista(siguientes); setActual(siguientes[0]?.id ?? "");
    } catch { setError(true); } finally { setOcupado(false); }
  }

  return <>
    <div role="group" aria-label={t.activos} className={estilos.sesiones}>
      {lista.map((s, i) => <Boton key={s.id} aria-pressed={s.id === actual}
        variante={s.id === actual ? "primario" : "secundario"} onClick={() => {setActual(s.id); setError(false);}}>
        {s.agentName} · {i+1}
      </Boton>)}
      <Boton disabled={!soportado || !programas.length} onClick={() => setMostrando(!mostrando)}>{t.nueva}</Boton>
    </div>
    {error && <Aviso tono="error">{t.error}</Aviso>}
    {!soportado ? <Aviso tono="atencion">{t.noSoportado}</Aviso>
      : programas.length === 0 ? <Aviso tono="info">{t.noInstalado}</Aviso> : null}
    {mostrando && <form className={estilos.panel} onSubmit={e => {e.preventDefault(); if (!workspace) void abrir();}}>
      <h2>{t.nueva}</h2>
      <label>{t.agente}<select value={agente} onChange={e => setAgente(e.target.value)}>
        {programas.map(programa => <option key={programa.id} value={programa.id}>{programa.name}</option>)}
      </select></label>
      <label>{t.modo}<select value={modo} onChange={e => setModo(e.target.value === "ODD" ? "ODD" : "SDD")}>
        <option>SDD</option><option>ODD</option>
      </select></label>
      {workspace && <SeleccionCarpeta estado={workspace} seleccion={carpeta} cambiar={setCarpeta} ocupado={ocupado} continuar={abrir} />}
      <div className={estilos.sesiones}>
        {!workspace && <Boton variante="primario" type="submit" enCurso={ocupado}>{t.iniciar}</Boton>}
        <Boton onClick={() => setMostrando(false)} disabled={ocupado}>{t.cancelar}</Boton>
      </div>
    </form>}
    {sesion ? <div className={estilos.columnas}>
      <section className={estilos.panel}>
        <h2>{t.terminal}</h2>
        <p className={estilos.carpeta}>{t.carpeta}: {sesion.directory}{sesion.branch ? " · " + sesion.branch : ""}</p>
        <TerminalViewport key={sesion.id} sesion={sesion} etiqueta={t.terminal} alError={() => setError(true)}
          alParar={() => setLista(actuales => actuales?.map(s => s.id === sesion.id ? {...s,running:false} : s) ?? [])} />
        {!sesion.running && <p role="status">{t.finalizada}</p>}
        <Boton enCurso={ocupado} onClick={() => void cerrar(sesion.id)}>{t.cerrar}</Boton>
      </section>
      <section className={estilos.panel}>
        <h2>{t.accion}</h2><p>{t.modo}: <strong>{sesion.mode}</strong></p>
        {sesion.mode === "SDD" ? <><h3>OpenSpec</h3><p>{t.sdd}</p></>
          : <><h3>{t.oddTitulo}</h3><p>{t.odd}</p></>}
      </section>
    </div> : !mostrando && <p>{t.vacio}</p>}
  </>;
}
