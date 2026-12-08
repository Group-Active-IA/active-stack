import { useEffect, useId, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton } from "../ui/Boton";
import { Icono } from "../ui/Icono";
import estilos from "./PreferenciasMenu.module.css";
import { SelectorIdioma } from "./SelectorIdioma";
import { SelectorModo } from "./SelectorModo";
import { SelectorTema } from "./SelectorTema";

/** Idioma, tema y nivel de detalle en un solo botón de la barra lateral, como en otras apps: plegada o abierta, ocupa lo mismo. */
export function PreferenciasMenu() {
  const { t } = useIdioma();
  const [abierto, setAbierto] = useState(false);
  const contenedor = useRef<HTMLDivElement>(null);
  const boton = useRef<HTMLButtonElement>(null);
  const idPanel = useId();

  useEffect(() => {
    if (!abierto) return;
    function fuera(e: PointerEvent) {
      if (!contenedor.current?.contains(e.target as Node)) setAbierto(false);
    }
    document.addEventListener("pointerdown", fuera);
    return () => document.removeEventListener("pointerdown", fuera);
  }, [abierto]);

  return <div ref={contenedor} className={estilos.contenedor}
    onKeyDown={e => {
      if (e.key === "Escape" && abierto) { e.stopPropagation(); setAbierto(false); boton.current?.focus(); }
    }}>
    <Boton ref={boton} variante="lateral" className={estilos.boton} title={t("menuPref.titulo")}
      aria-expanded={abierto} aria-controls={idPanel} aria-haspopup="dialog"
      icono={<Icono nombre="engranaje" clase={estilos.icono} />} onClick={() => setAbierto(a => !a)}>
      <span className={estilos.texto} data-texto-pref="">{t("menuPref.titulo")}</span>
    </Boton>
    {abierto && <div id={idPanel} role="dialog" aria-label={t("menuPref.titulo")} className={estilos.panel}>
      <div className={estilos.fila}><span>{t("menuPref.idioma")}</span><SelectorIdioma /></div>
      <div className={estilos.fila}><span>{t("menuPref.tema")}</span><SelectorTema /></div>
      <div className={estilos.fila}><span>{t("menuPref.detalle")}</span><SelectorModo /></div>
    </div>}
  </div>;
}
