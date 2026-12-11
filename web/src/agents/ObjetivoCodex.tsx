import { useId, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, Insignia } from "../ui";
import { ErrorObjetivoCodex, type CambioObjetivoCodex, type ObjetivoCodexEstado } from "./chatApi";
import styles from "./ObjetivoCodex.module.css";

export interface EdicionObjetivo {texto: string; presupuesto: string}

export function ObjetivoCodex({estado, ocupado, conectado, edicion, actualizarEdicion, mostrar, cerrar, cambiar}: {
  estado?: ObjetivoCodexEstado;
  ocupado: boolean;
  conectado: boolean;
  edicion?: EdicionObjetivo;
  actualizarEdicion: (edicion: EdicionObjetivo | undefined) => void;
  mostrar: boolean;
  cerrar: () => void;
  cambiar: (cambio: CambioObjetivoCodex) => Promise<void>;
}) {
  const {t, idioma} = useIdioma();
  const titulo = useId();
  const ayuda = useId();
  const accionEnCurso = useRef(false);
  const [mutando, setMutando] = useState(false);
  const [confirmarBaja, setConfirmarBaja] = useState(false);
  const [error, setError] = useState<"error" | "ocupado" | "politica" | "version">();
  const goal = estado?.goal;
  const disponibilidad = estado?.availability ?? "checking";
  const deshabilitado = mutando || !conectado;
  const numero = new Intl.NumberFormat(idioma);

  async function aplicar(cambio: CambioObjetivoCodex) {
    if (accionEnCurso.current) return;
    accionEnCurso.current = true;
    setMutando(true);
    setError(undefined);
    try {
      await cambiar(cambio);
      actualizarEdicion(undefined);
      setConfirmarBaja(false);
      cerrar();
    } catch (err) {
      const codigo = err instanceof ErrorObjetivoCodex ? err.code : undefined;
      setError(codigo === "goal_policy_pending" ? "politica" : codigo === "goal_busy" ? "ocupado" : codigo === "goal_unavailable" ? "version" : "error");
    } finally {
      accionEnCurso.current = false;
      setMutando(false);
    }
  }

  if (disponibilidad !== "available") {
    if (!mostrar) return null;
    return <section aria-label={t("goal.titulo")} className={styles.objetivo}>
      <div className={styles.acciones}>
        <Aviso tono="info">{t(`goal.disponibilidad.${disponibilidad}`)}</Aviso>
        <Boton tamano="sm" variante="fantasma" onClick={cerrar}>{t("accion.cancelar")}</Boton>
      </div>
    </section>;
  }
  if (!goal && !edicion) {
    return conectado && <div className={styles.entrada}>
      <Boton tamano="sm" variante="fantasma" onClick={() => actualizarEdicion({texto: "", presupuesto: ""})}>{t("goal.crear")}</Boton>
    </div>;
  }
  const soloEstado = !edicion && !confirmarBaja;
  const puedeReanudar = goal && ["paused", "blocked", "usageLimited", "budgetLimited"].includes(goal.status);
  const puedeAumentarPresupuesto = goal?.status === "budgetLimited" && goal.tokenBudget != null && goal.tokensUsed >= goal.tokenBudget;
  const presupuesto = edicion?.presupuesto ? Number(edicion.presupuesto) : null;
  const presupuestoValido = presupuesto == null || (Number.isSafeInteger(presupuesto) && presupuesto > 0);
  const texto = edicion?.texto.trim() ?? "";
  const textoValido = texto.length > 0 && Array.from(texto).length <= 4000;

  return <section aria-labelledby={titulo} className={styles.objetivo} onKeyDown={event => {
    if (event.key === "Escape" && (edicion || confirmarBaja)) {
      event.preventDefault();
      if (!mutando) {
        actualizarEdicion(undefined);
        setConfirmarBaja(false);
        setError(undefined);
        cerrar();
      }
    }
  }}>
    <div className={styles.acciones}>
      <h3 id={titulo}>{t("goal.titulo")}</h3>
      {goal && <span role="status"><Insignia tono={goal.status === "budgetLimited" || goal.status === "usageLimited" || goal.status === "blocked" ? "atencion" : "info"}>{t(`goal.estado.${goal.status}`)}</Insignia></span>}
    </div>
    {goal && <>
      <p className={styles.texto}>{goal.objective}</p>
      <p className={styles.contadores}>
        {goal.tokenBudget == null ? t("goal.consumo", numero.format(goal.tokensUsed))
          : t("goal.consumoPresupuesto", numero.format(goal.tokensUsed), numero.format(goal.tokenBudget))}
        {" · "}{t("goal.tiempo", numero.format(goal.timeUsedSeconds))}
      </p>
      {puedeAumentarPresupuesto && <p className={styles.contadores}>{t("goal.subirPresupuesto")}</p>}
    </>}
    {error && <div role="alert"><Aviso tono="error">{t(`goal.${error}`)}</Aviso></div>}
    {goal && conectado && soloEstado && <div className={styles.acciones}>
      <Boton tamano="sm" disabled={deshabilitado || ocupado} onClick={() => actualizarEdicion({texto: goal.objective, presupuesto: goal.tokenBudget?.toString() ?? ""})}>{t("goal.editar")}</Boton>
      {goal.status === "active" && <Boton tamano="sm" disabled={deshabilitado} onClick={() => void aplicar({action: "pause"})}>{t("goal.pausar")}</Boton>}
      {puedeReanudar && <Boton tamano="sm" disabled={deshabilitado || ocupado || puedeAumentarPresupuesto} onClick={() => void aplicar({action: "resume"})}>{t("goal.reanudar")}</Boton>}
      <Boton tamano="sm" variante="fantasma" disabled={deshabilitado || ocupado} onClick={() => { setError(undefined); setConfirmarBaja(true); }}>{t("goal.quitar")}</Boton>
    </div>}
    {confirmarBaja && !edicion && <div className={styles.editor}>
      <p>{t("goal.confirmarBaja")}</p>
      <div className={styles.acciones}>
        <Boton tamano="sm" variante="peligro" disabled={deshabilitado || ocupado} enCurso={mutando} onClick={() => void aplicar({action: "clear"})}>{t("goal.confirmarQuitar")}</Boton>
        <Boton tamano="sm" variante="fantasma" disabled={mutando} onClick={() => setConfirmarBaja(false)}>{t("accion.cancelar")}</Boton>
      </div>
    </div>}
    {edicion && <form className={styles.editor} onSubmit={event => {
      event.preventDefault();
      if (!deshabilitado && !ocupado && textoValido && presupuestoValido) void aplicar({action: "save", objective: texto, tokenBudget: presupuesto});
    }}>
      <Campo como="textarea" etiqueta={t("goal.texto")} rows={3} maxLength={8000} value={edicion.texto} autoFocus
        aria-describedby={ayuda} disabled={deshabilitado} onChange={event => actualizarEdicion({...edicion, texto: event.target.value})} />
      <Campo type="number" etiqueta={t("goal.presupuesto")} min={1} max={Number.MAX_SAFE_INTEGER} step={1} value={edicion.presupuesto}
        disabled={deshabilitado} onChange={event => actualizarEdicion({...edicion, presupuesto: event.target.value})} />
      <p id={ayuda} className={styles.contadores}>{t("goal.ayuda")}</p>
      <div className={styles.acciones}>
        <Boton tamano="sm" type="submit" variante="primario" enCurso={mutando} disabled={!conectado || ocupado || !textoValido || !presupuestoValido}>{t("goal.guardar")}</Boton>
        <Boton tamano="sm" variante="fantasma" disabled={mutando} onClick={() => { setError(undefined); actualizarEdicion(undefined); cerrar(); }}>{t("accion.cancelar")}</Boton>
      </div>
    </form>}
  </section>;
}
