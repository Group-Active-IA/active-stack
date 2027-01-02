import { useEffect, useId, useRef, useState } from "react";
import { useIdioma } from "../../i18n/idioma";
import { Aviso, Boton } from "../../ui";
import styles from "./PermisoPendiente.module.css";

export interface SolicitudCambio {
  id: string;
  operation: "create" | "edit";
  tool: string;
  path: string;
  before?: string;
  after?: string;
  /** El cambio mezcla finales de línea, que en la vista previa no se ven. */
  lineEndings?: boolean;
  expiresAt: string;
}

export interface DecisionCambio {
  decision?: "allow" | "deny";
  reason?: string;
}

function lineas(text: string | undefined, prefijo: string) {
  return text?.split(/\r?\n/).map((linea) => prefijo + linea).join("\n");
}

export function PermisosAmplios() {
  const { t } = useIdioma();
  return <Aviso tono="atencion">{t("permiso.aviso")}</Aviso>;
}

export function EstadoDecision({resultado}: {resultado: DecisionCambio}) {
  const { t } = useIdioma();
  const mensaje = resultado.reason === "expired" ? t("permiso.vencido")
    : resultado.reason === "changed" ? t("permiso.cambio")
      : resultado.reason === "closed" || resultado.reason === "turnEnded" ? t("permiso.finalizado")
        : resultado.decision === "allow" ? t("permiso.permite")
          : resultado.decision === "deny" ? t("permiso.rechaza") : t("permiso.error");
  return <Aviso tono={resultado.decision ? "info" : "atencion"}>{mensaje}</Aviso>;
}

export function PermisoPendiente({solicitud, decidir}: {
  solicitud: SolicitudCambio;
  decidir: (id: string, decision: "allow" | "deny") => Promise<void>;
}) {
  const { t, idioma } = useIdioma();
  const titulo = useId();
  const tituloDiff = useId();
  const consumido = useRef(false);
  const vence = Date.parse(solicitud.expiresAt);
  const [estado, setEstado] = useState<"pending" | "sending" | "expired" | "failed">(
    Number.isFinite(vence) && vence > Date.now() ? "pending" : "expired",
  );

  useEffect(() => {
    if (!Number.isFinite(vence)) return;
    const timer = setTimeout(() => {
      if (!consumido.current) setEstado("expired");
    }, Math.max(0, vence - Date.now()));
    return () => clearTimeout(timer);
  }, [vence]);

  async function resolver(decision: "allow" | "deny") {
    if (consumido.current || !(Date.now() < vence)) return;
    consumido.current = true;
    setEstado("sending");
    try {
      await decidir(solicitud.id, decision);
    } catch {
      setEstado("failed");
    }
  }

  const antes = solicitud.before;
  const despues = solicitud.after ?? "";
  return <section className={styles.permiso} aria-labelledby={titulo}>
    <h3 id={titulo}>{t("permiso.pendiente")}</h3>
    <p className={styles.destino}>
      <strong>{solicitud.operation === "create" ? t("permiso.crear") : t("permiso.editar")}</strong>{" "}
      <code>{solicitud.path}</code>
    </p>
    <figure className={styles.cambio}>
      <figcaption id={tituloDiff}>{t("permiso.diff")}</figcaption>
      {(antes || despues) && <div className={styles.leyenda}>
        {antes && <span className={styles.antes}><span aria-hidden="true">− </span>{t("permiso.textoRetirado")}</span>}
        {despues && <span className={styles.despues}><span aria-hidden="true">+ </span>{t("permiso.textoAgregado")}</span>}
      </div>}
      <pre className={styles.diff} role="region" tabIndex={0} aria-labelledby={tituloDiff}>
        {antes && <span className={styles.antes}>{lineas(antes, "- ")}{"\n"}</span>}
        {despues ? <span className={styles.despues}>{lineas(despues, "+ ")}</span>
          : !antes && <span className={styles.sinCambios}>{t("permiso.vacio")}</span>}
      </pre>
    </figure>
    {solicitud.lineEndings && <Aviso tono="atencion">{t("permiso.finalesDeLinea")}</Aviso>}
    {Number.isFinite(vence) && <p className={styles.hora}>{t("permiso.hora")} <time dateTime={solicitud.expiresAt}>
      {new Intl.DateTimeFormat(idioma, {hour:"2-digit", minute:"2-digit", second:"2-digit"}).format(vence)}
    </time></p>}
    <p>{t("permiso.informativo")}</p>
    {estado === "expired" && <EstadoDecision resultado={{reason:"expired", decision:"deny"}} />}
    {estado === "failed" && <EstadoDecision resultado={{reason:"deliveryFailed"}} />}
    <div className={styles.acciones}>
      <Boton variante="primario" disabled={estado !== "pending"} onClick={() => void resolver("allow")}>{t("permiso.aprobar")}</Boton>
      <Boton disabled={estado !== "pending"} onClick={() => void resolver("deny")}>{t("permiso.rechazar")}</Boton>
    </div>
  </section>;
}
