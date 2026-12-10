import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { useEffect, useId, useRef, useState } from "react";
import { useIdioma } from "../../i18n/idioma";
import { Aviso, Boton, Campo } from "../../ui";
import { componentesMarkdown, transformarUrl } from "./markdownSeguro";
import { EstadoDecision } from "./PermisoPendiente";
import styles from "./PermisoPendiente.module.css";

export interface OpcionPregunta { label: string; description?: string }
export interface Pregunta { question: string; header?: string; multiSelect?: boolean; options: OpcionPregunta[] }

export interface SolicitudPregunta {
  kind: "question";
  id: string;
  tool: string;
  questions: Pregunta[];
  expiresAt: string;
}

export interface SolicitudHerramienta {
  kind: "tool";
  id: string;
  tool: string;
  input?: string;
  /** La regla exacta que «Permitir siempre» guardaría, y si el chat la vuelve a cargar. */
  rule?: string;
  alwaysPersists?: boolean;
  expiresAt: string;
}

export interface SolicitudPlan {
  kind: "plan";
  id: string;
  tool: string;
  plan: string;
  planTruncated?: boolean;
  expiresAt: string;
}

function useVencimiento(expiresAt: string) {
  const vence = Date.parse(expiresAt);
  const [vencida, setVencida] = useState(!(Number.isFinite(vence) && vence > Date.now()));
  const consumida = useRef(false);
  useEffect(() => {
    if (!Number.isFinite(vence)) return;
    const timer = setTimeout(() => { if (!consumida.current) setVencida(true); }, Math.max(0, vence - Date.now()));
    return () => clearTimeout(timer);
  }, [vence]);
  return { vencida, consumida };
}

/** Pregunta del agente con opciones numeradas 1…N y una respuesta propia. Se responde; no se «aprueba». */
export function PreguntaPendiente({solicitud, responder, rechazar}: {
  solicitud: SolicitudPregunta;
  responder: (id: string, respuestas: Record<string, string>) => Promise<void>;
  rechazar: (id: string) => Promise<void>;
}) {
  const { t } = useIdioma();
  const titulo = useId();
  const { vencida, consumida } = useVencimiento(solicitud.expiresAt);
  const [elegidas, setElegidas] = useState<Record<string, string[]>>({});
  const [propias, setPropias] = useState<Record<string, string>>({});
  const [enviando, setEnviando] = useState(false);
  const [fallo, setFallo] = useState(false);

  function alternar(pregunta: Pregunta, etiqueta: string) {
    setElegidas(actual => {
      const previas = actual[pregunta.question] ?? [];
      const siguientes = pregunta.multiSelect
        ? (previas.includes(etiqueta) ? previas.filter(x => x !== etiqueta) : [...previas, etiqueta])
        : [etiqueta];
      return {...actual, [pregunta.question]: siguientes};
    });
  }

  function respuesta(pregunta: Pregunta): string {
    const propia = (propias[pregunta.question] ?? "").trim();
    return propia || (elegidas[pregunta.question] ?? []).join(", ");
  }

  const completa = solicitud.questions.every(p => respuesta(p) !== "");

  async function enviar() {
    if (consumida.current || vencida || !completa) return;
    consumida.current = true;
    setEnviando(true);
    try {
      await responder(solicitud.id, Object.fromEntries(solicitud.questions.map(p => [p.question, respuesta(p)])));
    } catch { setFallo(true); consumida.current = false; setEnviando(false); }
  }

  async function omitir() {
    if (consumida.current || vencida) return;
    consumida.current = true;
    setEnviando(true);
    try { await rechazar(solicitud.id); } catch { setFallo(true); consumida.current = false; setEnviando(false); }
  }

  // Con una sola pregunta, las teclas 1…N eligen la opción sin salir del teclado.
  function alTeclear(e: React.KeyboardEvent) {
    if (solicitud.questions.length !== 1 || (e.target as HTMLElement).tagName === "INPUT" && (e.target as HTMLInputElement).type === "text") return;
    const numero = Number(e.key);
    const pregunta = solicitud.questions[0]!;
    if (Number.isInteger(numero) && numero >= 1 && numero <= pregunta.options.length) {
      e.preventDefault();
      alternar(pregunta, pregunta.options[numero - 1]!.label);
    }
  }

  return <section className={styles.permiso} aria-labelledby={titulo} onKeyDown={alTeclear}>
    <h3 id={titulo}>{t("pregunta.titulo")}</h3>
    {solicitud.questions.map(pregunta => {
      const marcadas = elegidas[pregunta.question] ?? [];
      return <fieldset key={pregunta.question} disabled={vencida || enviando}>
        <legend>{pregunta.header ? <strong>{pregunta.header}: </strong> : null}{pregunta.question}</legend>
        <ol className={styles.opciones}>
          {pregunta.options.map((opcion, i) => <li key={opcion.label}>
            <label>
              <input type={pregunta.multiSelect ? "checkbox" : "radio"} name={`${titulo}-${pregunta.question}`}
                checked={marcadas.includes(opcion.label)} onChange={() => alternar(pregunta, opcion.label)} />
              {" "}<span aria-hidden="true">{i + 1}. </span><strong>{opcion.label}</strong>
              {opcion.description && <span> — {opcion.description}</span>}
            </label>
          </li>)}
        </ol>
        <Campo aria-label={t("pregunta.otra", pregunta.question)} placeholder={t("pregunta.otraPlaceholder")} maxLength={500}
          value={propias[pregunta.question] ?? ""} onChange={e => setPropias(actual => ({...actual, [pregunta.question]: e.target.value}))} />
      </fieldset>;
    })}
    {solicitud.questions.length === 1 && <p className={styles.hora}>{t("pregunta.teclas", String(solicitud.questions[0]!.options.length))}</p>}
    {vencida && <EstadoDecision resultado={{reason: "expired", decision: "deny"}} />}
    {fallo && <Aviso tono="error">{t("pregunta.error")}</Aviso>}
    <div className={styles.acciones}>
      <Boton variante="primario" disabled={vencida || enviando || !completa} onClick={() => void enviar()}>{t("pregunta.responder")}</Boton>
      <Boton disabled={vencida || enviando} onClick={() => void omitir()}>{t("pregunta.omitir")}</Boton>
    </div>
  </section>;
}

