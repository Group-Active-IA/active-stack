import { useEffect, useMemo, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { rutaProyecto } from "../shell/rutas";
import { IdentidadProyecto } from "./IdentidadProyecto";
import type { Proyecto } from "./proyectosApi";
import type { SesionTerminal, TamanoTerminal } from "./terminalApi";
import { medirTerminal, TerminalMedicion } from "./TerminalViewport";
import estilos from "./FundacionProyecto.module.css";

interface Fase {
  id: string;
  required: boolean;
  skill: string;
  purpose: string;
  requirements: string;
  variants: string[];
  action: string | null;
  status: string;
}
interface Cliente { id: string; name: string; launchable: boolean }
interface Fundacion {
  status: string;
  step?: string;
  version?: number;
  phases: Fase[];
  agents: Cliente[];
}
interface Pedido {
  command: string;
  launchable: boolean;
  session?: SesionTerminal;
}

const textoFundacion = {
  es: {
    fases: "Fases", fase: "Fase", agente: "Agente", pedir: "Pedir fase", revision: "Revisar pedido",
    descripcion: "El agente abrirá la fase y solicitará las decisiones que correspondan.",
    tituloPedido: "Pedido al agente", terminal: "Abrir terminal", volver: "Volver",
    loading: "Cargando fundación", error: "No se pudo cargar la fundación o comenzar el pedido.", retry: "Reintentar",
    missing: "El proyecto todavía no tiene un estado de fundación disponible.",
    unsupported: "La versión del estado no está soportada.",
    nonStandalone: "El roadmap se coordina dentro de la fundación y no tiene un pedido individual.",
    copyOnly: "Este agente no tiene una terminal compatible disponible. Usá el pedido en el agente oficial.",
    phases: {
      discovery: "Discovery", kb: "Base de conocimiento", "visual-design": "Diseño visual",
      roadmap: "Roadmap", "task-management": "Seguimiento de tareas", "team-mode": "Modo de equipo",
      "memory-policy": "Política de memoria", "find-skill": "Búsqueda de skills", registry: "Registro de skills",
      agents: "Instrucciones de agentes",
    },
    states: {
      done: "Completada", reused: "Reutilizada", in_progress: "En curso", pending: "Pendiente",
      skipped: "Omitida", deferred: "Diferida", failed: "Con error", recorded: "Registrada",
      unrecorded: "Sin registrar", unknown: "Estado desconocido",
    },
  },
  en: {
    fases: "Phases", fase: "Phase", agente: "Agent", pedir: "Request a phase", revision: "Review request",
    descripcion: "The agent will open the phase and ask for the relevant decisions.",
    tituloPedido: "Agent request", terminal: "Open terminal", volver: "Back",
    loading: "Loading foundation", error: "Could not load the foundation or open the request.", retry: "Try again",
    missing: "This project has no available foundation state yet.",
    unsupported: "The foundation state version is unsupported.",
    nonStandalone: "The roadmap is coordinated as part of foundation and has no standalone request.",
    copyOnly: "This agent has no compatible terminal available. Use the request in the official agent.",
    phases: {
      discovery: "Discovery", kb: "Knowledge base", "visual-design": "Visual design",
      roadmap: "Roadmap", "task-management": "Task tracking", "team-mode": "Team mode",
      "memory-policy": "Memory policy", "find-skill": "Find skills", registry: "Skill registry",
      agents: "Agent instructions",
    },
    states: {
      done: "Completed", reused: "Reused", in_progress: "In progress", pending: "Pending",
      skipped: "Skipped", deferred: "Deferred", failed: "Failed", recorded: "Recorded",
      unrecorded: "Unrecorded", unknown: "Unknown status",
    },
  },
} as const;

export function FundacionProyecto({ proyecto, enviar = fetch }: { proyecto: Proyecto; enviar?: typeof fetch }) {
  const { idioma } = useIdioma();
  const t = textoFundacion[idioma];
  const project = proyecto.id;
  const ruta = `/api/v1/projects/${encodeURIComponent(project)}/foundation`;
  const api = useMemo(() => ({
    leer: async (signal: AbortSignal) => {
      const response = await fetchAPI(ruta, { signal }, enviar);
      if (!response.ok) throw Error("foundation unavailable");
      return await response.json() as Fundacion;
    },
    pedir: async (phase: string, agent: string, confirmed: boolean, size?: TamanoTerminal) => {
      const response = await fetchAPI(ruta, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phase, agent, confirmed, ...size }),
      }, enviar);
      if (!response.ok) throw Error("phase request unavailable");
      return await response.json() as Pedido;
    },
  }), [ruta, enviar]);

  const [datos, guardar] = useState<Fundacion | null>(null);
  const [fase, guardarFase] = useState("");
  const [agente, guardarAgente] = useState("");
  const [pedido, guardarPedido] = useState<Pedido | null>(null);
  const [ocupado, guardarOcupado] = useState(false);
  const [error, guardarError] = useState(false);
  const [intento, reintentar] = useState(0);
  const modal = useRef<HTMLDialogElement>(null);
  const medida = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const control = new AbortController();
    void api.leer(control.signal).then(
      vista => {
        if (control.signal.aborted) return;
        guardar(vista);
        guardarFase(vista.phases.find(p => p.id === vista.step && p.action)?.id ?? vista.phases.find(p => p.action)?.id ?? "");
        guardarAgente(vista.agents.find(a => a.launchable)?.id ?? vista.agents[0]?.id ?? "");
      },
      () => { if (!control.signal.aborted) guardarError(true); },
    );
    return () => control.abort();
  }, [api, ruta, intento]);

  async function pedir(confirmado: boolean) {
    if (ocupado || !fase || !agente) return;
    guardarOcupado(true);
    guardarError(false);
    try {
      const size = confirmado ? await medirTerminal(medida.current) : undefined;
      const resultado = await api.pedir(fase, agente, confirmado, size);
      if (confirmado && resultado.session) {
        sessionStorage.setItem(`active-stack.terminal-selection.${project}`, resultado.session.id);
        modal.current?.close();
        window.location.hash = "#/" + rutaProyecto(project, "sesiones");
      } else {
        guardarPedido(resultado);
        if (!modal.current?.open) modal.current?.showModal();
      }
    } catch {
      modal.current?.close();
      guardarError(true);
    } finally {
      guardarOcupado(false);
    }
  }

  const nombre = (id: string) => (t.phases as Record<string, string>)[id] ?? id;
  const estado = (status: string) => (t.states as Record<string, string>)[status] ?? t.states.unknown;

  if (!datos) return error ? <><Aviso tono="error">{t.error}</Aviso><Boton onClick={() => {
    guardarError(false);
    reintentar(intento + 1);
  }}>{t.retry}</Boton></> : <EstadoCarga etiqueta={t.loading}/>;

  return <div className={estilos.marco}>
    {pedido?.launchable && <TerminalMedicion nodo={medida} />}
    <div className={estilos.fundacion}>
    <section className={estilos.panel}>
      <h2>{t.fases}</h2>
      {datos.status === "unsupported" && <Aviso tono="atencion">{t.unsupported}</Aviso>}
      {datos.status === "unavailable" && <Aviso tono="info">{t.missing}</Aviso>}
      <dl className={estilos.fases}>
        {datos.phases.map(item => <div key={item.id}>
          <dt>{nombre(item.id)}</dt><dd>{estado(item.status)}</dd>
        </div>)}
      </dl>
    </section>
    <section className={estilos.panel}>
      <h2>{t.pedir}</h2>
      <Campo como="select" etiqueta={t.fase} value={fase} onChange={event => guardarFase(event.target.value)} disabled={ocupado}>
        {datos.phases.filter(item => item.action).map(item => <option key={item.id} value={item.id}>{nombre(item.id)}</option>)}
      </Campo>
      <Campo como="select" etiqueta={t.agente} value={agente} onChange={event => guardarAgente(event.target.value)} disabled={ocupado}>
        {datos.agents.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </Campo>
      <p>{t.descripcion}</p>
      <p className={estilos.secundario}>{t.nonStandalone}</p>
      {error && <Aviso tono="error">{t.error}</Aviso>}
      <Boton variante="primario" disabled={!fase || !agente} enCurso={ocupado} onClick={() => void pedir(false)}>{t.revision}</Boton>
    </section>
    <dialog ref={modal} className={estilos.dialogo} aria-labelledby="fundacion-pedido" onCancel={event => {
      if (ocupado) event.preventDefault();
    }}>
      <h2 id="fundacion-pedido">{t.tituloPedido}</h2>
      <IdentidadProyecto proyecto={proyecto} />
      <p>{nombre(fase)}</p>
      <p className={estilos.comando}><code>{pedido?.command}</code></p>
      {pedido && !pedido.launchable && <p>{t.copyOnly}</p>}
      <div className={estilos.acciones}>
        <Boton onClick={() => modal.current?.close()} disabled={ocupado}>{t.volver}</Boton>
        {pedido?.launchable && <Boton variante="primario" enCurso={ocupado} onClick={() => void pedir(true)}>{t.terminal}</Boton>}
      </div>
    </dialog>
    </div>
  </div>;
}
