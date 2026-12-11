import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Icono } from "../ui";
import type { FalloTurno as Fallo } from "./chatApi";
import styles from "./ChatAgente.module.css";

/** Por qué terminó mal el turno, qué puede hacer la persona y, aparte, el texto original de Claude. */
export function FalloTurno({fallo, puedeSoloTexto, ocupado, onSoloTexto, onCerrar}: {
  fallo: Fallo;
  /** El mensaje llevaba un PDF entero que se puede reenviar como texto. */
  puedeSoloTexto: boolean;
  ocupado: boolean;
  onSoloTexto: () => void;
  /** Cierra el aviso y suelta lo guardado para reenviar. */
  onCerrar?: () => void;
}) {
  const { t, idioma } = useIdioma();
  const {motivo, texto, resetsAt} = fallo;
  const aviso = motivo === "mediaRemoved";
  const mensaje = motivo === "usageLimit" && resetsAt
    ? t("chat.fallo.usageLimitHasta", new Intl.DateTimeFormat(idioma, {dateStyle: "medium", timeStyle: "short"}).format(new Date(resetsAt * 1000)))
    : motivo === "other" ? t("chat.error") : t(`chat.fallo.${motivo}`);
  return <div className={styles.fallo}>
    <Aviso tono={aviso ? "atencion" : "error"}>{mensaje}</Aviso>
    {puedeSoloTexto && (motivo === "pdfRejected" || motivo === "contextExceeded" || aviso) &&
      <Boton tamano="sm" enCurso={ocupado} disabled={ocupado} onClick={onSoloTexto}>{t("chat.fallo.soloTexto")}</Boton>}
    {onCerrar && <Boton tamano="sm" variante="fantasma" icono={<Icono nombre="cerrar" />}
      aria-label={t("adjuntos.cerrarAviso")} title={t("adjuntos.cerrarAviso")} onClick={onCerrar} />}
    {texto && <details className={styles.falloTexto}>
      <summary>{t("chat.fallo.textoOriginal")}</summary>
      <p className={styles.literal}>{texto}</p>
    </details>}
  </div>;
}
