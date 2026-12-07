import { useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import type { TareaChat, TrabajoChat } from "./chatApi";
import styles from "./Seguimiento.module.css";

const dinero = (idioma: string, valor: number) =>
  new Intl.NumberFormat(idioma, {style: "currency", currency: "USD", minimumFractionDigits: 2, maximumFractionDigits: 4}).format(valor);

/**
 * Lo que el agente informa de su propio trabajo: su lista de tareas y el costo acumulado.
 * Solo Claude entrega estos datos; si falta alguno se dice por qué, sin inventar valores.
 */
export function Seguimiento({agente, tareas, costo, trabajos}: {agente: string; tareas?: TareaChat[]; costo?: number; trabajos?: TrabajoChat[]}) {
  const { t, idioma } = useIdioma();
  const informa = agente === "claude";
  return <div className={styles.seguimiento}>
    <section aria-labelledby="seg-tareas">
      <h3 id="seg-tareas" className={styles.titulo}>{t("seguimiento.tareas")}</h3>
      {!informa && <p>{t("seguimiento.noInforma")}</p>}
      {informa && !tareas?.length && <p>{t("seguimiento.sinTareas")}</p>}
      {informa && tareas && tareas.length > 0 && <ul className={styles.lista}>
        {tareas.map((tarea, i) => <li key={i} data-estado={tarea.status}>
          <span className={styles.estado}>{t(`seguimiento.${tarea.status}` as ClaveTexto)}</span>
          <span>{tarea.text}</span>
        </li>)}
      </ul>}
    </section>
    <section aria-labelledby="seg-trabajos">
      <h3 id="seg-trabajos" className={styles.titulo}>{t("seguimiento.trabajos")}</h3>
      {!informa && <p>{t("seguimiento.noInforma")}</p>}
      {informa && !trabajos?.length && <p>{t("seguimiento.sinTrabajos")}</p>}
      {informa && trabajos && trabajos.length > 0 && <ul className={styles.lista}>
        {trabajos.map(j => <li key={j.id}>
          <span className={styles.estado}>{t(`seguimiento.trabajo.${j.kind}` as ClaveTexto)}</span>
          <span>{j.description || t("seguimiento.trabajoSinDescripcion")}</span>
        </li>)}
      </ul>}
    </section>
    <section aria-labelledby="seg-costo">
      <h3 id="seg-costo" className={styles.titulo}>{t("seguimiento.costo")}</h3>
      {costo !== undefined
        ? <><p className={styles.cifra}>{dinero(idioma, costo)}</p><p>{t("seguimiento.costoNota")}</p></>
        : <p>{informa ? t("seguimiento.costoAun") : t("seguimiento.noInforma")}</p>}
    </section>
  </div>;
}