type ClaseHerramienta = "comando" | "subagente" | "busqueda" | "web" | "habilidad" | "cuaderno" | "planear" | "mcp";

function claseHerramienta(tool: string): ClaseHerramienta {
  switch (tool) {
    case "Bash": return "comando";
    case "Task": return "subagente";
    case "WebSearch": return "busqueda";
    case "WebFetch": return "web";
    case "Skill": return "habilidad";
    case "NotebookEdit": return "cuaderno";
    case "EnterPlanMode": return "planear";
    default: return "mcp";
  }
}

/** Herramienta de otro programa (MCP) que el agente quiere usar: se muestra con sus parámetros antes de dejarla actuar. */
export function HerramientaPendiente({solicitud, decidir, recordar = false}: {
  solicitud: SolicitudHerramienta;
  decidir: (id: string, decision: "allow" | "deny" | "allow_session" | "allow_always") => Promise<void>;
  /** El agente puede recordar la regla: se ofrecen «en esta sesión» y «siempre». */
  recordar?: boolean;
}) {
  const { t } = useIdioma();
  const titulo = useId();
  const { vencida, consumida } = useVencimiento(solicitud.expiresAt);
  const [enviando, setEnviando] = useState(false);
  const [fallo, setFallo] = useState(false);

  async function resolver(decision: "allow" | "deny" | "allow_session" | "allow_always") {
    if (consumida.current || vencida) return;
    consumida.current = true;
    setEnviando(true);
    try { await decidir(solicitud.id, decision); } catch { setFallo(true); }
  }

  const clase = claseHerramienta(solicitud.tool);
  let parametros = solicitud.input ?? "";
  let descripcion = "";
  try {
    if (parametros) {
      const datos = JSON.parse(parametros) as Record<string, unknown>;
      // Para un comando se muestra el comando mismo, que es lo que la persona tiene que revisar.
      if (clase === "comando" && typeof datos.command === "string") {
        parametros = datos.command;
        if (typeof datos.description === "string") descripcion = datos.description;
      } else if (clase === "subagente" && typeof datos.prompt === "string") {
        parametros = datos.prompt;
        if (typeof datos.description === "string") descripcion = datos.description;
      } else if (clase === "busqueda" && typeof datos.query === "string") {
        parametros = datos.query;
      } else if (clase === "web" && typeof datos.url === "string") {
        parametros = datos.url;
        if (typeof datos.prompt === "string") descripcion = datos.prompt;
      } else if (clase === "habilidad" && typeof datos.skill === "string") {
        parametros = typeof datos.args === "string" && datos.args ? `${datos.skill} ${datos.args}` : datos.skill;
      } else if (clase === "cuaderno" && typeof datos.notebook_path === "string") {
        const modo = typeof datos.edit_mode === "string" ? datos.edit_mode : "replace";
        const celda = typeof datos.cell_id === "string" && datos.cell_id ? ` · ${datos.cell_id}` : "";
        const fuente = typeof datos.new_source === "string" ? `\n\n${datos.new_source}` : "";
        parametros = `${datos.notebook_path} (${modo}${celda})${fuente}`;
      } else parametros = JSON.stringify(datos, null, 2);
    }
  } catch { /* se muestra tal cual */ }
  return <section className={styles.permiso} aria-labelledby={titulo}>
    <h3 id={titulo}>{t(`herramienta.titulo.${clase}`)}</h3>
    {clase === "mcp" && <p className={styles.destino}><code>{solicitud.tool}</code></p>}
    {descripcion && <p>{descripcion}</p>}
    <figure className={styles.cambio}>
      <figcaption>{t(`herramienta.parametros.${clase}`)}</figcaption>
      <pre className={styles.diff} tabIndex={0}>{parametros || t("herramienta.sinParametros")}</pre>
    </figure>
    <p>{t(`herramienta.informativo.${clase}`)}</p>
    {recordar && solicitud.rule && <p className={styles.destino}>{t("permiso.reglaGuardada")} <code>{solicitud.rule}</code>{!solicitud.alwaysPersists && <> {t("permiso.siempreNoPersiste")}</>}</p>}
    {vencida && <EstadoDecision resultado={{reason: "expired", decision: "deny"}} />}
    {fallo && <EstadoDecision resultado={{reason: "deliveryFailed"}} />}
    <div className={styles.acciones}>
      <Boton variante="primario" disabled={vencida || enviando} onClick={() => void resolver("allow")}>{t("permiso.aprobar")}</Boton>
      {/* Sin regla (p. ej. un comando de varias líneas) no hay nada que recordar: solo aprobar o rechazar. */}
      {recordar && solicitud.rule && clase !== "cuaderno" && clase !== "planear" && <Boton disabled={vencida || enviando} onClick={() => void resolver("allow_session")}>{t("permiso.aprobarSesion")}</Boton>}
      {recordar && solicitud.rule && solicitud.alwaysPersists && clase !== "cuaderno" && clase !== "planear" && <Boton disabled={vencida || enviando} onClick={() => void resolver("allow_always")}>{t("permiso.aprobarSiempre")}</Boton>}
      <Boton disabled={vencida || enviando} onClick={() => void resolver("deny")}>{t("permiso.rechazar")}</Boton>
    </div>
  </section>;
}

