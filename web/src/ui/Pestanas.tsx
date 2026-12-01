import { useId, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import estilos from "./Pestanas.module.css";

export interface Pestana {
  id: string;
  etiqueta: string;
  contenido: ReactNode;
}

// Patrón de pestañas del WAI-ARIA: una sola parada de Tab y flechas, Inicio y Fin para moverse.
export function Pestanas({ etiqueta, pestanas }: { etiqueta: string; pestanas: readonly Pestana[] }) {
  const base = useId();
  const [activa, setActiva] = useState(0);
  const botones = useRef<(HTMLButtonElement | null)[]>([]);

  function ir(indice: number) {
    const n = (indice + pestanas.length) % pestanas.length;
    setActiva(n);
    botones.current[n]?.focus();
  }

  function alTeclear(e: KeyboardEvent<HTMLButtonElement>) {
    const mover: Record<string, number | undefined> = {
      ArrowRight: activa + 1,
      ArrowLeft: activa - 1,
      Home: 0,
      End: pestanas.length - 1,
    };
    const destino = mover[e.key];
    if (destino === undefined) return;
    e.preventDefault();
    ir(destino);
  }

  return (
    <div>
      <div role="tablist" aria-label={etiqueta} className={estilos.lista}>
        {pestanas.map((p, i) => (
          <button
            key={p.id}
            ref={(el) => {
              botones.current[i] = el;
            }}
            type="button"
            role="tab"
            id={`${base}-tab-${p.id}`}
            aria-selected={i === activa}
            aria-controls={`${base}-panel-${p.id}`}
            tabIndex={i === activa ? 0 : -1}
            className={estilos.pestana}
            onClick={() => setActiva(i)}
            onKeyDown={alTeclear}
          >
            {p.etiqueta}
          </button>
        ))}
      </div>
      {pestanas.map((p, i) => (
        <div
          key={p.id}
          role="tabpanel"
          id={`${base}-panel-${p.id}`}
          aria-labelledby={`${base}-tab-${p.id}`}
          hidden={i !== activa}
          className={estilos.panel}
        >
          {p.contenido}
        </div>
      ))}
    </div>
  );
}
