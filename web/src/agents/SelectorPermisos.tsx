import { useEffect, useId, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import { Aviso, Boton, Icono } from "../ui";
import { chatAPI, type NivelPermiso } from "./chatApi";
import estilos from "./ChatAgente.module.css";

// Estos modos dejan al agente actuar sin preguntar: piden confirmación cada vez.
const PELIGROSOS: readonly NivelPermiso[] = ["bypassPermissions", "danger-full-access"];

/** «Manual (pedir permiso)» se muestra como «Manual»: la aclaración va en la descripción. */
const corto = (texto: string) => texto.split(" (")[0]!;

/**
 * Permisos del chat, como menú con la descripción de cada modo. Ofrece solo lo que el agente declara:
 * sus modos propios, o pedir permiso y solo leer.
 */
export function SelectorPermisos({projectId, id, niveles, actual, bloqueado, alFallar, alCambiar}: {
  projectId: string;
  id: string;
  niveles: NivelPermiso[];
  actual: NivelPermiso;
  bloqueado: boolean;
  alFallar: () => void;
  alCambiar: (nivel: NivelPermiso) => void;
}) {
  const { t } = useIdioma();
  const menu = useId();
  const [abierto, setAbierto] = useState(false);
  const [pendiente, setPendiente] = useState<NivelPermiso>();
  const raiz = useRef<HTMLDivElement>(null);
  const boton = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!abierto) return;
    const fuera = (e: PointerEvent) => { if (!raiz.current?.contains(e.target as Node)) setAbierto(false); };
    document.addEventListener("pointerdown", fuera);
    return () => document.removeEventListener("pointerdown", fuera);
  }, [abierto]);

  async function aplicar(nivel: NivelPermiso, confirm: boolean) {
    try {
      await chatAPI.permisos(projectId, id, nivel, confirm);
      alCambiar(nivel);
    } catch { alFallar(); }
    setPendiente(undefined);
  }

  function elegir(nivel: NivelPermiso) {
    setAbierto(false);
    boton.current?.focus();
    if (nivel === actual) return;
    if (PELIGROSOS.includes(nivel)) setPendiente(nivel);
    else void aplicar(nivel, false);
  }

  const etiqueta = (nivel: NivelPermiso) => corto(t(`chat.permisos.${nivel}` as ClaveTexto));
  return <div className={`${estilos.permisos} ${estilos.permisosNivel}`} ref={raiz} onKeyDown={e => {
    if (e.key === "Escape" && abierto) { e.preventDefault(); setAbierto(false); boton.current?.focus(); }
  }}>
    <Boton ref={boton} tamano="sm" className={estilos.chipBoton} aria-label={`${t("chat.permisos")}: ${etiqueta(actual)}`} title={`${t("chat.permisos")}: ${etiqueta(actual)}`}
      aria-haspopup="menu" aria-expanded={abierto} aria-controls={menu} disabled={bloqueado} onClick={() => setAbierto(v => !v)}>
      <Icono nombre="escudo" /><span className={estilos.permisoTexto}>{etiqueta(actual)}</span><Icono nombre="chevron" />
    </Boton>
    {abierto && <div id={menu} role="menu" aria-label={t("chat.permisos")} className={estilos.menuPermisos}>
      {niveles.map(valor => <Boton key={valor} variante="fantasma" role="menuitemradio" aria-checked={valor === actual}
        className={estilos.opcionPermiso} onClick={() => elegir(valor)}>
        <strong>{etiqueta(valor)}</strong>
        <small>{t(`chat.permisos.desc.${valor}` as ClaveTexto)}</small>
      </Boton>)}
      <small className={estilos.notaPermisos}>{t("chat.permisos.nota")}</small>
    </div>}
    {pendiente && <Aviso tono="atencion" titulo={etiqueta(pendiente)}>
      <p>{t("chat.permisos.confirmar")}</p>
      <Boton variante="primario" tamano="sm" onClick={() => void aplicar(pendiente, true)}>{t("chat.permisos.activar")}</Boton>
      <Boton tamano="sm" onClick={() => setPendiente(undefined)}>{t("chat.permisos.cancelar")}</Boton>
    </Aviso>}
  </div>;
}
