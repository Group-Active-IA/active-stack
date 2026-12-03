import { useEffect, useLayoutEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { rutaProyecto } from "../shell/rutas";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EnlaceAccion, EstadoCarga, EstadoVacio, Insignia, Segmentado, type Tono } from "../ui";
import {
  crearApiProyectos, ProyectoError,
  type AltaProyecto, type Directorio, type GitProyecto, type InspeccionProyecto, type OrigenProyecto,
  type Proyecto, type ProyectoTablero, type TableroProyectos,
} from "./proyectosApi";
import estilos from "./RegistroProyectos.module.css";

const textos = {
  es: {
    intro: "Agregá una carpeta local o cloná un repositorio.",
    open: ["Abrir carpeta existente", "Inspeccionar y registrar"],
    create: ["Crear carpeta nueva", "Elegir dónde empezar"],
    clone: ["Clonar repositorio", "Usar una URL de Git"],
    origin: "Origen del proyecto", directory: "Carpeta del proyecto", parent: "Carpeta superior", destination: "Carpeta de destino",
    choose: "Elegir carpeta", useFolder: "Usar esta carpeta", up: "Subir un nivel", noFolders: "No hay subcarpetas visibles.",
    nativo: "Elegir carpeta del sistema", cancelarNativo: "Cancelar selección", esperandoNativo: "Elegí la carpeta en la ventana del sistema.",
    nativoNoDisponible: "El selector del sistema no está disponible. Usá «Elegir carpeta» para buscar dentro de tu carpeta personal.",
    nativoOcupado: "Ya hay una ventana del sistema abierta. Cerrala o elegí la carpeta allí.",
    nativoSinEscritura: "En este entorno, elegí una carpeta dentro de tu carpeta personal para crear o clonar un proyecto.",
    nativoVencido: "La selección venció o ya se usó. Volvé a elegir la carpeta del sistema.",
    findings: "Qué encontramos", empty: "Elegí una carpeta para inspeccionarla.",
    checkStatus: { present: "Detectado", missing: "Sin detectar", unreadable: "No se pudo leer" },
    checkLabels: { git: "Git", foundation: "Fundación", roadmap: "Roadmap", design: "Sistema de diseño", openSpec: "OpenSpec", agentRules: "Reglas de agente" },
    inspect: "Registrar la carpeta no modifica sus archivos.", name: "Nombre del proyecto", url: "URL del repositorio",
    cancel: "Cancelar", add: "Agregar al panel", next: "Continuar", confirm: "Confirmar", loading: "Cargando",
    createTitle: "Crear carpeta", cloneTitle: "Clonar repositorio",
    createText: "Se creará un repositorio Git en la carpeta indicada.",
    cloneText: "Git clonará el repositorio en una carpeta nueva dentro del destino.",
    invalid: "Revisá los datos y elegí una carpeta válida.", unavailable: "La carpeta ya no está disponible.",
    exists: "La carpeta de destino ya existe.", git: "Git no pudo completar la operación. Revisá la URL y el acceso al repositorio.",
    registry: "No se pudo acceder al registro de proyectos.", emptyList: "Todavía no hay proyectos registrados.",
    addAction: "Agregar proyecto", intentAction: "Empezar por un problema", retry: "Reintentar",
    metrics: ["Proyectos registrados", "Sesiones abiertas", "Revisiones pendientes", "Agentes instalados"],
    search: "Buscar proyectos", filters: "Filtrar proyectos", registered: "Registrados",
    filter: { all: "Todos", attention: "Te necesitan", team: "Equipo" },
    noMatch: "Ningún proyecto coincide con la búsqueda y los filtros.", noReviews: "No hay revisiones pendientes.",
    review: "Revisar diff", agents: "Ver agentes", openSessions: "Ver sesiones",
    branch: "Rama", detached: "HEAD separado", linked: "Metadatos de Git enlazados", noBranch: "Rama no disponible",
    noGit: "Sin repositorio Git", unreadableGit: "No se pudieron leer los metadatos de Git",
    unavailableFolder: "Carpeta no disponible", pendingFoundation: "Fundación sin iniciar", completeFoundation: "Fundación completa",
    ongoingFoundation: "Fundación en curso", unknownFoundation: "Sin datos de fundación", unsupportedFoundation: "Estado de fundación incompatible",
  },
  en: {
    intro: "Open an existing folder, create a new one, or clone a repository.",
    open: ["Open an existing folder", "Inspect and register"],
    create: ["Create a new folder", "Choose where to start"],
    clone: ["Clone a repository", "Use a Git URL"],
    origin: "Project source", directory: "Project folder", parent: "Parent folder", destination: "Destination folder",
    choose: "Choose folder", useFolder: "Use this folder", up: "Go up one level", noFolders: "There are no visible subfolders.",
    nativo: "Choose folder from system", cancelarNativo: "Cancel selection", esperandoNativo: "Choose a folder in the system dialog.",
    nativoNoDisponible: "The system picker is unavailable. Use “Choose folder” to browse your home folder.",
    nativoOcupado: "A system dialog is already open. Close it or choose a folder there.",
    nativoSinEscritura: "In this environment, choose a location inside your home folder to create or clone a project.",
    nativoVencido: "The selection expired or was already used. Choose the folder from the system again.",
    findings: "What we found", empty: "Choose a folder to inspect it.",
    checkStatus: { present: "Detected", missing: "Not detected", unreadable: "Could not read" },
    checkLabels: { git: "Git", foundation: "Foundation", roadmap: "Roadmap", design: "Design system", openSpec: "OpenSpec", agentRules: "Agent rules" },
    inspect: "Registering this folder leaves its files intact.", name: "Project name", url: "Repository URL",
    cancel: "Cancel", add: "Add to panel", next: "Continue", confirm: "Confirm", loading: "Loading",
    createTitle: "Create folder", cloneTitle: "Clone repository",
    createText: "A Git repository will be created in the selected folder.",
    cloneText: "Git will clone the repository into a new folder within the destination.",
    invalid: "Check the inputs and select a valid folder.", unavailable: "The folder is no longer available.",
    exists: "The destination folder already exists.", git: "Git could not complete the operation. Check the URL and repository access.",
    registry: "Could not access the project registry.", emptyList: "There are no registered projects yet.",
    addAction: "Add project", intentAction: "Start with a problem", retry: "Retry",
    metrics: ["Registered projects", "Open sessions", "Pending reviews", "Installed agents"],
    search: "Search projects", filters: "Filter projects", registered: "Registered",
    filter: { all: "All", attention: "Needs you", team: "Team" },
    noMatch: "No projects match your search and filters.", noReviews: "There are no pending reviews.",
    review: "Review diff", agents: "View agents", openSessions: "View sessions",
    branch: "Branch", detached: "Detached HEAD", linked: "Linked Git metadata", noBranch: "Branch unavailable",
    noGit: "No Git repository", unreadableGit: "Could not read Git metadata",
    unavailableFolder: "Folder unavailable", pendingFoundation: "Foundation not started", completeFoundation: "Foundation complete",
    ongoingFoundation: "Foundation in progress", unknownFoundation: "Foundation data unavailable", unsupportedFoundation: "Unsupported foundation state",
  },
} as const;

