import { useEffect, useId, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import { Boton, BotonIcono, Icono, Insignia } from "../ui";
import type { Tono } from "../ui";
import { useEntrega } from "./EntregaProyecto";
import estilos from "./RielFases.module.css";

interface Fase { id: string; display?: string; required?: boolean; planned?: boolean }
interface Vista { status: string; phases?: Fase[] }
interface Ficha { mode?: string }

const TONO: Record<string, Tono> = { present: "ok", reused: "ok", waiting: "atencion", failed: "error", blocked: "atencion", unsupported: "atencion", in_progress: "info" };
// Una fase está resuelta si está hecha, o si es opcional y se decidió omitirla a propósito.
// Las fases centrales (obligatorias) no se resuelven omitiéndolas.
const resuelta = (fase: Fase) => fase.display === "present" || fase.display === "reused" ||
  ((fase.display === "skipped" || fase.display === "deferred") && fase.required === false);

const ESPERA_FASES = 5000;
// La preferencia es por proyecto. La clave global anterior se migra una vez: si decía «plegado»,
// pasa al primer proyecto que se abre y se borra, así no oculta el recorrido de todos los demás.
const CLAVE_ANTIGUA = "active-stack.recorrido";
const clavePlegado = (id: string) => `${CLAVE_ANTIGUA}.${id}`;
function leerPlegado(id: string): boolean {
  try {
    const propio = localStorage.getItem(clavePlegado(id));
    if (propio !== null) return propio === "plegado";
    const antiguo = localStorage.getItem(CLAVE_ANTIGUA);
    if (antiguo === null) return false;
    localStorage.removeItem(CLAVE_ANTIGUA);
    if (antiguo === "plegado") localStorage.setItem(clavePlegado(id), "plegado");
    return antiguo === "plegado";
  } catch { return false; }
}

/**
 * Recorrido del proyecto, englobado en un solo bloque. Mientras la fundación se arma, muestra
 * cada fase con lo que hace; al terminarla se compacta en «Fundación completada» y deja a la vista
 * cómo sigue el desarrollo: ODD o SDD por trabajo, con los pasos de OPSX.
 * Solo aparece si el proyecto usa Fundación.
 */
export function RielFases({ projectId, enviar = fetch, lugarPlegado }: { projectId: string; enviar?: typeof fetch; lugarPlegado?: HTMLElement | null }) {
  const { t } = useIdioma();
  const idDetalle = useId();
  const [vista, guardar] = useState<Vista | null>(null);
  const [fichas, guardarFichas] = useState<Ficha[]>();
  const [abierto, setAbierto] = useState(false);
  const [esperando, setEsperando] = useState(false);
  const [plegado, setPlegado] = useState(() => leerPlegado(projectId));
  const botonOcultar = useRef<HTMLButtonElement>(null);
  const botonMostrar = useRef<HTMLButtonElement>(null);
  const moverFoco = useRef(false);
  const plegar = (valor: boolean) => {
    moverFoco.current = true;
    setPlegado(valor);
    try { localStorage.setItem(clavePlegado(projectId), valor ? "plegado" : "abierto"); } catch { /* sin almacenamiento: vale hasta salir */ }
  };
  // Al cambiar de proyecto se lee la preferencia de ese proyecto.
  useEffect(() => { setPlegado(leerPlegado(projectId)); }, [projectId]);
  // El botón que se activó desaparece: el foco pasa a su contraparte para no perderlo.
  useEffect(() => {
    if (!moverFoco.current) return;
    moverFoco.current = false;
    (plegado ? botonMostrar : botonOcultar).current?.focus();
  }, [plegado]);

  useEffect(() => {
    const control = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    guardar(null);
    // El agente avanza las fases mientras la persona mira el chat: se vuelve a consultar.
    const consultar = async () => {
      try {
        const r = await fetchAPI(`/api/v1/projects/${encodeURIComponent(projectId)}/foundation`, { signal: control.signal }, enviar);
        if (!r.ok) throw Error("foundation unavailable");
        const cuerpo = await r.json() as Vista;
        if (!control.signal.aborted) guardar(cuerpo);
      } catch { /* un fallo suelto no borra el último estado leído */ }
      if (!control.signal.aborted) timer = setTimeout(() => void consultar(), ESPERA_FASES);
    };
    void consultar();
    return () => { control.abort(); clearTimeout(timer); };
  }, [projectId, enviar]);

  const todas = vista?.status === "available" ? vista.phases ?? [] : [];
  // El plan es a medida: las opcionales que el plan deja afuera no cuentan ni bloquean el cierre.
  const fases = todas.filter(f => f.planned !== false).map(f => f.display === "in_progress" && esperando ? { ...f, display: "waiting" } : f);
  const hayCurso = todas.some(f => f.display === "in_progress");
  const fuera = todas.length - fases.length;
  const completa = fases.length > 0 && fases.every(resuelta);

  // Mientras una fase está en curso, se mira si algún chat del proyecto espera una respuesta de la persona.
  useEffect(() => {
    if (!hayCurso) { setEsperando(false); return; }
    const control = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    const mirar = async () => {
      try {
        const r = await fetchAPI(`/api/v1/sessions?${new URLSearchParams({ projectId })}`, { signal: control.signal }, enviar);
        if (r.ok) {
          const cuerpo = await r.json() as { chatSessions?: { running?: boolean; activity?: string }[] };
          if (!control.signal.aborted) setEsperando(Boolean(cuerpo.chatSessions?.some(c => c.running && c.activity === "blocked")));
        }
      } catch { /* sin sesiones legibles: la fase sigue «En curso» */ }
      if (!control.signal.aborted) timer = setTimeout(() => void mirar(), 4000);
    };
    void mirar();
    return () => { control.abort(); clearTimeout(timer); };
  }, [hayCurso, projectId, enviar]);

  // Con la fundación completa se cuentan los trabajos por modo, si el proyecto los tiene en su roadmap.
  useEffect(() => {
    if (!completa) return;
    const control = new AbortController();
    void (async () => {
      try {
        const r = await fetchAPI(`/api/v1/projects/work?${new URLSearchParams({ id: projectId })}`, { signal: control.signal }, enviar);
        if (!r.ok) return;
        const cuerpo = await r.json() as { identity?: { fichas?: Ficha[] } };
        if (!control.signal.aborted) guardarFichas(cuerpo.identity?.fichas);
      } catch { /* sin roadmap legible: se explica cómo se elige el modo */ }
    })();
    return () => control.abort();
  }, [completa, projectId, enviar]);

  const entrega = useEntrega(projectId, completa, enviar);
  if (!fases.length) return null;
  const hechas = fases.filter(resuelta).length;
  const actual = fases.findIndex(f => f.display === "in_progress" || f.display === "waiting");
  const odd = fichas?.filter(f => f.mode === "ODD").length ?? 0;
  const sdd = fichas?.filter(f => f.mode === "SDD").length ?? 0;
  const sinModo = (fichas?.length ?? 0) - odd - sdd;

  const lista = <ol className={estilos.fases}>
    {fases.map((fase, i) => {
      const clave = `fundacion.phases.${fase.id}`;
      const estado = `fundacion.display.${fase.display ?? "unknown"}`;
      const descripcion = `riel.desc.${fase.id}`;
      return <li key={fase.id} data-estado={fase.display ?? "unknown"} aria-current={i === actual ? "step" : undefined}>
        <span className={estilos.marca} aria-hidden="true">{resuelta(fase) ? <Icono nombre="correcto" /> : i + 1}</span>
        <div className={estilos.contenido}>
          <a href={`#/proyectos/${encodeURIComponent(projectId)}/fundacion`}>{esClaveTexto(clave) ? t(clave) : fase.id}</a>
          {esClaveTexto(descripcion) && <p>{t(descripcion)}</p>}
          {fase.required === false && !resuelta(fase) && <p className={estilos.opcional}>{t("riel.opcional")}</p>}
          <Insignia tono={TONO[fase.display ?? ""] ?? "neutro"}>{esClaveTexto(estado) ? t(estado) : t("fundacion.states.unknown")}</Insignia>
        </div>
      </li>;
    })}
  </ol>;

  // Plegado no ocupa una columna: deja un botón con el avance en la cabecera de la pantalla y el
  // contenido usa todo el ancho. Sin lugar en la cabecera (pruebas, otra pantalla) queda en su sitio.
  if (plegado) {
    const boton = <nav aria-label={t("riel.titulo")} className={estilos.plegado}>
      <Boton ref={botonMostrar} variante="secundario" tamano="sm" aria-expanded={false}
        icono={<Icono nombre="expandirBarra" />} onClick={() => plegar(false)}>
        {t("riel.mostrar", String(hechas), String(fases.length))}
      </Boton>
    </nav>;
    return lugarPlegado ? createPortal(boton, lugarPlegado) : boton;
  }

  return <nav aria-label={t("riel.titulo")} className={estilos.riel}>
    <div className={estilos.cabecera}>
      <h2 className={estilos.titulo}>{t("riel.titulo")}</h2>
      <BotonIcono ref={botonOcultar} icono="contraerBarra" etiqueta={t("riel.ocultar")} aria-expanded={true} onClick={() => plegar(true)} />
    </div>
    {completa ? <>
      <div className={estilos.completada} role="status">
        <Icono nombre="correcto" clase={estilos.iconoOk} />
        <div>
          <strong>{t("riel.completada")}</strong>
          <p>{t("riel.completadaDetalle", String(hechas))}</p>
        </div>
      </div>
      <Boton variante="enlace" tamano="sm" className={estilos.ver} aria-expanded={abierto} aria-controls={idDetalle} onClick={() => setAbierto(v => !v)}>
        {t(abierto ? "riel.ocultarFases" : "riel.verFases")}
      </Boton>
      <div id={idDetalle} hidden={!abierto}>{lista}</div>
      <section className={estilos.desarrollo} aria-labelledby={`${idDetalle}-d`}>
        <h3 id={`${idDetalle}-d`}>{t("riel.desarrollo")}</h3>
        <p>{t("riel.desarrolloTexto")}</p>
        <ul className={estilos.modos}>
          <li><strong>ODD</strong>{fichas ? <span>{t("riel.trabajos", String(odd))}</span> : null}</li>
          <li><strong>SDD</strong>{fichas ? <span>{t("riel.trabajos", String(sdd))}</span> : null}</li>
          {fichas && sinModo > 0 && <li><strong>{t("riel.sinModo")}</strong><span>{t("riel.trabajos", String(sinModo))}</span></li>}
        </ul>
        {entrega?.openspec === "available" && entrega.changes.length > 0 && <p>{t("riel.opsxCambios", String(entrega.changes.length))}</p>}
        <a href={`#/proyectos/${encodeURIComponent(projectId)}/trabajo`}>{t("riel.verTrabajo")}</a>
      </section>
    </> : <>
      <p className={estilos.resumen}>{t("riel.resumen", String(hechas), String(fases.length))}</p>
      {lista}
      {fuera > 0 && <p className={estilos.opcional}>{t("riel.fueraDelPlan", String(fuera))}</p>}
    </>}
  </nav>;
}
