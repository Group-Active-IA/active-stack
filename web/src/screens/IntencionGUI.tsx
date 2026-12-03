import { useEffect, useId, useRef, useState } from "react";
import { rutaProyecto } from "../shell/rutas";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EnlaceAccion } from "../ui";
import { RegistroProyectos } from "./RegistroProyectos";
import { consultarPreferencias, guardarObjetivo, type PreferenciasGUI } from "./preferenciasGUI";
import styles from "./IntencionGUI.module.css";

const EJEMPLOS = {
  backups: ["intencion.ejemploBackupsNombre", "intencion.ejemploBackupsTexto"],
  primeraVersion: ["intencion.ejemploPrimeraVersionNombre", "intencion.ejemploPrimeraVersionTexto"],
  documentos: ["intencion.ejemploDocumentosNombre", "intencion.ejemploDocumentosTexto"],
} as const;
type IdEjemplo = keyof typeof EJEMPLOS;
type Ejemplo = "" | IdEjemplo;
const idsEjemplo = Object.keys(EJEMPLOS) as IdEjemplo[];

export function IntencionGUI() {
  const { t } = useIdioma();
  const [borradores, setBorradores] = useState<Partial<Record<Ejemplo, string>>>({});
  const [ejemplo, setEjemplo] = useState<Ejemplo>("");
  const [empezado, setEmpezado] = useState(false);
  const destino = useRef<HTMLHeadingElement>(null);
  const consigna = useRef<HTMLTextAreaElement>(null);
  const grupoEjemplos = useId();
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
    <div className={styles.flujo}>
      <div className={styles.panel}>
        <Campo como="textarea" ref={consigna} etiqueta={t("intencion.problema")} rows={4} maxLength={4000} value={problema}
          onChange={evento => {
            const texto = evento.target.value;
            setBorradores(anteriores => ({...anteriores, [ejemplo]: texto}));
          }} />
        {!empezado && <Boton className={styles.empezar} variante="primario" disabled={!problema.trim()}
          onClick={() => setEmpezado(true)}>{t("intencion.empezar")}</Boton>}
      </div>
      <fieldset className={styles.ejemplos}>
        <legend>{t("intencion.ejemplo")}</legend>
        <div className={styles.tarjetas}>
          {idsEjemplo.map(id => {
            const [nombre, texto] = EJEMPLOS[id];
            const titulo = `${grupoEjemplos}-${id}`;
            return <Boton key={id} className={styles.tarjeta} aria-pressed={ejemplo === id}
              aria-labelledby={titulo} aria-describedby={`${titulo}-texto`} onClick={() => setEjemplo(id)}>
              <strong id={titulo}>{t(nombre)}</strong>
              <span id={`${titulo}-texto`}>{t(texto)}</span>
            </Boton>;
          })}
        </div>
        {ejemplo && <Boton variante="enlace" className={styles.consignaPropia} onClick={() => {
          setEjemplo("");
          consigna.current?.focus();
        }}>{t("intencion.sinEjemplo")}</Boton>}
      </fieldset>
      {!empezado && <div className={styles.acciones}>
        <EnlaceAccion href="#/proyectos/nuevo" variante="fantasma">{t("intencion.otroOrigen")}</EnlaceAccion>
      </div>}
      {proyectoSinObjetivo && <><Aviso tono="error">{t("intencion.objetivoSinGuardar")}</Aviso><a href={"#/" + rutaProyecto(proyectoSinObjetivo, "sesiones")}>{t("intencion.sesiones")}</a></>}
      {empezado && <section className={styles.panel}>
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
      </section>}
    </div>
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
