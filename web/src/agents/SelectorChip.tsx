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
export function SelectorChip({etiqueta, nombreAccesible, valor, vacio, opciones, bloqueado, alAbrir, alElegir}: {
  etiqueta: string;
  nombreAccesible: string;
  valor: string;
  vacio: string;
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
  return <div className={estilos.permisos} ref={raiz} onKeyDown={e => {
    if (e.key === "Escape" && abierto) { e.preventDefault(); setAbierto(false); boton.current?.focus(); }
  }}>
    <Boton ref={boton} tamano="sm" className={estilos.chipBoton} aria-label={nombreAccesible} aria-haspopup="menu"
      aria-expanded={abierto} aria-controls={menu} disabled={bloqueado}
      onClick={() => { if (!abierto) alAbrir?.(); setAbierto(v => !v); }}>
      {etiqueta}: {actual} <Icono nombre="chevron" />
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
