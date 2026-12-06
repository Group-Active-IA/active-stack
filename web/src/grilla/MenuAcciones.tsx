import { useEffect, useId, useRef, useState } from "react";
import { Boton, BotonIcono } from "../ui";
import estilos from "./MenuAcciones.module.css";

export interface AccionMenu { id: string; texto: string; alElegir: () => void }

// Menú de acciones del conjunto («⋯»): se abre con clic o Enter, se recorre con
// flechas y se cierra con Escape o al hacer clic afuera.
export function MenuAcciones({ etiqueta, acciones }: { etiqueta: string; acciones: AccionMenu[] }) {
  const id = useId();
  const raiz = useRef<HTMLDivElement>(null);
  const [abierto, setAbierto] = useState(false);

  useEffect(() => {
    if (!abierto) return;
    raiz.current?.querySelector<HTMLElement>('[role="menuitem"]')?.focus();
    const fuera = (e: PointerEvent) => { if (!raiz.current?.contains(e.target as Node)) setAbierto(false); };
    document.addEventListener("pointerdown", fuera);
    return () => document.removeEventListener("pointerdown", fuera);
  }, [abierto]);

  function teclas(e: React.KeyboardEvent) {
    const items = [...(raiz.current?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])];
    const actual = items.indexOf(document.activeElement as HTMLElement);
    if (e.key === "Escape") { setAbierto(false); raiz.current?.querySelector<HTMLElement>("button")?.focus(); }
    else if (e.key === "ArrowDown") { e.preventDefault(); items[(actual + 1) % items.length]?.focus(); }
    else if (e.key === "ArrowUp") { e.preventDefault(); items[(actual - 1 + items.length) % items.length]?.focus(); }
  }

  return <div ref={raiz} className={estilos.raiz} onKeyDown={teclas}>
    <BotonIcono icono="mas" etiqueta={etiqueta} aria-haspopup="menu" aria-expanded={abierto} aria-controls={abierto ? id : undefined}
      onClick={() => setAbierto(a => !a)} />
    {abierto && <div id={id} role="menu" aria-label={etiqueta} className={estilos.menu}>
      {acciones.map(a => <Boton key={a.id} role="menuitem" variante="fantasma" className={estilos.item}
        onClick={() => { setAbierto(false); a.alElegir(); }}>{a.texto}</Boton>)}
    </div>}
  </div>;
}
