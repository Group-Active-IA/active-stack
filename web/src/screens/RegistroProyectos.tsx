import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { rutaProyecto } from "../shell/rutas";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EnlaceAccion, EstadoCarga, Segmentado } from "../ui";
import {
  crearApiProyectos, ProyectoError,
  type AltaProyecto, type Directorio, type InspeccionProyecto, type OrigenProyecto, type Proyecto,
} from "./proyectosApi";
import estilos from "./RegistroProyectos.module.css";

const textos = {
  es: {
    intro: "Abrí una carpeta existente, creá una nueva o cloná un repositorio.",
    open: ["Abrir carpeta existente", "Inspeccionar y registrar"],
    create: ["Crear carpeta nueva", "Elegir dónde empezar"],
    clone: ["Clonar repositorio", "Usar una URL de Git"],
    origin: "Origen del proyecto", directory: "Carpeta del proyecto", parent: "Carpeta superior", destination: "Carpeta de destino",
    choose: "Elegir carpeta", useFolder: "Usar esta carpeta", up: "Subir un nivel", noFolders: "No hay subcarpetas visibles.",
    findings: "Qué encontramos", found: "Detectado", missing: "Sin detectar", empty: "Elegí una carpeta para inspeccionarla.",
    inspect: "Registrar la carpeta no modifica sus archivos.", name: "Nombre del proyecto", url: "URL del repositorio",
    cancel: "Cancelar", add: "Agregar al panel", next: "Continuar", confirm: "Confirmar", loading: "Cargando",
    createTitle: "Crear carpeta", cloneTitle: "Clonar repositorio",
    createText: "Se creará un repositorio Git en la carpeta indicada.",
    cloneText: "Git clonará el repositorio en una carpeta nueva dentro del destino.",
    invalid: "Revisá los datos y elegí una carpeta válida.", unavailable: "La carpeta ya no está disponible.",
    exists: "La carpeta de destino ya existe.", git: "Git no pudo completar la operación. Revisá la URL y el acceso al repositorio.",
    registry: "No se pudo acceder al registro de proyectos.", emptyList: "Todavía no hay proyectos registrados.",
    addAction: "Agregar proyecto", intentAction: "Empezar por un problema", retry: "Reintentar",
  },
  en: {
    intro: "Open an existing folder, create a new one, or clone a repository.",
    open: ["Open an existing folder", "Inspect and register"],
    create: ["Create a new folder", "Choose where to start"],
    clone: ["Clone a repository", "Use a Git URL"],
    origin: "Project source", directory: "Project folder", parent: "Parent folder", destination: "Destination folder",
    choose: "Choose folder", useFolder: "Use this folder", up: "Go up one level", noFolders: "There are no visible subfolders.",
    findings: "What we found", found: "Detected", missing: "Not detected", empty: "Choose a folder to inspect it.",
    inspect: "Registering this folder leaves its files intact.", name: "Project name", url: "Repository URL",
    cancel: "Cancel", add: "Add to panel", next: "Continue", confirm: "Confirm", loading: "Loading",
    createTitle: "Create folder", cloneTitle: "Clone repository",
    createText: "A Git repository will be created in the selected folder.",
    cloneText: "Git will clone the repository into a new folder within the destination.",
    invalid: "Check the inputs and select a valid folder.", unavailable: "The folder is no longer available.",
    exists: "The destination folder already exists.", git: "Git could not complete the operation. Check the URL and repository access.",
    registry: "Could not access the project registry.", emptyList: "There are no registered projects yet.",
    addAction: "Add project", intentAction: "Start with a problem", retry: "Retry",
  },
} as const;

const origenes = ["open", "create", "clone"] as const;