/** Plan del agente, mostrado completo en markdown. Aprobarlo lo deja actuar; seguir planificando lo mantiene en modo plan. */
export function PlanPendiente({solicitud, decidir}: {
  solicitud: SolicitudPlan;
  decidir: (id: string, decision: "allow" | "deny") => Promise<void>;
}) {
  const { t } = useIdioma();
  const titulo = useId();
  const { vencida, consumida } = useVencimiento(solicitud.expiresAt);
  const [enviando, setEnviando] = useState(false);
  const [fallo, setFallo] = useState(false);

  async function resolver(decision: "allow" | "deny") {
    if (consumida.current || vencida) return;
    consumida.current = true;
    setEnviando(true);
    try { await decidir(solicitud.id, decision); } catch { setFallo(true); }
  }

  return <section className={styles.permiso} aria-labelledby={titulo}>
    <h3 id={titulo}>{t("plan.titulo")}</h3>
    <div className={styles.plan} tabIndex={0}>
      <Markdown skipHtml remarkPlugins={[remarkGfm]} components={componentesMarkdown} urlTransform={transformarUrl}>{solicitud.plan}</Markdown>
    </div>
    {solicitud.planTruncated && <Aviso tono="atencion">{t("plan.recortado")}</Aviso>}
    <p>{t("plan.informativo")}</p>
    {vencida && <EstadoDecision resultado={{reason: "expired", decision: "deny"}} />}
    {fallo && <EstadoDecision resultado={{reason: "deliveryFailed"}} />}
    <div className={styles.acciones}>
      <Boton variante="primario" disabled={vencida || enviando} onClick={() => void resolver("allow")}>{t("plan.aprobar")}</Boton>
      <Boton disabled={vencida || enviando} onClick={() => void resolver("deny")}>{t("plan.seguir")}</Boton>
    </div>
  </section>;
}
