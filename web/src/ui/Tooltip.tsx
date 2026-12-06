import { cloneElement, useEffect, useId, useRef, useState, type ReactElement } from "react";
import estilos from "./Tooltip.module.css";

const DEMORA_MS = 400;

type Hijo = ReactElement<{ "aria-describedby"?: string }>;

// Explica un control de ícono al pasar el mouse y al enfocarlo con teclado.
// Se descarta con Escape y sigue visible mientras el puntero está sobre él
// (WCAG 1.4.13). No reemplaza al nombre accesible del control.
export function Tooltip({ texto, children }: { texto: string; children: Hijo }) {
  const id = useId();
  const raiz = useRef<HTMLSpanElement>(null);
  const temporizador = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [posicion, setPosicion] = useState<{ x: number; y: number } | null>(null);

  function abrir(demora: number) {
    clearTimeout(temporizador.current);
    temporizador.current = setTimeout(() => {
      const caja = raiz.current?.getBoundingClientRect();
      if (caja) setPosicion({ x: caja.left + caja.width / 2, y: caja.bottom });
    }, demora);
  }
  function cerrar() {
    clearTimeout(temporizador.current);
    setPosicion(null);
  }
  useEffect(() => () => clearTimeout(temporizador.current), []);

  return <span ref={raiz} className={estilos.raiz}
    onMouseEnter={() => abrir(DEMORA_MS)} onMouseLeave={cerrar}
    onFocus={() => abrir(0)} onBlur={cerrar}
    onKeyDown={e => { if (e.key === "Escape" && posicion) { e.stopPropagation(); cerrar(); } }}>
    {cloneElement(children, { "aria-describedby": posicion ? id : undefined })}
    {posicion && <span id={id} role="tooltip" className={estilos.globo}
      style={{ insetInlineStart: posicion.x, insetBlockStart: posicion.y }}>{texto}</span>}
  </span>;
}
