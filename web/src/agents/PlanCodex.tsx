import { useIdioma } from "../i18n/idioma";
import { Boton } from "../ui";
import type { ModoColaboracionCodex, PlanCodexEstado } from "./chatApi";
import styles from "./PlanCodex.module.css";

interface ControlesPlan {
  plan: PlanCodexEstado;
  bloqueado: boolean;
  cambiar: (modo: ModoColaboracionCodex) => void;
}

export function SelectorPlanCodex({plan, bloqueado, cambiar}: ControlesPlan) {
  const {t} = useIdioma();
  const activo = plan.mode === "plan";
  const etiqueta = t(!plan.available ? "chat.planNoDisponible" : activo ? "chat.planActivo" : "chat.planActivar");
  return <Boton tamano="sm" type="button" aria-pressed={activo}
    title={plan.available ? t("chat.planSoloLectura") : undefined}
    disabled={bloqueado || !plan.available}
    onClick={() => cambiar(activo ? "default" : "plan")}>
    {etiqueta}
  </Boton>;
}

export function ProgresoPlanCodex({plan, bloqueado, cambiar}: ControlesPlan) {
  const {t} = useIdioma();
  if (!plan.status) return null;
  return <section className={styles.plan} aria-label={t("chat.planTitulo")} data-turn-id={plan.turnId}>
    <h3>{t("chat.planTitulo")}</h3>
    <p role="status">{t(`chat.planEstado.${plan.status}`)}</p>
    {plan.explanation && <p>{plan.explanation}</p>}
    {plan.steps && <ol>
      {plan.steps.map((paso, indice) => <li key={indice}>
        {paso.text} <span className={styles.estado}>· {t(`chat.planPaso.${paso.status}`)}</span>
      </li>)}
    </ol>}
    {plan.proposal && <div className={styles.propuesta}>{plan.proposal}</div>}
    {plan.mode === "plan" && plan.status === "completed" && plan.proposal && <div className={styles.acciones}>
      <Boton tamano="sm" variante="primario" disabled={bloqueado} onClick={() => cambiar("default")}>
        {t("chat.planImplementar")}
      </Boton>
      <Boton tamano="sm" disabled={bloqueado} onClick={() => cambiar("reject")}>
        {t("chat.planDescartar")}
      </Boton>
    </div>}
  </section>;
}
