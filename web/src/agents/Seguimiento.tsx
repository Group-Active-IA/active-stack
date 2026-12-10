import { useId, useLayoutEffect, useRef, useState } from "react";
import { Boton } from "../ui";
import { useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import type { TareaChat, TrabajoChat } from "./chatApi";
import styles from "./Seguimiento.module.css";

const dinero = (idioma: string, valor: number) =>
  new Intl.NumberFormat(idioma, {style: "currency", currency: "USD", minimumFractionDigits: 2, maximumFractionDigits: 4}).format(valor);

/**
 * Lo que el agente informa de su propio trabajo: su lista de tareas y el costo acumulado.
 * Cada sección muestra los datos que entrega la sesión.
 */
export function Seguimiento({agente, tareas, costo, trabajos, parte, informaSubagentes}: {
  agente: string;
  tareas?: TareaChat[];
  costo?: number;
  trabajos?: TrabajoChat[];
  parte?: "todo" | "agentes" | "jobs" | "costo";
  informaSubagentes?: boolean;
}) {
  const { t, idioma } = useIdioma();
  const informa = agente === "claude";
  const ver = (nombre: NonNullable<typeof parte>) => !parte || parte === nombre;
  // Subagentes y comandos en segundo plano son pestañas distintas; sin filtro se muestran juntos.
  const lista = parte === "agentes" ? trabajos?.filter(j => j.kind === "agent") : parte === "jobs" ? trabajos?.filter(j => j.kind !== "agent") : trabajos;
  if (parte === "agentes" && (informaSubagentes || lista?.some(j => j.subagent))) {
    return <InspectorSubagentes trabajos={lista ?? []} />;
  }
  return <div className={styles.seguimiento}>
    {ver("todo") && <section aria-labelledby="seg-tareas">
      <h3 id="seg-tareas" className={styles.titulo}>{t("seguimiento.tareas")}</h3>
      {!informa && <p>{t("seguimiento.noInforma")}</p>}
      {informa && !tareas?.length && <p>{t("seguimiento.sinTareas")}</p>}
      {informa && tareas && tareas.length > 0 && <ul className={styles.lista}>
        {tareas.map((tarea, i) => <li key={i} data-estado={tarea.status}>
          <span className={styles.estado}>{t(`seguimiento.${tarea.status}` as ClaveTexto)}</span>
          <span>{tarea.text}</span>
        </li>)}
      </ul>}
    </section>}
    {(ver("agentes") || ver("jobs")) && <section aria-labelledby="seg-trabajos">
      <h3 id="seg-trabajos" className={styles.titulo}>{t(parte === "agentes" ? "seguimiento.subagentes" : "seguimiento.trabajos")}</h3>
      {!informa && <p>{t("seguimiento.noInforma")}</p>}
      {informa && !lista?.length && <p>{t(parte === "agentes" ? "seguimiento.sinSubagentes" : "seguimiento.sinTrabajos")}</p>}
      {informa && lista && lista.length > 0 && <ul className={styles.lista}>
        {lista.map(j => <li key={j.id}>
          <span className={styles.estado}>{t(`seguimiento.trabajo.${j.kind}` as ClaveTexto)}</span>
          <span>{j.description || t("seguimiento.trabajoSinDescripcion")}</span>
        </li>)}
      </ul>}
    </section>}
    {ver("costo") && <section aria-labelledby="seg-costo">
      <h3 id="seg-costo" className={styles.titulo}>{t("seguimiento.costo")}</h3>
      {costo !== undefined
        ? <><p className={styles.cifra}>{dinero(idioma, costo)}</p><p>{t("seguimiento.costoNota")}</p></>
        : <p>{informa ? t("seguimiento.costoAun") : t("seguimiento.noInforma")}</p>}
    </section>}
  </div>;
}

function InspectorSubagentes({trabajos}: {trabajos: TrabajoChat[]}) {
  const {t} = useIdioma();
  const tituloId = useId();
  const [seleccion, setSeleccion] = useState<string>();
  const titulo = useRef<HTMLHeadingElement>(null);
  const apertura = useRef(new Map<string, HTMLButtonElement>());
  const aperturaAnterior = useRef<string>(undefined);
  const trabajo = trabajos.find(j => j.id === seleccion && j.subagent?.openable);
  const detalle = trabajo?.subagent;
  const hiloAbierto = trabajo?.id;

  useLayoutEffect(() => {
    if (hiloAbierto) {
      titulo.current?.focus();
    } else if (aperturaAnterior.current) {
      apertura.current.get(aperturaAnterior.current)?.focus();
      aperturaAnterior.current = undefined;
    }
  }, [hiloAbierto]);

  return <section className={styles.seguimiento} aria-labelledby={tituloId}>
    {trabajo && detalle ? <>
      <h3 id={tituloId} ref={titulo} tabIndex={-1} className={styles.titulo}>{detalle.name || trabajo.description || t("seguimiento.hiloHijo")}</h3>
      {detalle.name && trabajo.description && <p className={styles.texto}>{trabajo.description}</p>}
      <p>{t(`seguimiento.subagente.${detalle.status}`)}</p>
      {detalle.transcript?.length ? <ol aria-label={t("seguimiento.respuestasHijo")} className={styles.respuestas}>
        {detalle.transcript.map((mensaje, indice) => <li key={indice} className={styles.texto}>{mensaje}</li>)}
      </ol> : <p>{t("seguimiento.sinRespuestasHijo")}</p>}
      <Boton tamano="sm" variante="fantasma" onClick={() => setSeleccion(undefined)}>
        {t("seguimiento.volverAgentes")}
      </Boton>
    </> : <>
      <h3 id={tituloId} className={styles.titulo}>{t("seguimiento.subagentes")}</h3>
      {!trabajos.length && <p>{t("seguimiento.sinEjecuciones")}</p>}
      {trabajos.length > 0 && <ul className={styles.listaAgentes}>
        {trabajos.map(j => {
          const sub = j.subagent;
          const ejecucion = sub ? t("seguimiento.ejecucion", sub.attempt) : undefined;
          const nombre = sub?.name || j.description || ejecucion || t("seguimiento.trabajoSinDescripcion");
          const resultado = sub?.transcript?.at(-1);
          return <li key={j.id}>
            <div className={styles.cabeceraAgente}>
              <strong>{nombre}</strong>
              {sub && <span className={styles.estadoAgente}>{t(`seguimiento.subagente.${sub.status}`)}</span>}
              {ejecucion && ejecucion !== nombre && <span className={styles.estadoAgente}>{ejecucion}</span>}
            </div>
            {sub?.name && j.description && <p className={styles.texto}>{j.description}</p>}
            {resultado && <p className={styles.resumen}>{resultado}</p>}
            {sub?.openable && <Boton tamano="sm" variante="fantasma"
              ref={boton => {
                if (boton) apertura.current.set(j.id, boton);
                else apertura.current.delete(j.id);
              }}
              onClick={() => {
                aperturaAnterior.current = j.id;
                setSeleccion(j.id);
              }}
              aria-label={t("seguimiento.abrirHiloDe", nombre, sub.attempt)}>{t("seguimiento.abrirHilo")}</Boton>}
          </li>;
        })}
      </ul>}
    </>}
  </section>;
}