function mensajeError(error: unknown, texto: typeof textos.es | typeof textos.en) {
  switch (error instanceof ProyectoError ? error.codigo : "") {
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
  const [seleccion, cambiarSeleccion] = useState<Directorio | null>(null);
  const [inspeccion, cambiarInspeccion] = useState<InspeccionProyecto | null>(null);
  const [carpeta, cambiarCarpeta] = useState<Directorio | null>(null);
  const [nombre, cambiarNombre] = useState("");
  const [url, cambiarURL] = useState("");
  const [error, cambiarError] = useState("");
  const [errorCarpeta, cambiarErrorCarpeta] = useState("");
  const [explorando, cambiarExplorando] = useState(false);
  const [ocupado, cambiarOcupado] = useState(false);
  const [peticion, cambiarPeticion] = useState<AltaProyecto | null>(null);
  const selector = useRef<HTMLDialogElement>(null);
  const confirmacion = useRef<HTMLDialogElement>(null);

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
      cambiarSeleccion(carpeta);
      cambiarInspeccion(detalle);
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
      confirmacion.current?.close();
      if (intencion) intencion.alCrear(proyecto);
      else window.location.hash = "#/" + rutaProyecto(proyecto.id, "resumen");
    } catch (e) {
      confirmacion.current?.close();
      cambiarError(mensajeError(e, texto));
    } finally {
      cambiarOcupado(false);
    }
  }

  function enviarFormulario(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (ocupado || !seleccion || intencion?.puedeCrear === false) return;
    const request: AltaProyecto = { action: origen, path: seleccion.path };
    if (origen === "open") {
      void guardar(request);
      return;
    }
    if (origen === "create") request.name = nombre;
    if (origen === "clone") request.url = url;
    cambiarPeticion(request);
    confirmacion.current?.showModal();
  }

  const estado = (marca: boolean | undefined) => marca === undefined ? "—" : marca ? texto.found : texto.missing;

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
          cambiarSeleccion(null);
          cambiarInspeccion(null);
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
          <Boton onClick={abrirSelector} disabled={ocupado}>{texto.choose}</Boton>
        </div>
        {origen === "open" && <>
          <h2>{texto.findings}</h2>
          {inspeccion ? <dl>
            <div><dt>Git</dt><dd>{estado(inspeccion.git)}</dd></div>
            <div><dt>OpenSpec</dt><dd>{estado(inspeccion.openSpec)}</dd></div>
            <div><dt>{idioma === "es" ? "Fundación" : "Foundation"}</dt><dd>{estado(inspeccion.foundation)}</dd></div>
          </dl> : <p>{texto.empty}</p>}
          <p>{texto.inspect}</p>
        </>}
        {error && <Aviso tono="error">{error}</Aviso>}
        <div className={estilos.acciones}>
          <EnlaceAccion variante="fantasma" href="#/proyectos">{texto.cancel}</EnlaceAccion>
          <Boton variante="primario" type="submit" enCurso={ocupado} disabled={!seleccion || intencion?.puedeCrear === false}>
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

export function ListaProyectos({ enviar }: { enviar?: typeof fetch }) {
  const { idioma } = useIdioma();
  const texto = textos[idioma];
  const api = useMemo(() => crearApiProyectos(enviar), [enviar]);
  const [proyectos, cambiarProyectos] = useState<Proyecto[] | null>(null);
  const [error, cambiarError] = useState(false);
  const [intento, cambiarIntento] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    void api.listar(controller.signal).then(
      list => { if (!controller.signal.aborted) cambiarProyectos(list); },
      () => { if (!controller.signal.aborted) cambiarError(true); },
    );
    return () => controller.abort();
  }, [api, intento]);

  return <div className={estilos.registro}>
    <div className={estilos.acciones}>
      <EnlaceAccion href="#/proyectos/intencion">{texto.intentAction}</EnlaceAccion>
      <EnlaceAccion variante="primario" href="#/proyectos/nuevo">{texto.addAction}</EnlaceAccion>
    </div>
    {error ? <>
      <Aviso tono="error">{texto.registry}</Aviso>
      <Boton onClick={() => { cambiarError(false); cambiarIntento(intento + 1); }}>{texto.retry}</Boton>
    </> : proyectos === null ? <EstadoCarga etiqueta={texto.loading} /> : proyectos.length ? (
      <ul className={estilos.lista}>{proyectos.map(proyecto => <li key={proyecto.id}>
        <a href={"#/" + rutaProyecto(proyecto.id, "resumen")}>{proyecto.name}</a>
        <small className={estilos.ruta}>{proyecto.path}</small>
      </li>)}</ul>
    ) : <p>{texto.emptyList}</p>}
  </div>;
}
