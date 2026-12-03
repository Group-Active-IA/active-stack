import { useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { Boton } from "./Boton";
import estilos from "./Pestanas.module.css";

export interface Pestana {
  id: string;
  etiqueta: string;
  contenido: ReactNode;
}

const CANDIDATOS_TAB = 'a[href], button, input:not([type="hidden"]), select, textarea, summary, [contenteditable="true"], [tabindex]';

// Panel de una pestaña. Si no tiene nada enfocable adentro (por ejemplo, solo texto), el propio
// panel recibe una parada de Tab: sin ella el teclado salta del tab al contenido siguiente y
// quien usa lector de pantalla nunca llega al panel (patrón de pestañas del WAI-ARIA).
function Panel({ id, etiquetadoPor, oculto, children }: { id: string; etiquetadoPor: string; oculto: boolean; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const [sinEnfocables, setSinEnfocables] = useState(false);

  // Sin lista de dependencias a propósito: el contenido puede cambiar entre renders.
  useLayoutEffect(() => {
    const panel = ref.current;
    if (oculto || !panel) return;

    const contieneParada = Array.from(panel.querySelectorAll<HTMLElement>(CANDIDATOS_TAB)).some(
      (elemento) =>
        elemento.tabIndex >= 0 &&
        !elemento.matches(":disabled") &&
        !elemento.closest("[hidden], [inert]") &&
        (elemento.checkVisibility?.({ visibilityProperty: true }) ?? true),
    );
    setSinEnfocables(!contieneParada);
  });

  return (
    <div
      ref={ref}
      role="tabpanel"
      id={id}
      aria-labelledby={etiquetadoPor}
      hidden={oculto}
      tabIndex={sinEnfocables ? 0 : undefined}
      className={estilos.panel}
    >
      {children}
    </div>
  );
}

// Patrón de pestañas del WAI-ARIA: una sola parada de Tab y flechas, Inicio y Fin para moverse.
export function Pestanas({ etiqueta, pestanas, inicial = 0 }: { etiqueta: string; pestanas: readonly Pestana[]; inicial?: number }) {
  const base = useId();
  const [activa, setActiva] = useState(inicial);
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
          <Boton
            variante="fantasma"
            tamano="sm"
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
          </Boton>
        ))}
      </div>
      {pestanas.map((p, i) => (
        <Panel key={p.id} id={`${base}-panel-${p.id}`} etiquetadoPor={`${base}-tab-${p.id}`} oculto={i !== activa}>
          {p.contenido}
        </Panel>
      ))}
    </div>
  );
}
