import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { rutaProyecto } from "../shell/rutas";
import { useIdioma, type Traducir } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import { Aviso, Boton, BotonIcono, Campo, EnlaceAccion, EstadoCarga, EstadoVacio, Insignia, Segmentado, type Tono } from "../ui";
import {
  crearApiProyectos, ProyectoError,
  type AltaProyecto, type Directorio, type GitProyecto, type InspeccionProyecto, type OrigenProyecto,
  type Proyecto, type ProyectoTablero, type TableroProyectos,
} from "./proyectosApi";
import { ConfirmarCierreSesion } from "./ConfirmarCierreSesion";
import estilos from "./RegistroProyectos.module.css";

const origenes = ["open", "create", "clone"] as const;
const filtros = ["all", "attention", "team"] as const;
type Filtro = typeof filtros[number];
const metricas = ["projects", "sessions", "reviews", "agents"] as const;
type SeleccionDirectorio = {display: string} & ({path: string; selection?: never} | {selection: string; path?: never});

const tonoComprobacion: Record<InspeccionProyecto["checks"][number]["status"], Tono> = {
  present: "ok", missing: "info", unreadable: "atencion",
};

function claveError(error: unknown): ClaveTexto {
  switch (error instanceof ProyectoError ? error.codigo : "") {
    case "native_picker_unavailable": return "registro.nativoNoDisponible";
    case "native_picker_busy": return "registro.nativoOcupado";
    case "native_write_unavailable": return "registro.nativoSinEscritura";
    case "native_selection_expired": return "registro.nativoVencido";
    case "invalid": return "registro.invalid";
    case "unavailable": return "registro.unavailable";
    case "exists": return "registro.exists";
    case "git": return "registro.git";
    default: return "registro.registry";
  }
}

