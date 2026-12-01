import { isValidElement, useEffect, useId, useMemo, useRef, useState, type ReactNode } from "react";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga } from "../ui";
import { renderizarDiagrama } from "./diagramaProyecto";
import { crearApiDocumentos, type DocumentoProyecto } from "./documentosApi";
import { destinoMarkdown, progresoMarkdown, type DestinoDocumento } from "./markdownProyecto";
import { proyectoActivo } from "./proyectosApi";
import estilos from "./DocumentosProyecto.module.css";

const textos = {
  es: {
    files: "Archivos", opening: "Cargando documentos", unavailable: "No se pudieron leer los documentos del proyecto.",
    noProject: "Elegí un proyecto para ver su documentación.", projects: "Ir a Proyectos",
    empty: "No se encontraron documentos Markdown.", truncated: "Se muestra una parte de los documentos.",
    destination: "Destino del enlace", close: "Volver", open: "Abrir enlace", retry: "Reintentar",
    diagram: "Diagrama Mermaid", source: "Ver fuente Mermaid", diagramUnavailable: "Vista gráfica no disponible para este diagrama.",
    progress: (done: number, total: number) => `${done} de ${total} tareas completas`,
  },
  en: {
    files: "Files", opening: "Loading documents", unavailable: "Could not read this project's documents.",
    noProject: "Choose a project to see its documentation.", projects: "Go to Projects",
    empty: "No Markdown documents were found.", truncated: "Only some of the documents are shown.",
    destination: "Link destination", close: "Back", open: "Open link", retry: "Try again",
    diagram: "Mermaid diagram", source: "View Mermaid source", diagramUnavailable: "A graphical preview is unavailable for this diagram.",
    progress: (done: number, total: number) => `${done} of ${total} tasks complete`,
  },
} as const;

type Textos = (typeof textos)[keyof typeof textos];

interface Rama {
  carpetas: Map<string, Rama>;
  archivos: { nombre: string; ruta: string }[];
}

function arbolDe(documentos: string[]): Rama {
  const raiz: Rama = { carpetas: new Map(), archivos: [] };
  for (const ruta of documentos) {
    const partes = ruta.split("/");
    const nombre = partes.pop()!;
    let rama = raiz;
    for (const carpeta of partes) {
      let hija = rama.carpetas.get(carpeta);
      if (!hija) {
        hija = { carpetas: new Map(), archivos: [] };
        rama.carpetas.set(carpeta, hija);
      }
      rama = hija;
    }
    rama.archivos.push({ nombre, ruta });
  }
  return raiz;
}

function ArbolDocumentos({ rama, actual, abrir }: { rama: Rama; actual: string; abrir: (ruta: string) => void }) {
  return <ul className={estilos.arbol}>
    {rama.archivos.map(({ nombre, ruta }) => <li key={ruta}>
      <button type="button" title={ruta} aria-current={ruta === actual ? "true" : undefined} onClick={() => abrir(ruta)}>
        {nombre}
      </button>
    </li>)}
    {[...rama.carpetas].map(([nombre, hija]) => <li key={nombre}>
      <details open><summary>{nombre}</summary><ArbolDocumentos rama={hija} actual={actual} abrir={abrir} /></details>
    </li>)}
  </ul>;
}

function Diagrama({ fuente, texto }: { fuente: string; texto: Textos }) {
  const lugar = useRef<HTMLDivElement>(null);
  const id = useId().replace(/[^a-z0-9_-]/gi, "");
  const [fallo, cambiarFallo] = useState(false);
  useEffect(() => {
    let activo = true;
    void renderizarDiagrama(fuente, "mermaid-" + id).then(svg => {
      if (!activo) return;
      lugar.current?.replaceChildren(...(svg ? [svg] : []));
      cambiarFallo(!svg);
    });
    return () => {
      activo = false;
    };
  }, [fuente, id]);
  return <figure className={estilos.diagrama}>
    {fallo && <p>{texto.diagramUnavailable}</p>}
    <div ref={lugar} role="img" aria-label={texto.diagram} hidden={fallo} />
    <details open={fallo || undefined}>
      <summary>{texto.source}</summary>
      <pre><code>{fuente}</code></pre>
    </details>
  </figure>;
}

