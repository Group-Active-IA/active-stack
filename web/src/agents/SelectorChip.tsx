import { useEffect, useId, useRef, useState } from "react";
import { Boton, Icono } from "../ui";
import estilos from "./ChatAgente.module.css";

export interface OpcionChip {
  id: string;
  nombre: string;
}

/**
 * Etiqueta redonda con un menú propio, igual al de permisos, en lugar del desplegable nativo del navegador.
 * El valor actual se marca; si no coincide con ninguna opción se muestra `vacio` como texto.
 */
export function SelectorChip({etiqueta, nombreAccesible, valor, vacio, texto, predeterminado = false, marca, descripcion, nombreBoton, opciones, bloqueado, alAbrir, alElegir}: {
  /** Prefijo de la descripción accesible («Modelo»); no se muestra en la etiqueta. */
  etiqueta: string;
  nombreAccesible: string;
  valor: string;
  vacio: string;
  /** Texto corto de la etiqueta: solo el valor. Sin él se usa el nombre de la opción elegida. */
  texto?: string;
  /** El valor es el predeterminado (no se eligió nada): se atenúa y suma `marca`. */
  predeterminado?: boolean;
  marca?: string;
  /** Texto completo para lectores de pantalla y para el título, p. ej. «Modelo: Predeterminado (Sonnet 5.5)». */
  descripcion?: string;
  /** Nombre accesible del botón («Elegir modelo. Actual: …»); sin él se usa `descripcion`. El título sigue siendo `descripcion`. */
  nombreBoton?: string;
  opciones: OpcionChip[];
  bloqueado: boolean;
  alAbrir?: () => void;
  alElegir: (id: string) => void;
}) {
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

  const actual = opciones.find(item => item.id === valor)?.nombre ?? (valor || vacio);
  const visible = texto ?? actual;
  const completa = descripcion ?? `${etiqueta}: ${actual}`;
  return <div className={estilos.permisos} ref={raiz} onKeyDown={e => {
    if (e.key === "Escape" && abierto) { e.preventDefault(); setAbierto(false); boton.current?.focus(); }
  }}>
    <Boton ref={boton} tamano="sm" className={estilos.chipBoton} aria-label={nombreBoton ?? completa} aria-haspopup="menu"
      aria-expanded={abierto} aria-controls={menu} disabled={bloqueado} title={completa}
      onClick={() => { if (!abierto) alAbrir?.(); setAbierto(v => !v); }}>
      <span className={`${estilos.chipValor} ${predeterminado ? estilos.chipPred : ""}`}>{visible}</span>
      {predeterminado && marca && <span className={estilos.chipMarca} aria-hidden="true">{marca}</span>}
      <Icono nombre="chevron" />
    </Boton>
    {abierto && <div id={menu} role="menu" aria-label={nombreAccesible} className={`${estilos.menuPermisos} ${estilos.menuCorto}`}>
      {opciones.map(item => <Boton key={item.id} variante="fantasma" role="menuitemradio" aria-checked={item.id === valor}
        className={estilos.opcionPermiso} onClick={() => {
          setAbierto(false);
          boton.current?.focus();
          if (item.id !== valor) alElegir(item.id);
        }}>
        <strong>{item.nombre}</strong>
      </Boton>)}
    </div>}
  </div>;
}