export function RegistroProyectos({ enviar, intencion, alCerrarModal }: {
  enviar?: typeof fetch;
  intencion?: { puedeCrear: boolean; alCrear: (proyecto: Proyecto) => void };
  alCerrarModal?: () => void;
}) {
  const { t: texto } = useIdioma();
  const api = useMemo(() => crearApiProyectos(enviar), [enviar]);
  const [origen, cambiarOrigen] = useState<OrigenProyecto>(intencion ? "create" : "open");
  const [seleccion, cambiarSeleccion] = useState<SeleccionDirectorio | null>(null);
  const [inspeccion, cambiarInspeccion] = useState<InspeccionProyecto | null>(null);
  const [carpeta, cambiarCarpeta] = useState<Directorio | null>(null);
  const [nombre, cambiarNombre] = useState("");
  const [url, cambiarURL] = useState("");
  const [error, cambiarError] = useState<ClaveTexto | "">("");
  const [errorCarpeta, cambiarErrorCarpeta] = useState<ClaveTexto | "">("");
  const [explorando, cambiarExplorando] = useState(false);
  const [seleccionandoNativa, cambiarSeleccionandoNativa] = useState(false);
  const [ocupado, cambiarOcupado] = useState(false);
  const [peticion, cambiarPeticion] = useState<AltaProyecto | null>(null);
  const modalAlta = useRef<HTMLDialogElement>(null);
  const tituloAlta = useRef<HTMLHeadingElement>(null);
  const idTituloAlta = useId();
  const selector = useRef<HTMLDialogElement>(null);
  const confirmacion = useRef<HTMLDialogElement>(null);
  const solicitudNativa = useRef<AbortController | null>(null);
  const permisoNativo = useRef<string | undefined>(undefined);
  const botonNativo = useRef<HTMLButtonElement>(null);
  const devolverFocoNativo = useRef(false);

  useLayoutEffect(() => {
    const modal = modalAlta.current;
    if (!modal || modal.open) return;
    modal.showModal();
    tituloAlta.current?.focus();
  }, []);

  useLayoutEffect(() => {
    if (seleccionandoNativa || !devolverFocoNativo.current) return;
    devolverFocoNativo.current = false;
    botonNativo.current?.focus();
  }, [seleccionandoNativa]);

  useEffect(() => () => {
    solicitudNativa.current?.abort();
    if (permisoNativo.current) void api.revocarSeleccion(permisoNativo.current).catch(() => {});
  }, [api]);

  function cerrarSelectorNativo(devolverFoco = false) {
    devolverFocoNativo.current = devolverFoco;
    solicitudNativa.current?.abort();
    solicitudNativa.current = null;
    cambiarSeleccionandoNativa(false);
  }

  function aplicarSeleccion(nueva: SeleccionDirectorio | null, detalle: InspeccionProyecto | null) {
    const anterior = permisoNativo.current;
    permisoNativo.current = nueva?.selection;
    if (anterior && anterior !== nueva?.selection) void api.revocarSeleccion(anterior).catch(() => {});
    cambiarSeleccion(nueva);
    cambiarInspeccion(detalle);
  }

  async function abrirSelectorNativo() {
    if (solicitudNativa.current) return;
    const control = new AbortController();
    solicitudNativa.current = control;
    cambiarSeleccionandoNativa(true);
    cambiarError("");
    let pendiente: string | undefined;
    try {
      const resultado = await api.elegirDirectorioNativo(origen, control.signal);
      if ("cancelled" in resultado) return;
      pendiente = resultado.selection;
      if (control.signal.aborted) return;
      const detalle = origen === "open" ? await api.inspeccionarSeleccion(pendiente, control.signal) : null;
      if (control.signal.aborted) return;
      aplicarSeleccion({display: resultado.path, selection: pendiente}, detalle);
      pendiente = undefined;
    } catch (e) {
      if (!control.signal.aborted) cambiarError(e instanceof ProyectoError ? claveError(e) : "registro.nativoNoDisponible");
    } finally {
      if (pendiente) void api.revocarSeleccion(pendiente).catch(() => {});
      if (solicitudNativa.current === control) cerrarSelectorNativo(true);
    }
  }

  async function navegar(path: string) {
    cambiarExplorando(true);
    cambiarErrorCarpeta("");
    try {
      cambiarCarpeta(await api.directorio(path));
    } catch (e) {
      cambiarErrorCarpeta(claveError(e));
    } finally {
      cambiarExplorando(false);
    }
  }

  function abrirSelector() {
    cerrarSelectorNativo();
    cambiarError("");
    selector.current?.showModal();
    void navegar(seleccion?.path ?? "");
  }

  async function elegirCarpeta() {
    if (!carpeta) return;
    cambiarExplorando(true);
    cambiarError("");
    cambiarErrorCarpeta("");
    try {
      const detalle = origen === "open" ? await api.inspeccionar(carpeta.path) : null;
      aplicarSeleccion(carpeta, detalle);
      selector.current?.close();
    } catch (e) {
      cambiarErrorCarpeta(claveError(e));
    } finally {
      cambiarExplorando(false);
    }
  }

  async function guardar(request: AltaProyecto) {
    cambiarOcupado(true);
    cambiarError("");
    try {
      const proyecto = await api.agregar(request);
      if (request.selection) permisoNativo.current = undefined;
      confirmacion.current?.close();
      if (intencion) intencion.alCrear(proyecto);
      else window.location.hash = "#/" + rutaProyecto(proyecto.id, "resumen");
    } catch (e) {
      confirmacion.current?.close();
      if (request.selection) aplicarSeleccion(null, null);
      cambiarError(claveError(e));
    } finally {
      cambiarOcupado(false);
    }
  }

  function enviarFormulario(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (ocupado || seleccionandoNativa || !seleccion || intencion?.puedeCrear === false) return;
    const request: AltaProyecto = seleccion.selection
      ? {action:origen, selection:seleccion.selection}
      : {action:origen, path:seleccion.path ?? ""};
    if (origen === "open") {
      void guardar(request.selection ? {...request, confirmed:true} : request);
      return;
    }
    if (origen === "create") request.name = nombre;
    if (origen === "clone") request.url = url;
    cambiarPeticion(request);
    confirmacion.current?.showModal();
  }

  const formulario = (
    <div className={estilos.registro}>
      {!intencion && <><p>{texto("registro.intro")}</p>
      <Segmentado etiqueta={texto("registro.origin")} valor={origen} disabled={ocupado} disposicion="tarjetas" className={estilos.origenes}
        opciones={origenes.map(item => ({
          valor: item,
          contenido: <span><strong>{texto(`registro.${item}.label`)}</strong><small>{texto(`registro.${item}.description`)}</small></span>,
        }))}
        cambiar={item => {
          cambiarOrigen(item);
          cerrarSelectorNativo();
          aplicarSeleccion(null, null);
          cambiarError("");
        }} />
      </>}
      <form className={intencion ? estilos.formularioIntencion : estilos.panel} onSubmit={enviarFormulario}>
        {origen === "create" && <Campo etiqueta={texto("registro.name")} value={nombre} onChange={e => cambiarNombre(e.target.value)} required />}
        {origen === "clone" && <Campo etiqueta={texto("registro.url")} type="url" value={url} onChange={e => cambiarURL(e.target.value)} required />}
        <div className={estilos.campo}>
          <Campo
            etiqueta={origen === "open" ? texto("registro.directory") : origen === "create" ? texto("registro.parent") : texto("registro.destination")}
            value={seleccion?.display ?? ""}
            title={seleccion?.display}
            readOnly
          />
          <div className={estilos.elegirCarpeta}>
            <Boton ref={botonNativo} onClick={() => void abrirSelectorNativo()} enCurso={seleccionandoNativa} disabled={ocupado}>{texto("registro.nativo")}</Boton>
            <Boton onClick={abrirSelector} variante="fantasma" disabled={ocupado}>{texto("registro.choose")}</Boton>
          </div>
        </div>
        {seleccionandoNativa && <div className={estilos.esperaNativa}>
          <EstadoCarga etiqueta={texto("registro.esperandoNativo")} />
          <Boton variante="fantasma" onClick={() => cerrarSelectorNativo(true)}>{texto("registro.cancelarNativo")}</Boton>
        </div>}
        {origen === "open" && <>
          <h2>{texto("registro.findings")}</h2>
          {inspeccion ? <dl className={estilos.comprobaciones}>
            {inspeccion.checks.map(check => <div key={check.id}>
              <dt>{texto(`registro.checkLabels.${check.id}`)} <code>{check.source}</code></dt>
              <dd><Insignia tono={tonoComprobacion[check.status]}>{texto(`registro.checkStatus.${check.status}`)}</Insignia></dd>
              {check.id === "git" && check.status === "present" && <dd className={estilos.ramaInspeccion}>
                {texto("comun.rama")} <Rama git={inspeccion.gitInfo} texto={texto} />
              </dd>}
            </div>)}
          </dl> : <p>{texto("registro.empty")}</p>}
          <p>{texto("registro.inspect")}</p>
        </>}
        {error && <Aviso tono="error">{texto(error)}</Aviso>}
        <div className={estilos.acciones}>
          {alCerrarModal
            ? <Boton variante="fantasma" disabled={ocupado} onClick={() => modalAlta.current?.close()}>{texto("accion.cancelar")}</Boton>
            : <EnlaceAccion variante="fantasma" href="#/proyectos">{texto("accion.cancelar")}</EnlaceAccion>}
          <Boton variante="primario" type="submit" enCurso={ocupado} disabled={!seleccion || seleccionandoNativa || intencion?.puedeCrear === false}>
            {origen === "open" ? texto("registro.add") : texto("registro.next")}
          </Boton>
        </div>
      </form>
      <dialog ref={selector} aria-labelledby="selector-proyecto-titulo" className={estilos.dialogo}>
        <h2 id="selector-proyecto-titulo">{texto("registro.choose")}</h2>
        {carpeta && <>
          <p className={estilos.ruta}>{carpeta.display}</p>
          {carpeta.path && <Boton disabled={explorando} onClick={() => void navegar(carpeta.path.split("/").slice(0, -1).join("/"))}>{texto("registro.up")}</Boton>}
          {carpeta.children.length ? <ul className={estilos.carpetas}>
            {carpeta.children.map(hijo => <li key={hijo}>
              <Boton variante="fantasma" disabled={explorando} onClick={() => void navegar([carpeta.path, hijo].filter(Boolean).join("/"))}>{hijo}</Boton>
            </li>)}
          </ul> : <p>{texto("registro.noFolders")}</p>}
        </>}
        {explorando && <EstadoCarga etiqueta={texto("registro.loading")} />}
        {errorCarpeta && <Aviso tono="error">{texto(errorCarpeta)}</Aviso>}
        <div className={estilos.acciones}>
          <Boton onClick={() => selector.current?.close()} disabled={explorando}>{texto("accion.cancelar")}</Boton>
          <Boton variante="primario" disabled={!carpeta || explorando || Boolean(errorCarpeta)} onClick={() => void elegirCarpeta()}>{texto("registro.useFolder")}</Boton>
        </div>
      </dialog>
      <dialog ref={confirmacion} aria-labelledby="confirmar-proyecto-titulo" className={estilos.dialogo} onCancel={e => {
        if (ocupado) e.preventDefault();
      }}>
        <h2 id="confirmar-proyecto-titulo">{peticion?.action === "create" ? texto("registro.createTitle") : texto("registro.cloneTitle")}</h2>
        <p>{peticion?.action === "create" ? texto("registro.createText") : texto("registro.cloneText")}</p>
        <p className={estilos.ruta}>{seleccion?.display}{peticion?.name ? ` · ${peticion.name}` : ""}</p>
        {peticion?.url && <p className={estilos.ruta}>{peticion.url}</p>}
        <div className={estilos.acciones}>
          <Boton disabled={ocupado} onClick={() => confirmacion.current?.close()}>{texto("accion.cancelar")}</Boton>
          <Boton variante="primario" enCurso={ocupado} onClick={() => {
            if (peticion) void guardar({ ...peticion, confirmed: true });
          }}>{texto("registro.confirm")}</Boton>
        </div>
      </dialog>
    </div>
  );

  if (!alCerrarModal) return formulario;

  return <dialog ref={modalAlta} className={`${estilos.dialogo} ${estilos.dialogoAlta}`} aria-labelledby={idTituloAlta}
    onCancel={evento => {
      if (evento.target === evento.currentTarget && ocupado) evento.preventDefault();
    }}
    onClose={evento => {
      if (evento.target === evento.currentTarget) alCerrarModal();
    }}>
    <h2 id={idTituloAlta} ref={tituloAlta} tabIndex={-1}>{texto("registro.addAction")}</h2>
    {formulario}
  </dialog>;
}

