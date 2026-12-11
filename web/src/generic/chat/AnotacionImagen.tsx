import { useEffect, useId, useRef, useState, type PointerEvent } from "react";
import { useIdioma } from "../../i18n/idioma";
import { Boton, Campo } from "../../ui";
import styles from "./ImagenChat.module.css";

type Punto = {x: number; y: number};
type Region = Punto & {ancho: number; alto: number};

const REGION_INICIAL = {x: 0.2, y: 0.2, ancho: 0.6, alto: 0.6};
const MINIMO = 0.02;
const MAX_PIXELES = 16 << 20;
const FLECHAS: Record<string, Punto> = {
  ArrowUp: {x: 0, y: -1}, ArrowDown: {x: 0, y: 1},
  ArrowLeft: {x: -1, y: 0}, ArrowRight: {x: 1, y: 0},
};

function acotar(valor: number, hasta = 1, desde = 0) {
  return Math.max(desde, Math.min(valor, hasta));
}

function posicion(evento: PointerEvent<HTMLDivElement>): Punto {
  const caja = evento.currentTarget.getBoundingClientRect();
  return {x: acotar((evento.clientX - caja.left) / caja.width), y: acotar((evento.clientY - caja.top) / caja.height)};
}

function regionEntre(a: Punto, b: Punto): Region {
  const x = Math.min(a.x, b.x), y = Math.min(a.y, b.y);
  return {
    x: acotar(x, 1 - MINIMO), y: acotar(y, 1 - MINIMO),
    ancho: acotar(Math.abs(a.x - b.x), 1, MINIMO), alto: acotar(Math.abs(a.y - b.y), 1, MINIMO),
  };
}

async function rasterizar(origen: HTMLImageElement, region: Region, nota: string) {
  const {naturalWidth: ancho, naturalHeight: alto} = origen;
  if (!ancho || !alto || ancho * alto > MAX_PIXELES) throw new Error("image dimensions");
  const salida = document.createElement("canvas");
  salida.width = ancho;
  salida.height = alto;
  const contexto = salida.getContext("2d");
  if (!contexto) throw new Error("canvas unavailable");
  contexto.drawImage(origen, 0, 0);
  const regionPx = [region.x * ancho, region.y * alto, region.ancho * ancho, region.alto * alto] as const;
  const tinta = getComputedStyle(origen).getPropertyValue("--as-color-accent").trim();
  contexto.strokeStyle = "white";
  contexto.lineWidth = Math.max(3, Math.round(Math.min(ancho, alto) / 100));
  contexto.strokeRect(...regionPx);
  contexto.strokeStyle = tinta || "black";
  contexto.lineWidth = Math.max(1, contexto.lineWidth / 2);
  contexto.strokeRect(...regionPx);
  if (nota) {
    const texto = Math.min(alto / 4, Math.max(12, ancho / 42));
    contexto.fillStyle = "black";
    contexto.fillRect(0, alto - texto * 1.75, ancho, texto * 1.75);
    contexto.fillStyle = "white";
    contexto.font = `${texto}px sans-serif`;
    contexto.textBaseline = "middle";
    contexto.fillText(nota, ancho * 0.025, alto - texto * 0.875, ancho * 0.95);
  }
  return new Promise<Blob>((resolver, rechazar) => {
    salida.toBlob(blob => blob ? resolver(blob) : rechazar(new Error("image encoding")), "image/png");
  });
}

