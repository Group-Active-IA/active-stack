import { useEffect, useState } from "react";
import { rutaProyecto } from "../shell/rutas";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Campo } from "../ui";
import { RegistroProyectos } from "./RegistroProyectos";
import { consultarPreferencias, guardarObjetivo, type PreferenciasGUI } from "./preferenciasGUI";
import styles from "./IntencionGUI.module.css";

const textos = {
  es: {
    objetivo: "Objetivo", problema: "Describí el problema",
    opciones: "Opciones avanzadas", agente: "Agente",
    ejemplo: "Elegir un ejemplo", sinEjemplo: "Sin ejemplo",
    elegirAgente: "Agente predeterminado", sinModelo: "El ajuste de modelo por fase no está disponible para este agente.",
    config: "Modelos por fase", sinAgentes: "No se detectó un agente disponible. Podés preparar la carpeta y abrir una sesión más tarde.",
    error: "No se pudieron consultar los agentes.",
    sesiones: "Abrir Sesiones",
    objetivoSinGuardar: "El proyecto se creó. No se pudo guardar el objetivo. Podés copiarlo antes de abrir Sesiones.",
    ejemplos: [
      ["Revisar copias de seguridad", "Quiero revisar cómo gestionamos las copias de seguridad de un proyecto de ejemplo."],
      ["Preparar una primera versión", "Quiero preparar una primera versión de un registro ficticio de gastos personales."],
    ],
  },
  en: {
    objetivo: "Goal", problema: "Describe the problem",
    opciones: "Advanced options", agente: "Agent",
    ejemplo: "Choose an example", sinEjemplo: "No example",
    elegirAgente: "Default agent", sinModelo: "This agent does not support per-phase models in the interface.",
    config: "Models per phase", sinAgentes: "No available agent was detected. You can prepare the folder and start a session later.",
    error: "Agents could not be loaded.",
    sesiones: "Open Sessions",
    objetivoSinGuardar: "The project was created. The goal could not be saved. You can copy it before opening Sessions.",
    ejemplos: [
      ["Review backups", "I want to review how backups are managed in a sample project."],
      ["Prepare a first version", "I want to prepare a first version of a fictional personal expenses tracker."],
    ],
  },
};

export function IntencionGUI() {
  const { idioma } = useIdioma();
  const t = textos[idioma];
  const [problema, setProblema] = useState("");
  const [ejemplo, setEjemplo] = useState("");
  const [agent, setAgent] = useState("");
  const [datos, setDatos] = useState<PreferenciasGUI>();
  const [error, setError] = useState(false);
  const [proyectoSinObjetivo, setProyectoSinObjetivo] = useState<string>();
  useEffect(() => {
    const control = new AbortController();
    void consultarPreferencias(control.signal).then((respuesta) => {
      if (control.signal.aborted) return;
      setDatos(respuesta);
      setAgent(respuesta.agents.find(a => a.available && a.id === respuesta.values.agent)?.id ??
        respuesta.agents.find(a => a.available)?.id ?? "");
    }, () => {
      if (!control.signal.aborted) setError(true);
    });
    return () => control.abort();
  }, []);

  const opciones = datos?.agents.filter((agente) => agente.available) ?? [];
  return <div className={styles.grid}>
    <section className={styles.panel}>
      <h2>{t.objetivo}</h2>
      <Campo como="textarea" etiqueta={t.problema} rows={4} maxLength={4000} value={problema} onChange={(evento) => setProblema(evento.target.value)} />
      <Campo como="select" etiqueta={t.ejemplo} value={ejemplo} onChange={(evento) => {
        const id = evento.target.value;
        setEjemplo(id);
        if (id !== "") setProblema(t.ejemplos[Number(id)][1]);
      }}>
        <option value="">{t.sinEjemplo}</option>
        {t.ejemplos.map(([nombre], index) => <option key={nombre} value={String(index)}>{nombre}</option>)}
      </Campo>
      {proyectoSinObjetivo && <><Aviso tono="error">{t.objetivoSinGuardar}</Aviso><a href={"#/" + rutaProyecto(proyectoSinObjetivo, "sesiones")}>{t.sesiones}</a></>}
      <RegistroProyectos intencion={{puedeCrear: Boolean(problema.trim()), alCrear: ({id}) => {
        try {
          guardarObjetivo(id, {problema: problema.trim(), agente:agent});
        } catch {
          setProyectoSinObjetivo(id);
          return;
        }
        window.location.hash = "#/" + rutaProyecto(id, "sesiones");
      }}} />
    </section>
    <section className={styles.panel}>
      <h2>{t.opciones}</h2>
      {error && <Aviso tono="error">{t.error}</Aviso>}
      {datos && !opciones.length && <p>{t.sinAgentes}</p>}
      <Campo como="select" etiqueta={t.agente} value={agent} disabled={!opciones.length} onChange={(evento) => setAgent(evento.target.value)}>
        <option value="">{t.elegirAgente}</option>
        {opciones.map((opcion) => <option key={opcion.id} value={opcion.id}>{opcion.name}</option>)}
      </Campo>
      {agent === "claude" ? <a href="#/maquina/configuracion/modelos">{t.config}</a> : agent && <p>{t.sinModelo}</p>}
    </section>
  </div>;
}
