import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { consultarPreferencias, type PreferenciasGUI, type PreferenciaSesion } from "./preferenciasGUI";
import styles from "./IntencionGUI.module.css";

const texto = {
  es: {
    valores: "Sesiones nuevas", agente: "Agente predeterminado", modelo: "Modelo inicial",
    nativo: "Predeterminado del agente", cualquiera: "Primer agente disponible", sinInstalar: "no detectado",
    sinModelo: "Elegí el modelo predeterminado desde la configuración del agente.",
    codex: "Elegí modelo y esfuerzo cuando abras un chat de Codex en Sesiones. Los valores predeterminados se administran desde Codex.",
    faseClaude: "Aplica al orquestador de Claude Code.",
    idioma: "Idioma de respuestas", sinIdioma: "El idioma de respuestas se configura en el agente.",
    fase: "Configuración por fase", porFase: "Modelos por fase",
    guardar: "Guardar preferencias", exito: "Se guardaron las preferencias para las próximas sesiones.",
    error: "No se pudieron leer o guardar las preferencias de la GUI.", cargando: "Cargando preferencias",
  },
  en: {
    valores: "New sessions", agente: "Default agent", modelo: "Initial model",
    nativo: "Agent default", cualquiera: "First available agent", sinInstalar: "not detected",
    sinModelo: "Set the default model in the agent configuration.",
    codex: "Choose a model and reasoning effort when opening a Codex chat in Sessions. Manage the defaults in Codex.",
    faseClaude: "Applies to the Claude Code orchestrator.",
    idioma: "Response language", sinIdioma: "Response language is set in the agent.",
    fase: "Phase configuration", porFase: "Models per phase",
    guardar: "Save preferences", exito: "Preferences were saved for new sessions.",
    error: "GUI preferences could not be loaded or saved.", cargando: "Loading preferences",
  },
};

const vacio: PreferenciaSesion = { agent:"", model:"" };

export function ConfiguracionGUI() {
  const { idioma } = useIdioma();
  const t = texto[idioma];
  const [datos, setDatos] = useState<PreferenciasGUI>();
  const [values, setValues] = useState(vacio);
  const [ocupado, setOcupado] = useState(false);
  const [aviso, setAviso] = useState<"saved" | "error">();
  useEffect(() => {
    const control = new AbortController();
    void consultarPreferencias(control.signal).then((respuesta) => {
      if (control.signal.aborted) return;
      setDatos(respuesta);
      setValues(respuesta.values);
    }, () => {
      if (!control.signal.aborted) setAviso("error");
    });
    return () => control.abort();
  }, []);
  const modelos = datos?.agents.find((agente) => agente.id === values.agent)?.models ?? [];

  async function guardar() {
    if (ocupado) return;
    setOcupado(true);
    setAviso(undefined);
    try {
      const respuesta = await consultarPreferencias(undefined, values);
      setDatos(respuesta);
      setValues(respuesta.values);
      setAviso("saved");
    } catch { setAviso("error"); }
    finally { setOcupado(false); }
  }

  return <div className={styles.grid}>
    <section className={styles.panel}>
      <h2>{t.valores}</h2>
      {!datos && !aviso && <EstadoCarga etiqueta={t.cargando} />}
      {datos && <form onSubmit={(evento) => { evento.preventDefault(); void guardar(); }}>
        <Campo como="select" etiqueta={t.agente} value={values.agent} disabled={ocupado} onChange={(evento) => {
          setAviso(undefined);
          setValues({ agent:evento.target.value, model:"" });
        }}>
          <option value="">{t.cualquiera}</option>
          {datos.agents.map((agente) => <option key={agente.id} value={agente.id} disabled={!agente.available && agente.id !== datos.values.agent}>
            {agente.name}{agente.available ? "" : ` · ${t.sinInstalar}`}
          </option>)}
        </Campo>
        <Campo como="select" etiqueta={t.modelo} value={values.model} disabled={ocupado || !modelos.length} onChange={(evento) => {
          setAviso(undefined);
          setValues({ ...values, model:evento.target.value });
        }}>
          <option value="">{t.nativo}</option>
          {modelos.map((modelo) => <option key={modelo}>{modelo}</option>)}
        </Campo>
        {values.agent && !modelos.length && <p>{values.agent === "codex" ? t.codex : t.sinModelo}</p>}
        <Boton type="submit" variante="primario" enCurso={ocupado}
          disabled={datos.values.agent === values.agent && datos.values.model === values.model}>{t.guardar}</Boton>
      </form>}
      {aviso && <Aviso tono={aviso === "error" ? "error" : "ok"}>{aviso === "error" ? t.error : t.exito}</Aviso>}
    </section>
    <section className={styles.panel}>
      <h2>{t.fase}</h2>
      <a href="#/maquina/configuracion/modelos">{t.porFase}</a>
      <p>{t.faseClaude}</p>
      <h3>{t.idioma}</h3>
      <p>{t.sinIdioma}</p>
    </section>
  </div>;
}
