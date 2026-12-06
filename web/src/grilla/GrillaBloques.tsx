import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { DockviewReact, type DockviewApi, type DockviewReadyEvent, type IDockviewPanelHeaderProps, type IDockviewPanelProps } from "dockview-react";
import "dockview-react/dist/styles/dockview.css";
import { useIdioma } from "../i18n/idioma";
import { BotonIcono } from "../ui";
import { MenuAcciones } from "./MenuAcciones";
import estilos from "./GrillaBloques.module.css";

export interface Bloque {
  id: string;
  titulo: string;
  contenido: ReactNode;
  /** Ancho inicial relativo, de 1 a 12. */
  ancho: number;
  // Un bloque ocultable se desmonta al ocultarlo: no usar en chat ni terminal.
  ocultable?: boolean;
  // Lo fuerza a la vista aunque esté oculto (p. ej. una decisión pendiente).
  siempreVisible?: boolean;
}

interface Contexto {
  contenido: Map<string, ReactNode>;
  ocultables: Set<string>;
  forzados: Set<string>;
  ocultar: (id: string) => void;
}
const Ctx = createContext<Contexto | null>(null);
function useCtx() {
  const c = useContext(Ctx);
  if (!c) throw new Error("GrillaBloques ausente");
  return c;
}

function Contenido({ api }: IDockviewPanelProps) {
  const { contenido } = useCtx();
  return <div className={estilos.contenido}>{contenido.get(api.id)}</div>;
}

function Pestana({ api, containerApi }: IDockviewPanelHeaderProps) {
  const { t } = useIdioma();
  const { ocultables, forzados, ocultar } = useCtx();
  const titulo = api.title ?? api.id;
  const [maximizado, setMaximizado] = useState(api.group.api.isMaximized());
  useEffect(() => {
    setMaximizado(api.group.api.isMaximized());
    const d = containerApi.onDidMaximizedGroupChange(() => setMaximizado(api.group.api.isMaximized()));
    return () => d.dispose();
  }, [api, containerApi]);

  return <div className={estilos.pestana}>
    <span className={estilos.titulo}>{titulo}</span>
    <span className={estilos.acciones} onPointerDown={e => e.stopPropagation()}>
      <BotonIcono icono={maximizado ? "restaurar" : "maximizar"} etiqueta={maximizado ? t("grilla.restaurar") : t("grilla.maximizar")}
        aria-pressed={maximizado}
        onClick={() => { if (maximizado) api.group.api.exitMaximized(); else api.group.api.maximize(); }} />
      {ocultables.has(api.id) && !forzados.has(api.id) &&
        <BotonIcono icono="cerrar" etiqueta={t("grilla.ocultar", titulo)} onClick={() => ocultar(api.id)} />}
    </span>
  </div>;
}

const COMPONENTES = { bloque: Contenido };
const PESTANAS = { bloque: Pestana };

function idsDe(json: unknown): string[] | null {
  const paneles = (json as { panels?: Record<string, unknown> } | null)?.panels;
  return paneles && typeof paneles === "object" ? Object.keys(paneles) : null;
}

// Espacio de bloques acoplables, como en un editor profesional: los bloques
// siempre ocupan todo el espacio (al ocultar uno, los vecinos lo toman), se
// mueven arrastrando su barra de título, se maximizan y la disposición se
// guarda por `clave`.
export function GrillaBloques({ clave, bloques }: { clave: string; bloques: Bloque[] }) {
  const { t } = useIdioma();
  const api = useRef<DockviewApi>(null);
  const [presentes, setPresentes] = useState<string[]>([]);
  const ultimos = useRef(bloques);
  ultimos.current = bloques;

  const ctx: Contexto = {
    contenido: new Map(bloques.map(b => [b.id, b.contenido])),
    ocultables: new Set(bloques.filter(b => b.ocultable).map(b => b.id)),
    forzados: new Set(bloques.filter(b => b.siempreVisible).map(b => b.id)),
    ocultar: id => api.current?.getPanel(id)?.api.close(),
  };

  function agregar(a: DockviewApi, b: Bloque, despuesDe?: string) {
    a.addPanel({
      id: b.id, component: "bloque", tabComponent: "bloque", title: b.titulo,
      position: despuesDe ? { referencePanel: despuesDe, direction: "right" } : undefined,
      initialWidth: a.width ? Math.round(a.width * b.ancho / 12) : undefined,
    });
  }
  function disenoInicial(a: DockviewApi) {
    a.clear();
    let previo: string | undefined;
    for (const b of ultimos.current) { agregar(a, b, previo); previo = b.id; }
  }
  function restaurarGuardado(a: DockviewApi) {
    try {
      const crudo = localStorage.getItem(clave);
      if (!crudo) return false;
      const json = JSON.parse(crudo) as unknown;
      const ids = idsDe(json);
      const conocidos = ultimos.current.map(b => b.id);
      const obligatorios = ultimos.current.filter(b => !b.ocultable).map(b => b.id);
      if (!ids || !ids.every(id => conocidos.includes(id)) || !obligatorios.every(id => ids.includes(id))) return false;
      a.fromJSON(json as Parameters<DockviewApi["fromJSON"]>[0]);
      // Maximizado es un estado de la visita, no de la disposición: se abre siempre restaurado.
      for (const g of a.groups) if (g.api.isMaximized()) g.api.exitMaximized();
      return true;
    } catch { return false; }
  }

  function alIniciar(e: DockviewReadyEvent) {
    api.current = e.api;
    if (!restaurarGuardado(e.api)) disenoInicial(e.api);
    const sincronizar = () => setPresentes(e.api.panels.map(p => p.id));
    sincronizar();
    e.api.onDidAddPanel(sincronizar);
    e.api.onDidRemovePanel(sincronizar);
    e.api.onDidLayoutChange(() => {
      try { localStorage.setItem(clave, JSON.stringify(e.api.toJSON())); } catch { /* sin almacenamiento */ }
    });
  }

  // Un bloque forzado reaparece aunque se hubiera ocultado.
  useEffect(() => {
    const a = api.current;
    if (!a) return;
    for (const b of bloques) if (b.siempreVisible && !a.getPanel(b.id)) agregar(a, b, a.panels.at(-1)?.id);
  });
  // El idioma puede cambiar el título.
  useEffect(() => {
    for (const b of bloques) api.current?.getPanel(b.id)?.api.setTitle(b.titulo);
  }, [bloques]);

  const ocultos = bloques.filter(b => !presentes.includes(b.id));
  const acciones = [
    ...ocultos.map(b => ({ id: b.id, texto: t("grilla.mostrar", b.titulo), alElegir: () => { if (api.current) agregar(api.current, b, api.current.panels.at(-1)?.id); } })),
    { id: "restablecer", texto: t("grilla.restablecer"), alElegir: () => { if (api.current) disenoInicial(api.current); } },
  ];

  return <Ctx.Provider value={ctx}>
    <div className={estilos.grilla}>
      <div className={estilos.barra}>
        <MenuAcciones etiqueta={t("grilla.menu")} acciones={acciones} />
      </div>
      <div className={estilos.espacio}>
        <DockviewReact className={`dockview-theme-light ${estilos.tema}`} components={COMPONENTES} tabComponents={PESTANAS}
          disableFloatingGroups onReady={alIniciar} />
      </div>
    </div>
  </Ctx.Provider>;
}
