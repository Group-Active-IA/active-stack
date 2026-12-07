import { useEffect, useId, useMemo, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import type { Proyecto } from "../screens/proyectosApi";
import { Icono } from "../ui/Icono";
import estilos from "./PaletaComandos.module.css";
import { RUTAS, rutaProyecto } from "./rutas";

type Grupo = "proyectos" | "proyecto" | "maquina";

interface Entrada { clave: string; texto: string; grupo: Grupo; destino: string; icono: Parameters<typeof Icono>[0]["nombre"] }

/** Ctrl+K (o Cmd+K): ir a cualquier pantalla escribiendo. Solo navega; no ejecuta acciones. */
export function PaletaComandos({ proyecto }: { proyecto: Proyecto | null }) {
  const { t } = useIdioma();
  const dialogo = useRef<HTMLDialogElement>(null);
  const campo = useRef<HTMLInputElement>(null);
  const idLista = useId();
  const [consulta, setConsulta] = useState("");
  const [activo, setActivo] = useState(0);

  useEffect(() => {
    function alTeclear(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setConsulta("");
        setActivo(0);
        if (!dialogo.current?.open) dialogo.current?.showModal();
        campo.current?.focus();
      }
    }
    window.addEventListener("keydown", alTeclear);
    return () => window.removeEventListener("keydown", alTeclear);
  }, []);

  const entradas = useMemo<Entrada[]>(() => {
    const lista: Entrada[] = [];
    for (const r of RUTAS) {
      if (r.grupo === "proyecto") {
        if (proyecto) lista.push({ clave: r.ruta, texto: t(r.texto), grupo: "proyecto", destino: rutaProyecto(proyecto.id, r.ruta), icono: r.icono });
      } else if (r.grupo === "maquina") {
        lista.push({ clave: r.ruta, texto: t(r.texto), grupo: "maquina", destino: r.ruta, icono: r.icono });
      } else if (r.grupo === "interfaz") {
        lista.push({ clave: r.ruta, texto: t(r.texto), grupo: "proyectos", destino: r.ruta, icono: r.icono });
      }
    }
    return lista;
  }, [proyecto, t]);

  const filtradas = useMemo(() => {
    const q = consulta.trim().toLowerCase();
    return q ? entradas.filter(e => e.texto.toLowerCase().includes(q)) : entradas;
  }, [entradas, consulta]);

  function ir(e: Entrada) {
    dialogo.current?.close();
    window.location.hash = "#/" + e.destino;
  }

  const seleccionada = Math.min(activo, Math.max(filtradas.length - 1, 0));
  return (
    <dialog ref={dialogo} className={estilos.dialogo} aria-label={t("paleta.titulo")}
      onClick={e => { if (e.target === dialogo.current) dialogo.current?.close(); }}>
      <input ref={campo} className={estilos.campo} role="combobox" aria-expanded="true" aria-controls={idLista}
        aria-activedescendant={filtradas[seleccionada] ? `${idLista}-${seleccionada}` : undefined}
        placeholder={t("paleta.placeholder")} aria-label={t("paleta.titulo")} value={consulta}
        onChange={e => { setConsulta(e.target.value); setActivo(0); }}
        onKeyDown={e => {
          if (e.key === "ArrowDown") { e.preventDefault(); setActivo(Math.min(seleccionada + 1, filtradas.length - 1)); }
          if (e.key === "ArrowUp") { e.preventDefault(); setActivo(Math.max(seleccionada - 1, 0)); }
          if (e.key === "Enter" && filtradas[seleccionada]) { e.preventDefault(); ir(filtradas[seleccionada]); }
        }} />
      <ul id={idLista} role="listbox" className={estilos.lista}>
        {filtradas.map((e, i) => (
          <li key={e.grupo + e.clave} id={`${idLista}-${i}`} role="option" aria-selected={i === seleccionada}
            className={estilos.opcion} onClick={() => ir(e)}>
            <Icono nombre={e.icono} clase={estilos.icono} />
            <span>{e.texto}</span>
            <span className={estilos.grupo}>{t(`paleta.grupo.${e.grupo}`)}</span>
          </li>
        ))}
        {filtradas.length === 0 && <li className={estilos.vacio}>{t("paleta.vacio")}</li>}
      </ul>
    </dialog>
  );
}
