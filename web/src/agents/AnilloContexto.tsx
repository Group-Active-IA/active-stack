import { useEffect, useId, useRef, useState, type CSSProperties } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton, Icono } from "../ui";
import estilos from "./ChatAgente.module.css";

/** Desde este porcentaje el anillo toma color de atención y el menú avisa que conviene compactar. */
export const CONTEXTO_ALTO = 80;

/**
 * Anillo junto a «Enviar» con lo que va usado del contexto. Al tocarlo abre un menú con el porcentaje y el botón
 * «Compactar», así no queda un botón suelto pegado a «Enviar». Cómo terminó la compactación se ve en el pie del cuadro.
 */
export function AnilloContexto({pct, conocido, compactando, bloqueado, alCompactar}: {
  /** Porcentaje usado (0 a 100). */
  pct: number;
  /** El agente informó el contexto; si no, el anillo queda vacío y el menú lo dice. */
  conocido: boolean;
  compactando: boolean;
  bloqueado: boolean;
  alCompactar: () => void;
}) {
  const { t } = useIdioma();
  const menu = useId();
  const [abierto, setAbierto] = useState(false);
  const raiz = useRef<HTMLDivElement>(null);
  const boton = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!abierto) return;
    const fuera = (e: PointerEvent) => { if (!raiz.current?.contains(e.target as Node)) setAbierto(false); };
    document.addEventListener("pointerdown", fuera);
    return () => document.removeEventListener("pointerdown", fuera);
  }, [abierto]);

  const alto = conocido && pct >= CONTEXTO_ALTO;
  const titulo = conocido ? t("chat.datoContextoUsado", pct) : t("chat.datoContexto");
  const relleno = {"--pct": `${conocido ? pct : 0}%`} as CSSProperties;
  return <div className={estilos.contextoAnillo} ref={raiz} onKeyDown={e => {
    if (e.key === "Escape" && abierto) { e.preventDefault(); setAbierto(false); boton.current?.focus(); }
  }}>
    <Boton ref={boton} tamano="sm" className={`${estilos.anillo} ${alto ? estilos.anilloAlto : ""}`} style={relleno}
      aria-label={t("chat.contextoAnillo", titulo)} title={titulo} aria-haspopup="dialog" aria-expanded={abierto}
      aria-controls={menu} aria-busy={compactando || undefined} onClick={() => setAbierto(v => !v)}>
      <span aria-hidden="true">{conocido ? pct : "–"}</span>
    </Boton>
    {abierto && <div id={menu} role="dialog" aria-label={t("chat.contextoMenu")} className={estilos.menuContexto}>
      <strong>{titulo}</strong>
      {conocido && <div className={estilos.barraContexto} aria-hidden="true"><i className={alto ? estilos.anilloAlto : ""} style={relleno} /></div>}
      <p>{alto ? t("chat.avisoContexto", pct) : t("chat.compactarAyuda")}</p>
      <Boton tamano="sm" icono={<Icono nombre="capas" />} enCurso={compactando} disabled={bloqueado}
        onClick={alCompactar}>{t("chat.compactar")}</Boton>
    </div>}
  </div>;
}
