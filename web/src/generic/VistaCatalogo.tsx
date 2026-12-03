import type { ComponentType } from "react";
import { useIdioma } from "../i18n/idioma";
import type { EntradaCatalogo } from "./catalogo";
import estilos from "./VistaCatalogo.module.css";

export type RanuraCatalogo = "tarjeta" | "fila";

interface PropsVista {
  entrada: EntradaCatalogo;
  ranura: RanuraCatalogo;
}

export type RegistroCatalogo = Readonly<Record<string, Partial<Record<RanuraCatalogo, ComponentType<PropsVista>>>>>;

// Las vistas específicas se registran acá según su ID de catálogo y ranura.
export const registroCatalogo: RegistroCatalogo = Object.freeze(Object.create(null));

export function idsDeVistasObsoletas(registro: RegistroCatalogo, ids: ReadonlySet<string>) {
  return Object.keys(registro).filter(id => !ids.has(id));
}

const etiquetasTipo = new Map([
  ["skill", "Skill"], ["config", "Config"], ["external", "External"], ["command", "Command"],
  ["hooks", "Hooks"], ["proxyreg", "Proxy"], ["autosync", "Autosync"], ["starter", "Starter"],
]);

export function etiquetaTipo(tipo: string): string {
  return etiquetasTipo.get(tipo) ?? tipo;
}

function VistaGenerica({ entrada, ranura }: PropsVista) {
  const { idioma, t } = useIdioma();
  const nombre = entrada.name || entrada.id;
  const descripcion = entrada.description[idioma] || entrada.description.en || entrada.description.es;
  const agentes = entrada.grupo === "arnes"
    ? entrada.allAgents ? t("catalogo.todosAgentes") : entrada.agents.join(" · ")
    : "";
  return (
    <article className={estilos[ranura]}>
      <header className={estilos.encabezado}>
        <span className={estilos.iniciales} data-tipo={entrada.type} aria-hidden="true">{entrada.id.slice(0, 2).toUpperCase()}</span>
        <div>
          <h2>{nombre}</h2>
          {agentes && <small className={estilos.agentes}>{agentes}</small>}
        </div>
      </header>
      <span className={estilos.tipo}>{etiquetaTipo(entrada.type)}</span>
      {descripcion && <p>{descripcion}</p>}
    </article>
  );
}

export function VistaCatalogo({ registro = registroCatalogo, ...props }: PropsVista & { registro?: RegistroCatalogo }) {
  const { entrada, ranura } = props;
  const Especializada = Object.hasOwn(registro, entrada.id) ? registro[entrada.id]?.[ranura] : undefined;
  return Especializada ? <Especializada {...props} /> : <VistaGenerica {...props} />;
}
