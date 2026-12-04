import { useEffect, useMemo, useState, type KeyboardEvent, type ReactNode } from "react";
import ReactGridLayout, { useContainerWidth } from "react-grid-layout";
import "react-grid-layout/css/styles.css";
import { useIdioma } from "../i18n/idioma";
import { Boton } from "../ui";
import { COLUMNAS, fusionar, leerEstado, mover, redimensionar, type Celda, type EstadoGrilla } from "./layout";
import estilos from "./GrillaBloques.module.css";

export interface Bloque {
  id: string;
  titulo: string;
  contenido: ReactNode;
  celda: Omit<Celda, "i">;
  // Un bloque ocultable se desmonta al ocultarlo: no usar en chat ni terminal.
  ocultable?: boolean;
  // Fuerza el bloque a la vista aunque esté oculto (p. ej. una decisión pendiente).
  siempreVisible?: boolean;
}

const ALTO_FILA = 32;

function leer(clave: string, ids: string[], porDefecto: EstadoGrilla): EstadoGrilla {
  try { return leerEstado(localStorage.getItem(clave), ids, porDefecto); } catch { return porDefecto; }
}

// Contenedor de bloques movibles y redimensionables. Solo se mueve por la barra
// de título (el contenido, p. ej. xterm, conserva su propio arrastre), y todo
// se puede hacer con teclado. La disposición se guarda por `clave`.
export function GrillaBloques({ clave, bloques }: { clave: string; bloques: Bloque[] }) {
  const { t } = useIdioma();
  const { width, containerRef, mounted } = useContainerWidth();
  const ids = bloques.map(b => b.id).join("|");
  const porDefecto = useMemo<EstadoGrilla>(() => ({
    layout: bloques.map(b => ({ i: b.id, ...b.celda })),
    ocultos: [],
  }), [ids]);
  const [estado, setEstado] = useState<EstadoGrilla>(() => leer(clave, bloques.map(b => b.id), porDefecto));

  useEffect(() => { setEstado(leer(clave, bloques.map(b => b.id), porDefecto)); }, [clave, porDefecto]);
  useEffect(() => {
    try { localStorage.setItem(clave, JSON.stringify(estado)); } catch { /* sin almacenamiento: la disposición dura la visita */ }
  }, [clave, estado]);

  const estaOculto = (b: Bloque) => estado.ocultos.includes(b.id) && !b.siempreVisible;
  const visibles = bloques.filter(b => !estaOculto(b));
  const ocultos = bloques.filter(estaOculto);
  const layoutVisible = estado.layout.filter(c => visibles.some(b => b.id === c.i));

  function teclas(id: string, e: KeyboardEvent<HTMLElement>) {
    const d = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
    if (!d) return;
    e.preventDefault();
    setEstado(a => ({ ...a, layout: e.shiftKey ? redimensionar(a.layout, id, d[0], d[1]) : mover(a.layout, id, d[0], d[1]) }));
  }

  return <div className={estilos.grilla}>
    <div className={estilos.barra}>
      {ocultos.length > 0 && <div role="group" aria-label={t("grilla.ocultos")} className={estilos.ocultos}>
        {ocultos.map(b => <Boton key={b.id} tamano="sm" onClick={() => setEstado(a => ({ ...a, ocultos: a.ocultos.filter(id => id !== b.id) }))}>{t("grilla.mostrar", b.titulo)}</Boton>)}
      </div>}
      <Boton tamano="sm" onClick={() => setEstado(porDefecto)}>{t("grilla.restablecer")}</Boton>
    </div>
    <div ref={containerRef}>
      {mounted && <ReactGridLayout layout={layoutVisible} width={width}
        gridConfig={{ cols: COLUMNAS, rowHeight: ALTO_FILA }}
        dragConfig={{ enabled: true, handle: `.${estilos.asa}`, cancel: "button" }}
        onLayoutChange={informado => setEstado(a => ({ ...a, layout: fusionar(a.layout, informado) }))}>
        {visibles.map(b => <section key={b.id} className={estilos.bloque} aria-label={b.titulo}>
          <div className={estilos.cabecera}>
            <div className={estilos.asa} tabIndex={0} role="group" aria-label={t("grilla.asa", b.titulo)}
              onKeyDown={e => teclas(b.id, e)}>
              <h2>{b.titulo}</h2>
            </div>
            {b.ocultable && !b.siempreVisible && <Boton variante="fantasma" tamano="sm" aria-label={t("grilla.ocultar", b.titulo)}
              onClick={() => setEstado(a => ({ ...a, ocultos: [...a.ocultos, b.id] }))}>×</Boton>}
          </div>
          <div className={estilos.contenido}>{b.contenido}</div>
        </section>)}
      </ReactGridLayout>}
    </div>
  </div>;
}