const origenes = ["open", "create", "clone"] as const;
const filtros = ["all", "attention", "team"] as const;
type Filtro = typeof filtros[number];
type Texto = typeof textos.es | typeof textos.en;
type SeleccionDirectorio = {display: string} & ({path: string; selection?: never} | {selection: string; path?: never});

const tonoComprobacion: Record<InspeccionProyecto["checks"][number]["status"], Tono> = {
  present: "ok", missing: "info", unreadable: "atencion",
};

function mensajeError(error: unknown, texto: Texto) {
  switch (error instanceof ProyectoError ? error.codigo : "") {
    case "native_picker_unavailable": return texto.nativoNoDisponible;
    case "native_picker_busy": return texto.nativoOcupado;
    case "native_write_unavailable": return texto.nativoSinEscritura;
    case "native_selection_expired": return texto.nativoVencido;
    case "invalid": return texto.invalid;
    case "unavailable": return texto.unavailable;
    case "exists": return texto.exists;
    case "git": return texto.git;
    default: return texto.registry;
  }
}

export function RegistroProyectos({ enviar, intencion }: {
  enviar?: typeof fetch;
  intencion?: { puedeCrear: boolean; alCrear: (proyecto: Proyecto) => void };
}) {
  const { idioma } = useIdioma();
  const texto = textos[idioma];
  const api = useMemo(() => crearApiProyectos(enviar), [enviar]);
  const [origen, cambiarOrigen] = useState<OrigenProyecto>(intencion ? "create" : "open");
  const [seleccion, cambiarSeleccion] = useState<SeleccionDirectorio | null>(null);
  const [inspeccion, cambiarInspeccion] = useState<InspeccionProyecto | null>(null);
  const [carpeta, cambiarCarpeta] = useState<Directorio | null>(null);
  const [nombre, cambiarNombre] = useState("");
  const [url, cambiarURL] = useState("");
  const [error, cambiarError] = useState("");
  const [errorCarpeta, cambiarErrorCarpeta] = useState("");
  const [explorando, cambiarExplorando] = useState(false);
  const [seleccionandoNativa, cambiarSeleccionandoNativa] = useState(false);
  const [ocupado, cambiarOcupado] = useState(false);
  const [peticion, cambiarPeticion] = useState<AltaProyecto | null>(null);
  const selector = useRef<HTMLDialogElement>(null);
  const confirmacion = useRef<HTMLDialogElement>(null);
  const solicitudNativa = useRef<AbortController | null>(null);
  const permisoNativo = useRef<string | undefined>(undefined);
  const botonNativo = useRef<HTMLButtonElement>(null);
  const devolverFocoNativo = useRef(false);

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
      if (!control.signal.aborted) cambiarError(e instanceof ProyectoError ? mensajeError(e, texto) : texto.nativoNoDisponible);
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
      cambiarErrorCarpeta(mensajeError(e, texto));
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
      cambiarErrorCarpeta(mensajeError(e, texto));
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
      cambiarError(mensajeError(e, texto));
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

  return (
    <div className={estilos.registro}>
      {!intencion && <><p>{texto.intro}</p>
      <Segmentado etiqueta={texto.origin} valor={origen} disabled={ocupado} disposicion="tarjetas" className={estilos.origenes}
        opciones={origenes.map(item => ({
          valor: item,
          contenido: <span><strong>{texto[item][0]}</strong><small>{texto[item][1]}</small></span>,
        }))}
        cambiar={item => {
          cambiarOrigen(item);
          cerrarSelectorNativo();
          aplicarSeleccion(null, null);
          cambiarError("");
        }} />
      </>}
      <form className={intencion ? estilos.formularioIntencion : estilos.panel} onSubmit={enviarFormulario}>
        {origen === "create" && <Campo etiqueta={texto.name} value={nombre} onChange={e => cambiarNombre(e.target.value)} required />}
        {origen === "clone" && <Campo etiqueta={texto.url} type="url" value={url} onChange={e => cambiarURL(e.target.value)} required />}
        <div className={estilos.campo}>
          <Campo
            etiqueta={origen === "open" ? texto.directory : origen === "create" ? texto.parent : texto.destination}
            value={seleccion?.display ?? ""}
            title={seleccion?.display}
            readOnly
          />
          <div className={estilos.elegirCarpeta}>
            <Boton ref={botonNativo} onClick={() => void abrirSelectorNativo()} enCurso={seleccionandoNativa} disabled={ocupado}>{texto.nativo}</Boton>
            <Boton onClick={abrirSelector} variante="fantasma" disabled={ocupado}>{texto.choose}</Boton>
          </div>
        </div>
        {seleccionandoNativa && <div className={estilos.esperaNativa}>
          <EstadoCarga etiqueta={texto.esperandoNativo} />
          <Boton variante="fantasma" onClick={() => cerrarSelectorNativo(true)}>{texto.cancelarNativo}</Boton>
        </div>}
        {origen === "open" && <>
          <h2>{texto.findings}</h2>
          {inspeccion ? <dl className={estilos.comprobaciones}>
            {inspeccion.checks.map(check => <div key={check.id}>
              <dt>{texto.checkLabels[check.id]} <code>{check.source}</code></dt>
              <dd><Insignia tono={tonoComprobacion[check.status]}>{texto.checkStatus[check.status]}</Insignia></dd>
              {check.id === "git" && check.status === "present" && <dd className={estilos.ramaInspeccion}>
                {texto.branch} <Rama git={inspeccion.gitInfo} texto={texto} />
              </dd>}
            </div>)}
          </dl> : <p>{texto.empty}</p>}
          <p>{texto.inspect}</p>
        </>}
        {error && <Aviso tono="error">{error}</Aviso>}
        <div className={estilos.acciones}>
          <EnlaceAccion variante="fantasma" href="#/proyectos">{texto.cancel}</EnlaceAccion>
          <Boton variante="primario" type="submit" enCurso={ocupado} disabled={!seleccion || seleccionandoNativa || intencion?.puedeCrear === false}>
            {origen === "open" ? texto.add : texto.next}
          </Boton>
        </div>
      </form>
      <dialog ref={selector} aria-labelledby="selector-proyecto-titulo" className={estilos.dialogo}>
        <h2 id="selector-proyecto-titulo">{texto.choose}</h2>
        {carpeta && <>
          <p className={estilos.ruta}>{carpeta.display}</p>
          {carpeta.path && <Boton disabled={explorando} onClick={() => void navegar(carpeta.path.split("/").slice(0, -1).join("/"))}>{texto.up}</Boton>}
          {carpeta.children.length ? <ul className={estilos.carpetas}>
            {carpeta.children.map(hijo => <li key={hijo}>
              <Boton variante="fantasma" disabled={explorando} onClick={() => void navegar([carpeta.path, hijo].filter(Boolean).join("/"))}>{hijo}</Boton>
            </li>)}
          </ul> : <p>{texto.noFolders}</p>}
        </>}
        {explorando && <EstadoCarga etiqueta={texto.loading} />}
        {errorCarpeta && <Aviso tono="error">{errorCarpeta}</Aviso>}
        <div className={estilos.acciones}>
          <Boton onClick={() => selector.current?.close()} disabled={explorando}>{texto.cancel}</Boton>
          <Boton variante="primario" disabled={!carpeta || explorando || Boolean(errorCarpeta)} onClick={() => void elegirCarpeta()}>{texto.useFolder}</Boton>
        </div>
      </dialog>
      <dialog ref={confirmacion} aria-labelledby="confirmar-proyecto-titulo" className={estilos.dialogo} onCancel={e => {
        if (ocupado) e.preventDefault();
      }}>
        <h2 id="confirmar-proyecto-titulo">{peticion?.action === "create" ? texto.createTitle : texto.cloneTitle}</h2>
        <p>{peticion?.action === "create" ? texto.createText : texto.cloneText}</p>
        <p className={estilos.ruta}>{seleccion?.display}{peticion?.name ? ` · ${peticion.name}` : ""}</p>
        {peticion?.url && <p className={estilos.ruta}>{peticion.url}</p>}
        <div className={estilos.acciones}>
          <Boton disabled={ocupado} onClick={() => confirmacion.current?.close()}>{texto.cancel}</Boton>
          <Boton variante="primario" enCurso={ocupado} onClick={() => {
            if (peticion) void guardar({ ...peticion, confirmed: true });
          }}>{texto.confirm}</Boton>
        </div>
      </dialog>
    </div>
  );
}

