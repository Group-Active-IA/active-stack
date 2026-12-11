import { useEffect } from "react";
import { useIdioma } from "../i18n/idioma";
import type { ComandoChat } from "./chatApi";
import estilos from "./MenuComandos.module.css";

/** El `$token` que se escribe junto al cursor, en cualquier posición del mensaje (las skills de Codex). */
export function tokenSkill(texto: string, cursor: number): {inicio: number; fin: number; consulta: string} | undefined {
  const pos = Math.max(0, Math.min(cursor, texto.length));
  let inicio = pos;
  while (inicio > 0 && !/\s/.test(texto[inicio - 1]!)) inicio--;
  if (texto[inicio] !== "$" || inicio === pos) return undefined;
  let fin = pos;
  while (fin < texto.length && !/\s/.test(texto[fin]!)) fin++;
  return {inicio, fin, consulta: texto.slice(inicio + 1, pos).toLowerCase()};
}

/**
 * Comandos que el agente informó. «/» solo cuenta al comienzo del mensaje y sin espacios; «$» (las skills
 * de Codex) también en medio del texto, si el cursor está sobre un `$token`. Los de Active Stack van aparte.
 */
export function comandosFiltrados(comandos: ComandoChat[], texto: string, cursor: number = texto.length): ComandoChat[] {
  if (texto[0] === "/" && !/\s/.test(texto)) {
    const consulta = texto.slice(1).toLowerCase();
    return comandos.filter(c => c.name.toLowerCase().includes(consulta));
  }
  const token = tokenSkill(texto, cursor);
  if (!token) return [];
  return comandos.filter(c => c.trigger === "$" && c.name.toLowerCase().includes(token.consulta));
}

/** El mensaje con el comando elegido: «/» reemplaza todo el texto; «$» solo el token junto al cursor. */
export function insertarComando(texto: string, cursor: number, c: ComandoChat): {texto: string; cursor: number} {
  const signo = c.trigger ?? "/";
  const token = signo === "$" ? tokenSkill(texto, cursor) : undefined;
  if (!token) { const nuevo = `${signo}${c.name} `; return {texto: nuevo, cursor: nuevo.length}; }
  const antes = texto.slice(0, token.inicio) + `$${c.name}`;
  const despues = texto.slice(token.fin);
  const resto = despues.startsWith(" ") ? despues : " " + despues;
  return {texto: antes + resto, cursor: antes.length + 1};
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