function LectorMarkdown({
  documento, archivos, texto, previsualizar,
}: {
  documento: DocumentoProyecto;
  archivos: ReadonlySet<string>;
  texto: Textos;
  previsualizar: (destino: DestinoDocumento) => void;
}) {
  const progreso = useMemo(() => progresoMarkdown(documento.markdown), [documento.markdown]);
  const progresoId = useId();

  const componentes: Components = {
    h1: ({ children }) => <h2>{children}</h2>,
    img: ({ alt }) => alt ? <span>{alt}</span> : null,
    a: ({ children, href }) => {
      const destino = href && destinoMarkdown(href, documento.path, archivos);
      return destino ? (
        <button type="button" className={estilos.enlace} onClick={() => previsualizar(destino)}>{children}</button>
      ) : <span>{children}</span>;
    },
    pre: ({ children }) => {
      if (isValidElement<{ className?: string; children?: ReactNode }>(children) && children.props.className === "language-mermaid") {
        return <Diagrama fuente={String(children.props.children ?? "")} texto={texto} />;
      }
      return <pre>{children}</pre>;
    },
  };

  return <article className={estilos.markdown}>
    <p className={estilos.ruta}>{documento.path}</p>
    {progreso.total > 0 && <div className={estilos.progreso}>
      <label htmlFor={progresoId}>{texto.progress(progreso.completos, progreso.total)}</label>
      <progress id={progresoId} max={progreso.total} value={progreso.completos} />
    </div>}
    <Markdown skipHtml remarkPlugins={[remarkGfm]} components={componentes}>
      {documento.markdown}
    </Markdown>
  </article>;
}

export function DocumentosProyecto({ project = proyectoActivo(), enviar = fetch }: { project?: string | null; enviar?: typeof fetch }) {
  const { idioma } = useIdioma();
  const texto = textos[idioma];
  const api = useMemo(() => project ? crearApiDocumentos(project, enviar) : null, [project, enviar]);
  const [archivos, cambiarArchivos] = useState<string[] | null>(null);
  const [truncado, cambiarTruncado] = useState(false);
  const [ruta, cambiarRuta] = useState("");
  const [documento, cambiarDocumento] = useState<DocumentoProyecto | null>(null);
  const [error, cambiarError] = useState<"list" | "read" | null>(null);
  const [intento, reintentar] = useState(0);
  const [destino, cambiarDestino] = useState<DestinoDocumento | null>(null);
  const dialogo = useRef<HTMLDialogElement>(null);
  const destinoId = useId();

  useEffect(() => {
    if (!api) return;
    const controller = new AbortController();
    void api.listar(controller.signal).then(
      list => {
        if (controller.signal.aborted) return;
        const paths = list.files.map(file => file.path);
        cambiarArchivos(paths);
        cambiarTruncado(list.truncated);
        cambiarRuta(paths.find(path => /^openspec\/changes\/(?!archive\/)[^/]+\/tasks\.md$/i.test(path)) ?? paths[0] ?? "");
      },
      () => { if (!controller.signal.aborted) cambiarError("list"); },
    );
    return () => controller.abort();
  }, [api, intento]);

  useEffect(() => {
    if (!api || !ruta) return;
    const controller = new AbortController();
    void api.leer(ruta, controller.signal).then(
      contenido => { if (!controller.signal.aborted) cambiarDocumento(contenido); },
      () => { if (!controller.signal.aborted) cambiarError("read"); },
    );
    return () => controller.abort();
  }, [api, ruta, intento]);

  const arbol = useMemo(() => archivos ? arbolDe(archivos) : null, [archivos]);
  const conjunto = useMemo(() => new Set(archivos ?? []), [archivos]);

  function abrir(rutaNueva: string) {
    if (rutaNueva === ruta) return;
    cambiarError(null);
    cambiarDocumento(null);
    cambiarRuta(rutaNueva);
  }

  if (!api) return <><p>{texto.noProject}</p><a href="#/proyectos">{texto.projects}</a></>;

  return <div className={estilos.lector}>
    <section className={estilos.panel} aria-label={texto.files}>
      <h2>{texto.files}</h2>
      {arbol && <ArbolDocumentos rama={arbol} actual={ruta} abrir={abrir} />}
      {archivos?.length === 0 && <p>{texto.empty}</p>}
      {truncado && <p>{texto.truncated}</p>}
    </section>
    <section className={estilos.panel}>
      {error ? <>
        <Aviso tono="error">{texto.unavailable}</Aviso>
        <Boton onClick={() => {
          cambiarError(null);
          cambiarDocumento(null);
          reintentar(intento + 1);
        }}>{texto.retry}</Boton>
      </> : documento ? (
        <LectorMarkdown documento={documento} archivos={conjunto} texto={texto} previsualizar={link => {
          cambiarDestino(link);
          dialogo.current?.showModal();
        }} />
      ) : archivos?.length !== 0 && <EstadoCarga etiqueta={texto.opening} />}
    </section>
    <dialog ref={dialogo} aria-labelledby={destinoId} className={estilos.dialogo}>
      <h2 id={destinoId}>{texto.destination}</h2>
      <p>{destino?.tipo === "web" ? destino.url : destino?.ruta}</p>
      <div className={estilos.acciones}>
        <Boton onClick={() => dialogo.current?.close()}>{texto.close}</Boton>
        {destino?.tipo === "web" && (
          <a href={destino.url} target="_blank" rel="noopener noreferrer" onClick={() => dialogo.current?.close()}>
            {texto.open}
          </a>
        )}
        {destino?.tipo === "documento" && <Boton variante="primario" onClick={() => {
          abrir(destino.ruta);
          dialogo.current?.close();
        }}>{texto.open}</Boton>}
      </div>
    </dialog>
  </div>;
}