function Rama({ git, texto }: { git: GitProyecto; texto: Texto }) {
  if (git.branch) return <code>{git.branch}</code>;
  if (git.detached) return <span>{texto.detached}</span>;
  if (git.linkedMetadata) return <span>{texto.linked}</span>;
  if (git.status === "missing") return <span>{texto.noGit}</span>;
  if (git.status === "unreadable") return <span>{texto.unreadableGit}</span>;
  return <span>{texto.noBranch}</span>;
}

function EstadoFundacion({ proyecto, texto }: { proyecto: ProyectoTablero; texto: Texto }) {
  if (!proyecto.available) return <Insignia tono="atencion">{texto.unavailableFolder}</Insignia>;
  const { foundation } = proyecto;
  switch (foundation.status) {
    case "available": return foundation.complete
      ? <Insignia tono="ok">{texto.completeFoundation}</Insignia>
      : <Insignia tono="info">{texto.ongoingFoundation}</Insignia>;
    case "missing": return <Insignia tono="info">{texto.pendingFoundation}</Insignia>;
    case "unsupported": return <Insignia tono="atencion">{texto.unsupportedFoundation}</Insignia>;
    case "unavailable": return <Insignia tono="atencion">{texto.unknownFoundation}</Insignia>;
  }
}

function FichaProyecto({ proyecto, texto }: { proyecto: ProyectoTablero; texto: Texto }) {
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
        {proyecto.team && <Insignia tono="info">{texto.filter.team}</Insignia>}
        <EstadoFundacion proyecto={proyecto} texto={texto} />
      </div>
    </div>
    <p className={estilos.ruta}>{proyecto.path}</p>
    {proyecto.available && <dl className={estilos.metadatos}>
      <div><dt>{texto.branch}</dt><dd><Rama git={proyecto.git} texto={texto} /></dd></div>
      {agentes.size > 0 && <div><dt>{texto.metrics[1]}</dt><dd>
        <a href={"#/" + rutaProyecto(proyecto.id, "sesiones")} aria-label={texto.openSessions}>
          {[...agentes.values()].map(({ nombre, sesiones }) => `${nombre} (${sesiones})`).join(" · ")}
        </a>
      </dd></div>}
    </dl>}
  </li>;
}

