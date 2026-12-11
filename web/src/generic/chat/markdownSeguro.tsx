import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { defaultUrlTransform, type Components } from "react-markdown";
import { fetchAPI } from "../api";
import { AnotacionImagen } from "./AnotacionImagen";
import { Boton } from "../../ui/Boton";
import { useIdioma } from "../../i18n/idioma";
import styles from "./ImagenChat.module.css";

/** Chat al que pertenecen las imágenes que sirve el backend (`/api/v1/chat/media`). */
export const ContextoMedia = createContext<{projectId: string; chatId: string} | null>(null);

const MIME_PERMITIDOS = ["png", "jpeg", "gif", "webp"];
const DATA_IMAGEN = new RegExp(`^data:image/(?:${MIME_PERMITIDOS.join("|")});base64,[A-Za-z0-9+/]+=*$`);
const MAX_DATA_URL = 1 << 20;
const RUTA_MEDIA = /^\/api\/v1\/chat\/media\?/;

/** Id de una imagen del backend si la URL es de ese endpoint; solo se usa el `id`, nunca otro chat. */
export function idMedia(src: string): string | null {
  if (!RUTA_MEDIA.test(src)) return null;
  const id = new URLSearchParams(src.slice(src.indexOf("?") + 1)).get("id");
  return id && /^[A-Za-z0-9_-]{1,64}$/.test(id) ? id : null;
}

/** Solo `data:image/*` de la lista y el endpoint local de media; ningún https remoto (filtraría la IP). */
export function imagenPermitida(src: string): boolean {
  return (src.length <= MAX_DATA_URL && DATA_IMAGEN.test(src)) || idMedia(src) !== null;
}

/** react-markdown quita `data:` por defecto: dejá pasar solo las imágenes permitidas. */
export const transformarUrl = (url: string) => imagenPermitida(url) ? url : defaultUrlTransform(url);

/** Imagen de un resultado de herramienta: se baja con la sesión (no hay cabecera en un <img>) y se muestra desde un blob local. */
export function ImagenMedia({id, alt, projectId, chatId, anotacion}: {
  id: string; alt: string; projectId: string; chatId: string;
  anotacion?: {maxBytes: number; adjuntar: (file: File, signal: AbortSignal) => Promise<boolean>};
}) {
  const {t} = useIdioma();
  const [url, setUrl] = useState<string>();
  const [fallo, setFallo] = useState(false);
  const [grande, setGrande] = useState(false);
  const [anotando, setAnotando] = useState(false);
  const [esPng, setEsPng] = useState(false);
  const ruta = `/api/v1/chat/media?${new URLSearchParams({projectId, chat: chatId, id})}`;
  useEffect(() => {
    const parar = new AbortController();
    let objeto: string | undefined;
    fetchAPI(ruta, {signal: parar.signal})
      .then(r => r.ok ? r.blob() : Promise.reject(new Error("media")))
      .then(blob => {
        if (parar.signal.aborted) return;
        setEsPng(blob.type === "image/png");
        objeto = URL.createObjectURL(blob);
        setUrl(objeto);
      })
      .catch(() => { if (!parar.signal.aborted) setFallo(true); });
    return () => { parar.abort(); if (objeto) URL.revokeObjectURL(objeto); };
  }, [ruta]);
  if (fallo) return <span role="status">{t("chat.imagenNoDisponible", alt)}</span>;
  if (!url) return <span className={styles.cargando} role="status">{t("chat.imagenCargando")}</span>;
  if (anotando && anotacion && esPng) return <AnotacionImagen url={url} alt={alt} cerrar={() => setAnotando(false)}
    {...anotacion} comprobar={async signal => {
      const respuesta = await fetchAPI(ruta, {signal});
      await respuesta.body?.cancel();
      return respuesta.ok && respuesta.headers.get("Content-Type") === "image/png";
    }} />;
  return <>
    <Boton variante="fantasma" className={styles.imagen} aria-pressed={grande} aria-label={`${alt}. ${t(grande ? "chat.imagenReducir" : "chat.imagenAmpliar")}`}
      onClick={() => setGrande(g => !g)}>
      <img src={url} alt={alt} onError={() => setFallo(true)} className={grande ? styles.grande : styles.chica} />
    </Boton>
    {anotacion && esPng && <Boton variante="fantasma" tamano="sm" onClick={() => setAnotando(true)}>{t("chat.anotacionAbrir")}</Boton>}
  </>;
}

function ImagenMarkdown({src, alt}: {src?: string; alt?: string}) {
  const contexto = useContext(ContextoMedia);
  const texto = alt ?? "";
  if (!src || !imagenPermitida(src)) return <span>{texto}</span>;
  const id = idMedia(src);
  if (id) return contexto ? <ImagenMedia id={id} alt={texto} projectId={contexto.projectId} chatId={contexto.chatId} /> : <span>{texto}</span>;
  return <img src={src} alt={texto} className={styles.chica} />;
}

export function EnlaceExternoChat({href, children}: {href?: string; children: ReactNode}) {
  return href && /^https?:\/\//i.test(href)
    ? <a href={href} target="_blank" rel="noreferrer">{children}</a>
    : <span>{children}</span>;
}

/** Markdown del chat: imágenes solo locales o `data:` permitidas, y enlaces solo http(s), para no filtrar datos ni ejecutar nada. */
export const componentesMarkdown: Components = {
  img: ({src, alt}) => <ImagenMarkdown src={typeof src === "string" ? src : undefined} alt={alt} />,
  a: ({href, children}) => <EnlaceExternoChat href={href}>{children}</EnlaceExternoChat>,
};
