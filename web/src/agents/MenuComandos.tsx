import { useEffect } from "react";
import { useIdioma } from "../i18n/idioma";
import type { ComandoChat } from "./chatApi";
import estilos from "./MenuComandos.module.css";

/** Comandos que el agente informó, filtrados por lo que se escribe tras «/». Los de Active Stack van aparte. */
export function comandosFiltrados(comandos: ComandoChat[], texto: string): ComandoChat[] {
  const signo = texto[0];
  if ((signo !== "/" && signo !== "$") || /\s/.test(texto)) return [];
  const consulta = texto.slice(1).toLowerCase();
  // «/» muestra todo; «$» solo lo que el agente llama así (las skills de Codex).
  return comandos.filter(c => (signo === "/" || c.trigger === "$") && c.name.toLowerCase().includes(consulta));
}

export function MenuComandos({lista, activo, alElegir, id}: {
  lista: ComandoChat[];
  activo: number;
  alElegir: (comando: ComandoChat) => void;
  id: string;
}) {
  const { t } = useIdioma();
  // La lista tiene su propio desplazamiento: la opción marcada con las flechas se trae a la vista.
  useEffect(() => { document.getElementById(`${id}-${activo}`)?.scrollIntoView?.({block: "nearest"}); }, [id, activo, lista.length]);
  if (!lista.length) return null;
  const grupos = [
    {titulo: t("comandos.stack"), items: lista.filter(c => c.stack)},
    {titulo: t("comandos.otros"), items: lista.filter(c => !c.stack)},
  ].filter(g => g.items.length > 0);
  return <div id={id} role="listbox" aria-label={t("comandos.titulo")} className={estilos.menu}>
    {grupos.map(grupo => <div key={grupo.titulo} role="group" aria-label={grupo.titulo}>
      <p className={estilos.grupo}>{grupo.titulo}</p>
      {grupo.items.map(c => {
        const indice = lista.indexOf(c);
        return <div key={`${c.trigger ?? "/"}${c.name}`} id={`${id}-${indice}`} role="option" aria-selected={indice === activo}
          className={estilos.opcion} onMouseDown={e => { e.preventDefault(); alElegir(c); }}>
          <span className={estilos.nombre}>{c.trigger ?? "/"}{c.name}{c.hint && <span className={estilos.pista}> {c.hint}</span>}</span>
          {c.description && <span className={estilos.descripcion}>{c.description}</span>}
          <span className={estilos.tipo}>{t(c.kind === "skill" ? "comandos.skill" : "comandos.comando")}</span>
        </div>;
      })}
    </div>)}
  </div>;
}