export function ListaProyectos({ enviar }: { enviar?: typeof fetch }) {
  const { idioma } = useIdioma();
  const texto = textos[idioma];
  const api = useMemo(() => crearApiProyectos(enviar), [enviar]);
  const [tablero, cambiarTablero] = useState<TableroProyectos | null>(null);
  const [busqueda, cambiarBusqueda] = useState("");
  const [filtro, cambiarFiltro] = useState<Filtro>("all");
  const [error, cambiarError] = useState(false);
  const [intento, cambiarIntento] = useState(0);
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

  const conteos = [proyectos.length, totalSesiones, pendientes.length, tablero?.installedAgents];
  return <div className={estilos.tablero}>
    <div className={estilos.accionesTablero}>
      <EnlaceAccion href="#/proyectos/intencion">{texto.intentAction}</EnlaceAccion>
      <EnlaceAccion variante="primario" href="#/proyectos/nuevo">{texto.addAction}</EnlaceAccion>
    </div>
    {error ? <>
      <Aviso tono="error">{texto.registry}</Aviso>
      <Boton className={estilos.reintentar} onClick={() => { cambiarError(false); cambiarIntento(n => n + 1); }}>{texto.retry}</Boton>
    </> : !tablero ? <EstadoCarga etiqueta={texto.loading} /> : <>
      <dl className={estilos.contadores}>
        {texto.metrics.map((etiqueta, indice) => <div key={etiqueta}>
          <dt>{etiqueta}</dt><dd>{conteos[indice]}</dd>
          {indice === 3 && <dd><a href="#/maquina/agentes">{texto.agents}</a></dd>}
        </div>)}
      </dl>
      <div className={estilos.columnasTablero}>
        <section className={estilos.registrados}>
          <h2>{texto.registered}</h2>
          <div className={estilos.herramientas}>
            <Campo type="search" etiqueta={texto.search} value={busqueda} onChange={e => cambiarBusqueda(e.target.value)} />
            <Segmentado etiqueta={texto.filters} valor={filtro} cambiar={cambiarFiltro}
              opciones={filtros.map(valor => ({ valor, contenido: texto.filter[valor] }))} />
          </div>
          {resultados.length > 0 ? <ul className={estilos.lista}>
            {resultados.map(proyecto => <FichaProyecto key={proyecto.id} proyecto={proyecto} texto={texto} />)}
          </ul> : <EstadoVacio titulo={proyectos.length ? texto.noMatch : texto.emptyList} />}
        </section>
        <aside className={estilos.pendientes}>
          <h2>{texto.filter.attention}</h2>
          {pendientes.length > 0 ? <ul className={estilos.lista}>
            {pendientes.map(({ proyecto, sesion }) => <li key={sesion.id}>
              <div className={estilos.datosPendiente}><strong>{proyecto.name}</strong><span>{sesion.agentName}</span></div>
              <EnlaceAccion variante="secundario" href={"#/" + rutaProyecto(proyecto.id, "sesiones") + "?" + new URLSearchParams({ chat: sesion.id })}>
                {texto.review}
              </EnlaceAccion>
            </li>)}
          </ul> : <p>{texto.noReviews}</p>}
        </aside>
      </div>
    </>}
  </div>;
}
