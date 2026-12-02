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
  expiresAt: string;
}

export interface DecisionCambio {
  decision?: "allow" | "deny";
  reason?: string;
}

const textos = {
  es: {
    pendiente: "Permiso pendiente", crear: "Crear", editar: "Editar",
    diff: "Cambios solicitados", vacio: "Archivo vacío", aprobar: "Aprobar", rechazar: "Rechazar",
    aviso: "Con permisos amplios el agente puede escribir sin pedir aprobación.",
    informativo: "La autorización se aplica a este cambio. El agente controla sus propios permisos.",
    permite: "Se envió la aprobación.", rechaza: "Se rechazó el cambio.",
    vencido: "La autorización venció.", cambio: "El archivo cambió desde la vista previa.",
    finalizado: "La sesión terminó. La autorización ya no es válida.",
    error: "No se pudo entregar la decisión.", hora: "Vence",
  },
  en: {
    pendiente: "Pending permission", crear: "Create", editar: "Edit",
    diff: "Requested changes", vacio: "Empty file", aprobar: "Approve", rechazar: "Deny",
    aviso: "With broad permissions, the agent can write without asking for approval.",
    informativo: "This approval applies to this change. The agent controls its own permissions.",
    permite: "Approval sent.", rechaza: "Change denied.",
    vencido: "The approval expired.", cambio: "The file changed since the preview.",
    finalizado: "The session ended. The approval is no longer valid.",
    error: "The decision could not be delivered.", hora: "Expires",
  },
} as const;

function lineas(text: string | undefined, prefijo: string) {
  return text?.split("\n").map((linea) => prefijo + linea).join("\n");
}

export function PermisosAmplios() {
  const {idioma} = useIdioma();
  return <Aviso tono="atencion">{textos[idioma].aviso}</Aviso>;
}

export function EstadoDecision({resultado}: {resultado: DecisionCambio}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const mensaje = resultado.reason === "expired" ? t.vencido
    : resultado.reason === "changed" ? t.cambio
      : resultado.reason === "closed" || resultado.reason === "turnEnded" ? t.finalizado
        : resultado.decision === "allow" ? t.permite
          : resultado.decision === "deny" ? t.rechaza : t.error;
  return <Aviso tono={resultado.decision ? "info" : "atencion"}>{mensaje}</Aviso>;
}

export function PermisoPendiente({solicitud, decidir}: {
  solicitud: SolicitudCambio;
  decidir: (id: string, decision: "allow" | "deny") => Promise<void>;
}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const titulo = useId();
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
    <h3 id={titulo}>{t.pendiente}</h3>
    <p>{solicitud.operation === "create" ? t.crear : t.editar} <code>{solicitud.path}</code></p>
    <pre className={styles.diff} aria-label={t.diff}>
      {antes && <span className={styles.antes}>{lineas(antes, "- ")}{"\n"}</span>}
      {despues ? <span className={styles.despues}>{lineas(despues, "+ ")}</span>
        : !antes && t.vacio}
    </pre>
    {Number.isFinite(vence) && <p className={styles.hora}>{t.hora} <time dateTime={solicitud.expiresAt}>
      {new Intl.DateTimeFormat(idioma, {hour:"2-digit", minute:"2-digit", second:"2-digit"}).format(vence)}
    </time></p>}
    <p>{t.informativo}</p>
    {estado === "expired" && <EstadoDecision resultado={{reason:"expired", decision:"deny"}} />}
    {estado === "failed" && <EstadoDecision resultado={{reason:"deliveryFailed"}} />}
    <div className={styles.acciones}>
      <Boton variante="primario" disabled={estado !== "pending"} onClick={() => void resolver("allow")}>{t.aprobar}</Boton>
      <Boton disabled={estado !== "pending"} onClick={() => void resolver("deny")}>{t.rechazar}</Boton>
    </div>
  </section>;
}