function Rama({ git, texto }: { git: GitProyecto; texto: Traducir }) {
  if (git.branch) return <code>{git.branch}</code>;
  if (git.detached) return <span>{texto("registro.detached")}</span>;
  if (git.linkedMetadata) return <span>{texto("registro.linked")}</span>;
  if (git.status === "missing") return <span>{texto("registro.noGit")}</span>;
  if (git.status === "unreadable") return <span>{texto("registro.unreadableGit")}</span>;
  return <span>{texto("registro.noBranch")}</span>;
}

function EstadoFundacion({ proyecto, texto }: { proyecto: ProyectoTablero; texto: Traducir }) {
  if (!proyecto.available) return <Insignia tono="atencion">{texto("registro.unavailableFolder")}</Insignia>;
  const { foundation } = proyecto;
  switch (foundation.status) {
    case "available": return foundation.complete
      ? <Insignia tono="ok">{texto("registro.completeFoundation")}</Insignia>
      : <Insignia tono="info">{texto("registro.ongoingFoundation")}</Insignia>;
    case "missing": return <Insignia tono="info">{texto("registro.pendingFoundation")}</Insignia>;
    case "unsupported": return <Insignia tono="atencion">{texto("registro.unsupportedFoundation")}</Insignia>;
    case "unavailable": return <Insignia tono="atencion">{texto("registro.unknownFoundation")}</Insignia>;
  }
}