export function AnotacionImagen({url, alt, comprobar, adjuntar, cerrar, maxBytes}: {
  url: string;
  alt: string;
  maxBytes: number;
  comprobar: (signal: AbortSignal) => Promise<boolean>;
  adjuntar: (file: File, signal: AbortSignal) => Promise<boolean>;
  cerrar: () => void;
}) {
  const {t} = useIdioma();
  const instruccionesId = useId();
  const [region, setRegion] = useState(REGION_INICIAL);
  const [nota, setNota] = useState("");
  const [procesando, setProcesando] = useState(false);
  const [error, setError] = useState<"grande" | "noDisponible">();
  const lienzo = useRef<HTMLDivElement>(null);
  const imagen = useRef<HTMLImageElement>(null);
  const inicio = useRef<{punto: Punto; id: number} | null>(null);
  const solicitud = useRef<AbortController | null>(null);

  useEffect(() => {
    lienzo.current?.focus({preventScroll: true});
    return () => solicitud.current?.abort();
  }, []);

  async function irAlBorrador() {
    if (solicitud.current || !imagen.current) return;
    const abortar = new AbortController();
    solicitud.current = abortar;
    setProcesando(true);
    setError(undefined);
    try {
      const origen = imagen.current;
      if (!await comprobar(abortar.signal)) throw new Error("capture unavailable");
      if (abortar.signal.aborted) return;
      const png = await rasterizar(origen, region, nota.trim());
      if (abortar.signal.aborted) return;
      if (png.size > maxBytes) {
        setError("grande");
        return;
      }
      const archivo = new File([png], t("chat.anotacionArchivo"), {type: "image/png"});
      if (await adjuntar(archivo, abortar.signal)) cerrar();
    } catch {
      if (!abortar.signal.aborted) setError("noDisponible");
    } finally {
      solicitud.current = null;
      if (!abortar.signal.aborted) setProcesando(false);
    }
  }

  function cancelar() {
    solicitud.current?.abort();
    cerrar();
  }

  return <div className={styles.anotacion} onKeyDown={event => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    event.stopPropagation();
    if (!event.repeat) cancelar();
  }}>
    <p id={instruccionesId}>{t("chat.anotacionTeclado")}</p>
    <div ref={lienzo} className={styles.lienzo} tabIndex={0} role="group" aria-label={t("chat.anotacionRegion")}
      aria-describedby={instruccionesId} onKeyDown={event => {
        const delta = FLECHAS[event.key];
        if (procesando || !delta) return;
        event.preventDefault();
        const paso = 0.02;
        setRegion(actual => event.shiftKey
          ? {...actual, ancho: acotar(actual.ancho + delta.x * paso, 1 - actual.x, MINIMO),
              alto: acotar(actual.alto + delta.y * paso, 1 - actual.y, MINIMO)}
          : {...actual, x: acotar(actual.x + delta.x * paso, 1 - actual.ancho),
              y: acotar(actual.y + delta.y * paso, 1 - actual.alto)});
      }} onPointerDown={event => {
        if (procesando || inicio.current || event.button !== 0) return;
        inicio.current = {punto: posicion(event), id: event.pointerId};
        event.currentTarget.setPointerCapture(event.pointerId);
      }} onPointerMove={event => {
        if (inicio.current?.id === event.pointerId) setRegion(regionEntre(inicio.current.punto, posicion(event)));
      }} onLostPointerCapture={() => { inicio.current = null; }}>
      <img className={styles.captura} ref={imagen} src={url} alt={alt} draggable={false} />
      <span aria-hidden="true" className={styles.region} style={{
        left: `${region.x * 100}%`, top: `${region.y * 100}%`,
        width: `${region.ancho * 100}%`, height: `${region.alto * 100}%`,
      }} />
    </div>
    <Campo etiqueta={t("chat.anotacionNota")} maxLength={100} value={nota} disabled={procesando}
      onChange={event => setNota(event.target.value)} />
    <p>{t("chat.anotacionEnvio")}</p>
    {error && <p role="alert">{error === "grande"
      ? t("adjuntos.rechazo.imagenGrande", t("chat.anotacionArchivo"))
      : t("chat.anotacionNoDisponible")}</p>}
    <div className={styles.anotacionAcciones}>
      <Boton tamano="sm" enCurso={procesando} onClick={() => void irAlBorrador()}>{t("chat.anotacionAdjuntar")}</Boton>
      <Boton tamano="sm" variante="fantasma" onClick={cancelar}>{t("chat.anotacionCancelar")}</Boton>
    </div>
  </div>;
}
