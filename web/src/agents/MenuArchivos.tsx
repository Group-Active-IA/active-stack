import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Icono } from "../ui/Icono";
import { listarArchivos, type EntradaProyecto } from "./archivosApi";
import estilos from "./MenuArchivos.module.css";

export interface TokenArchivo {inicio: number; fin: number; consulta: string}

/**
 * La mención `@ruta` junto al cursor. Solo cuenta si la «@» abre una palabra (no en `ana@correo.com`).
 * `@"ruta con espacios"` admite espacios hasta la comilla de cierre.
 */
export function tokenArchivo(texto: string, cursor: number): TokenArchivo | undefined {
  const pos = Math.max(0, Math.min(cursor, texto.length));
  // Mención entre comillas: la «@"» más cercana a la izquierda, sin otra comilla ni salto de línea en medio.
  const comilla = texto.lastIndexOf('@"', Math.max(0, pos - 1));
  if (comilla >= 0 && comilla + 2 <= pos && (comilla === 0 || /\s/.test(texto[comilla - 1]!))) {
    const abierta = texto.slice(comilla + 2, pos);
    if (!/["\n]/.test(abierta)) {
      const cierre = texto.indexOf('"', pos);
      const salto = texto.indexOf("\n", pos);
      const limite = salto >= 0 && (cierre < 0 || salto < cierre) ? -1 : cierre;
      return {inicio: comilla, fin: limite >= 0 ? limite + 1 : pos, consulta: abierta};
    }
  }
  let inicio = pos;
  while (inicio > 0 && !/\s/.test(texto[inicio - 1]!)) inicio--;
  if (texto[inicio] !== "@" || inicio === pos || texto[inicio + 1] === '"') return undefined;
  let fin = pos;
  while (fin < texto.length && !/\s/.test(texto[fin]!)) fin++;
  return {inicio, fin, consulta: texto.slice(inicio + 1, pos)};
}

/** La ruta como Claude Code la entiende: `@ruta`, o `@"ruta con espacios"`. */
export function mencionArchivo(ruta: string): string {
  return /\s/.test(ruta) ? `@"${ruta}"` : `@${ruta}`;
}

/**
 * El mensaje con la mención elegida en lugar del `@token` junto al cursor. Un archivo cierra la mención con un
 * espacio; una carpeta deja `@carpeta/` abierta, con el cursor al final, para seguir hacia adentro.
 */
export function insertarArchivo(texto: string, cursor: number, ruta: string, carpeta = false): {texto: string; cursor: number} {
  const token = tokenArchivo(texto, cursor);
  const inicio = token?.inicio ?? Math.max(0, Math.min(cursor, texto.length));
  const fin = token?.fin ?? inicio;
  const despues = texto.slice(fin);
  if (carpeta) {
    const mencion = mencionArchivo(ruta.replace(/\/?$/, "/"));
    // Con comillas, el cursor queda antes de la de cierre.
    const antes = texto.slice(0, inicio) + mencion;
    return {texto: antes + despues, cursor: antes.length - (mencion.endsWith('"') ? 1 : 0)};
  }
  const antes = texto.slice(0, inicio) + mencionArchivo(ruta);
  const resto = despues.startsWith(" ") ? despues : " " + despues;
  return {texto: antes + resto, cursor: antes.length + 1};
}

const ESPERA_MS = 150;

/**
 * Los archivos que sugiere el `@token` junto al cursor. Espera un instante entre teclas y cancela el pedido
 * anterior; si falla o no hay token, la lista queda vacía. `cerrado` es el Escape de la persona.
 */
export function useArchivos(projectId: string, id: string, texto: string, cursor: number, cerrado = false): EntradaProyecto[] {
  const consulta = tokenArchivo(texto, cursor)?.consulta;
  const [lista, setLista] = useState<{consulta: string; archivos: EntradaProyecto[]}>({consulta: "", archivos: []});
  useEffect(() => {
    if (consulta === undefined || cerrado) return;
    const control = new AbortController();
    const espera = setTimeout(() => {
      listarArchivos(projectId, id, consulta, control.signal)
        .then(r => { if (!control.signal.aborted) setLista({consulta, archivos: r.files}); })
        .catch(() => { if (!control.signal.aborted) setLista({consulta, archivos: []}); });
    }, ESPERA_MS);
    return () => { clearTimeout(espera); control.abort(); };
  }, [projectId, id, consulta, cerrado]);
  // Lo que quedó de otra consulta no se muestra: evita parpadeos con resultados viejos.
  return consulta === undefined || cerrado || lista.consulta !== consulta ? [] : lista.archivos;
}

export function MenuArchivos({lista, activo, alElegir, id}: {
  lista: EntradaProyecto[];
  activo: number;
  alElegir: (entrada: EntradaProyecto) => void;
  id: string;
}) {
  const { t } = useIdioma();
  useEffect(() => { document.getElementById(`${id}-${activo}`)?.scrollIntoView?.({block: "nearest"}); }, [id, activo, lista.length]);
  if (!lista.length) return null;
  return <div id={id} role="listbox" aria-label={t("archivos.titulo")} className={estilos.menu}>
    {lista.map((entrada, indice) => {
      const corte = entrada.path.lastIndexOf("/");
      return <div key={entrada.path} id={`${id}-${indice}`} role="option" aria-selected={indice === activo}
        className={estilos.opcion} onMouseDown={e => { e.preventDefault(); alElegir(entrada); }}>
        {entrada.dir && <Icono nombre="carpeta" clase={estilos.icono} />}
        <span className={estilos.nombre}>{entrada.path.slice(corte + 1)}{entrada.dir ? "/" : ""}</span>
        {corte >= 0 && <span className={estilos.carpeta}>{entrada.path.slice(0, corte)}</span>}
      </div>;
    })}
  </div>;
}