function FichaProyecto({ proyecto, texto, alQuitar }: { proyecto: ProyectoTablero; texto: Traducir; alQuitar: (proyecto: ProyectoTablero) => void }) {
  const agentes = new Map<string, { nombre: string; sesiones: number }>();
  for (const sesion of proyecto.sessions) {
    const existente = agentes.get(sesion.agent);
    if (existente) existente.sesiones += 1;
    else agentes.set(sesion.agent, { nombre: sesion.agentName, sesiones: 1 });
  }

  return <li className={estilos.ficha}>
    <div className={estilos.cabeceraFicha}>
      <h3><a href={"#/" + rutaProyecto(proyecto.id, "resumen")}>{proyecto.name}</a></h3>
      <div className={estilos.estadosFicha}>
        {proyecto.team && <Insignia tono="info">{texto("registro.filter.team")}</Insignia>}
        <EstadoFundacion proyecto={proyecto} texto={texto} />
        <BotonIcono icono="cerrar" etiqueta={texto("registro.quitar", proyecto.name)} onClick={() => alQuitar(proyecto)} />
      </div>
    </div>
    <p className={estilos.ruta}>{proyecto.path}</p>
    {proyecto.available && <dl className={estilos.metadatos}>
      <div><dt>{texto("comun.rama")}</dt><dd><Rama git={proyecto.git} texto={texto} /></dd></div>
      {agentes.size > 0 && <div><dt>{texto("registro.metrics.sessions")}</dt><dd>
        <a href={"#/" + rutaProyecto(proyecto.id, "sesiones")} aria-label={texto("registro.openSessions")}>
          {[...agentes.values()].map(({ nombre, sesiones }) => `${nombre} (${sesiones})`).join(" · ")}
        </a>
      </dd></div>}
    </dl>}
  </li>;
}

