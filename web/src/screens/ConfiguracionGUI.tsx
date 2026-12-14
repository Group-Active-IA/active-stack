import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { consultarPreferencias, type PreferenciasGUI, type PreferenciaSesion } from "./preferenciasGUI";
import { nombreDeModelo } from "../agents/modeloChat";
import styles from "./IntencionGUI.module.css";

const vacio: PreferenciaSesion = { agent:"", model:"" };

export function ConfiguracionGUI() {
  const { t } = useIdioma();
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
  const elegido = datos?.agents.find((agente) => agente.id === values.agent);
  const modelos = elegido?.models ?? [];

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
      <h2>{t("preferencias.valores")}</h2>
      {!datos && !aviso && <EstadoCarga etiqueta={t("preferencias.cargando")} />}
      {datos && <form onSubmit={(evento) => { evento.preventDefault(); void guardar(); }}>
        <Campo como="select" etiqueta={t("preferencias.agente")} value={values.agent} disabled={ocupado} onChange={(evento) => {
          setAviso(undefined);
          setValues({ agent:evento.target.value, model:"" });
        }}>
          <option value="">{t("preferencias.cualquiera")}</option>
          {datos.agents.map((agente) => <option key={agente.id} value={agente.id} disabled={!agente.available && agente.id !== datos.values.agent}>
            {agente.name}{agente.available ? "" : ` · ${t("preferencias.sinInstalar")}`}
          </option>)}
        </Campo>
        <Campo como="select" etiqueta={t("preferencias.modelo")} value={values.model} disabled={ocupado || !modelos.length} onChange={(evento) => {
          setAviso(undefined);
          setValues({ ...values, model:evento.target.value });
        }}>
          <option value="">{t("preferencias.nativo")}</option>
          {modelos.map((modelo) => <option key={modelo} value={modelo}>{nombreDeModelo(modelo, elegido?.modelNames)}</option>)}
        </Campo>
        {values.agent && !modelos.length && <p>{values.agent === "codex" ? t("preferencias.codex") : t("preferencias.sinModelo")}</p>}
        {values.agent === "claude" && modelos.length > 0 && <p>{t("preferencias.modeloClaude")}</p>}
        <Boton type="submit" variante="primario" enCurso={ocupado}
          disabled={datos.values.agent === values.agent && datos.values.model === values.model}>{t("preferencias.guardar")}</Boton>
      </form>}
      {aviso && <Aviso tono={aviso === "error" ? "error" : "ok"}>{aviso === "error" ? t("preferencias.error") : t("preferencias.exito")}</Aviso>}
    </section>
    <section className={styles.panel}>
      <h2>{t("preferencias.fase")}</h2>
      <a href="#/maquina/configuracion/modelos">{t("preferencias.porFase")}</a>
      <p>{t("preferencias.faseClaude")}</p>
      <h3>{t("preferencias.idioma")}</h3>
      <p>{t("preferencias.sinIdioma")}</p>
    </section>
  </div>;
}
