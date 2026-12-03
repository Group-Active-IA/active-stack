import { useEffect, useRef, useState } from "react";
import { rutaProyecto } from "../shell/rutas";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EnlaceAccion } from "../ui";
import { RegistroProyectos } from "./RegistroProyectos";
import { consultarPreferencias, guardarObjetivo, type PreferenciasGUI } from "./preferenciasGUI";
import styles from "./IntencionGUI.module.css";

const EJEMPLOS = {
  "0": ["intencion.ejemploBackupsNombre", "intencion.ejemploBackupsTexto"],
  "1": ["intencion.ejemploPrimeraVersionNombre", "intencion.ejemploPrimeraVersionTexto"],
  "2": ["intencion.ejemploDocumentosNombre", "intencion.ejemploDocumentosTexto"],
} as const;
type Ejemplo = "" | keyof typeof EJEMPLOS;

export function IntencionGUI() {
  const { t } = useIdioma();
  const [borradores, setBorradores] = useState<Partial<Record<Ejemplo, string>>>({});
  const [ejemplo, setEjemplo] = useState<Ejemplo>("");
  const [empezado, setEmpezado] = useState(false);
  const destino = useRef<HTMLHeadingElement>(null);
  const problema = borradores[ejemplo] ?? (ejemplo ? t(EJEMPLOS[ejemplo][1]) : "");
  const [agent, setAgent] = useState("");
  const [datos, setDatos] = useState<PreferenciasGUI>();
  const [error, setError] = useState(false);
  const [proyectoSinObjetivo, setProyectoSinObjetivo] = useState<string>();
  useEffect(() => {
    if (empezado) destino.current?.focus();
  }, [empezado]);

  useEffect(() => {
    if (!empezado) return;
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
  }, [empezado]);

  const opciones = datos?.agents.filter((agente) => agente.available) ?? [];
  return <div className={styles.grid}>
    <section className={styles.panel}>
      <Campo como="textarea" etiqueta={t("intencion.problema")} rows={4} maxLength={4000} value={problema}
        onChange={evento => {
          const texto = evento.target.value;
          setBorradores(anteriores => ({...anteriores, [ejemplo]: texto}));
        }} />
      {!empezado && <div className={styles.acciones}>
        <Boton variante="primario" disabled={!problema.trim()} onClick={() => setEmpezado(true)}>{t("intencion.empezar")}</Boton>
        <EnlaceAccion href="#/proyectos/nuevo" variante="fantasma">{t("intencion.otroOrigen")}</EnlaceAccion>
      </div>}
      <Campo como="select" etiqueta={t("intencion.ejemplo")} value={ejemplo}
        onChange={evento => setEjemplo(evento.target.value as Ejemplo)}>
        <option value="">{t("intencion.sinEjemplo")}</option>
        {Object.entries(EJEMPLOS).map(([id, [nombre]]) => <option key={id} value={id}>{t(nombre)}</option>)}
      </Campo>
      {proyectoSinObjetivo && <><Aviso tono="error">{t("intencion.objetivoSinGuardar")}</Aviso><a href={"#/" + rutaProyecto(proyectoSinObjetivo, "sesiones")}>{t("intencion.sesiones")}</a></>}
      {empezado && <>
        <h2 ref={destino} tabIndex={-1}>{t("ruta.proyectosNuevo")}</h2>
        <RegistroProyectos intencion={{puedeCrear: Boolean(problema.trim()), alCrear: ({id}) => {
          try {
            guardarObjetivo(id, {problema: problema.trim(), agente:agent});
          } catch {
            setProyectoSinObjetivo(id);
            return;
          }
          window.location.hash = "#/" + rutaProyecto(id, "sesiones");
        }}} />
      </>}
    </section>
    {empezado && <section className={styles.panel}>
      <h2>{t("intencion.opciones")}</h2>
      {error && <Aviso tono="error">{t("intencion.error")}</Aviso>}
      {datos && !opciones.length && <p>{t("intencion.sinAgentes")}</p>}
      <Campo como="select" etiqueta={t("intencion.agente")} value={agent} disabled={!opciones.length} onChange={(evento) => setAgent(evento.target.value)}>
        <option value="">{t("intencion.elegirAgente")}</option>
        {opciones.map((opcion) => <option key={opcion.id} value={opcion.id}>{opcion.name}</option>)}
      </Campo>
      {agent === "claude" ? <a href="#/maquina/configuracion/modelos">{t("ruta.modelosFase")}</a> : agent && <p>{t("intencion.sinModelo")}</p>}
    </section>}
  </div>;
}