export function ListaProyectos({ enviar }: { enviar?: typeof fetch }) {
  const { t: texto, idioma } = useIdioma();
  const api = useMemo(() => crearApiProyectos(enviar), [enviar]);
  const [tablero, cambiarTablero] = useState<TableroProyectos | null>(null);
  const [busqueda, cambiarBusqueda] = useState("");
  const [filtro, cambiarFiltro] = useState<Filtro>("all");
  const [error, cambiarError] = useState(false);
  const [intento, cambiarIntento] = useState(0);
  const [altaAbierta, cambiarAltaAbierta] = useState(false);
  const [quitando, cambiarQuitando] = useState<ProyectoTablero>();
  const [falloQuitar, cambiarFalloQuitar] = useState(false);
  const enlaceAlta = useRef<HTMLAnchorElement>(null);
  useEffect(() => {
    const controller = new AbortController();
    void api.tablero(controller.signal).then(
      datos => { if (!controller.signal.aborted) cambiarTablero(datos); },
      () => { if (!controller.signal.aborted) cambiarError(true); },
    );
    return () => controller.abort();
  }, [api, intento]);

  const proyectos = tablero?.projects ?? [];
  const pendientes = proyectos.flatMap(proyecto => proyecto.sessions
    .filter(sesion => proyecto.available && sesion.kind === "chat" && sesion.needsReview)
    .map(sesion => ({ proyecto, sesion })));
  const totalSesiones = proyectos.reduce((total, proyecto) => total + proyecto.sessions.length, 0);
  const consulta = busqueda.trim().toLocaleLowerCase(idioma);
  const resultados = proyectos.filter(proyecto => {
    if (filtro === "team" && !proyecto.team) return false;
    if (filtro === "attention" && !pendientes.some(({ proyecto: pendiente }) => pendiente.id === proyecto.id)) return false;
    return [proyecto.name, proyecto.path, proyecto.git.branch].some(valor => valor?.toLocaleLowerCase(idioma).includes(consulta));
  });

  const conteos = {
    projects: proyectos.length,
    sessions: totalSesiones,
    reviews: pendientes.length,
    agents: tablero?.installedAgents,
  };
  return <div className={estilos.tablero}>
    <div className={estilos.accionesTablero}>
      <EnlaceAccion href="#/proyectos/intencion">{texto("registro.intentAction")}</EnlaceAccion>
      <EnlaceAccion ref={enlaceAlta} variante="primario" href="#/proyectos/nuevo" aria-haspopup="dialog" onClick={evento => {
        if (typeof HTMLDialogElement.prototype.showModal !== "function" ||
          evento.button !== 0 || evento.ctrlKey || evento.metaKey || evento.shiftKey || evento.altKey) return;
        evento.preventDefault();
        cambiarAltaAbierta(true);
      }}>{texto("registro.addAction")}</EnlaceAccion>
    </div>
    {falloQuitar && <Aviso tono="error">{texto("registro.quitarError")}</Aviso>}
    {quitando && <ConfirmarCierreSesion titulo={texto("registro.quitar", quitando.name)} detalle={texto("registro.quitarDetalle")}
      etiqueta={texto("registro.quitarConfirmar")} cancelar={() => cambiarQuitando(undefined)} confirmar={() => {
        const proyecto = quitando;
        cambiarQuitando(undefined);
        cambiarFalloQuitar(false);
        void api.quitar(proyecto.id).then(() => cambiarIntento(n => n + 1), () => cambiarFalloQuitar(true));
      }} />}
    {altaAbierta && <RegistroProyectos enviar={enviar} alCerrarModal={() => {
      cambiarAltaAbierta(false);
      enlaceAlta.current?.focus();
    }} />}
    {error ? <>
      <Aviso tono="error">{texto("registro.registry")}</Aviso>
      <Boton className={estilos.reintentar} onClick={() => { cambiarError(false); cambiarIntento(n => n + 1); }}>{texto("registro.retry")}</Boton>
    </> : !tablero ? <EstadoCarga etiqueta={texto("registro.loading")} /> : <>
      <dl className={estilos.contadores}>
        {metricas.map(metrica => <div key={metrica}>
          <dt>{texto(`registro.metrics.${metrica}`)}</dt><dd>{conteos[metrica]}</dd>
          {metrica === "agents" && <dd><a href="#/maquina/agentes">{texto("registro.agents")}</a></dd>}
        </div>)}
      </dl>
      <div className={estilos.columnasTablero}>
        <section className={estilos.registrados}>
          <h2>{texto("registro.registered")}</h2>
          <div className={estilos.herramientas}>
            <Campo type="search" etiqueta={texto("registro.search")} value={busqueda} onChange={e => cambiarBusqueda(e.target.value)} />
            <Segmentado etiqueta={texto("registro.filters")} valor={filtro} cambiar={cambiarFiltro}
              opciones={filtros.map(valor => ({ valor, contenido: texto(`registro.filter.${valor}`) }))} />
          </div>
          {resultados.length > 0 ? <ul className={estilos.lista}>
            {resultados.map(proyecto => <FichaProyecto key={proyecto.id} proyecto={proyecto} texto={texto} alQuitar={cambiarQuitando} />)}
          </ul> : <EstadoVacio titulo={proyectos.length ? texto("registro.noMatch") : texto("registro.emptyList")} />}
        </section>
        <aside className={estilos.pendientes}>
          <h2>{texto("registro.filter.attention")}</h2>
          {pendientes.length > 0 ? <ul className={estilos.lista}>
            {pendientes.map(({ proyecto, sesion }) => <li key={sesion.id}>
              <div className={estilos.datosPendiente}><strong>{proyecto.name}</strong><span>{sesion.agentName}</span></div>
              <EnlaceAccion variante="secundario" href={"#/" + rutaProyecto(proyecto.id, "sesiones") + "?" + new URLSearchParams({ chat: sesion.id })}>
                {texto("registro.review")}
              </EnlaceAccion>
            </li>)}
          </ul> : <p>{texto("registro.noReviews")}</p>}
        </aside>
      </div>
    </>}
  </div>;
}
