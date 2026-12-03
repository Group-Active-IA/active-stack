import { useEffect, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { crearApiProyectos, type Proyecto } from "./proyectosApi";
import styles from "./UsoAgentes.module.css";

interface Usage {
  inputTokens: number | null;
  outputTokens: number | null;
  model?: string;
  cumulative?: boolean;
  subscription?: boolean;
}

interface Equivalent {usd: string; source: string; checkedOn: string}
interface Session {
  id: string;
  agent: string;
  usage: Usage | null;
  equivalent: Equivalent | null;
  observedAt: string;
}
interface Overview {sessions: Session[]; quotaProviders: {id: string; name: string}[]}
interface Window {
  remainingPercent: number;
  windowDurationMins: number | null;
  resetsAt: number | null;
}
interface Quota {primary?: Window | null; secondary?: Window | null; available?: boolean; reason?: unknown; observedAt?: number}
interface Preview {
  evidence: object;
  result: {branch: string; active_seconds: string; total_tokens: number; subscription_api_equivalent_usd: string; pr: {url: string}};
}

const copy = {
  es: {
    carga: "Cargando uso", consumo: "Consumo por sesión", sesion: "Sesión", tokens: "Tokens",
    entrada: "de entrada", salida: "de salida", reporte: "Último reporte de tokens", cupo: "Cupo restante",
    consulta: "Consultar cupo", costo: "Costo", suscripcion: "Equivalente de API", equivalente: "Equivalente de API Standard de contexto corto",
    evidencia: "Evidencia de uso", revisar: "Revisar evidencia", vista: "Vista previa de evidencia",
    no: "No disponible", descargar: "Descargar JSON validado", segundos: "Segundos activos",
    rama: "Rama", pr: "PR fusionado", cerrar: "Cerrar", archivo: "Borrador de evidencia JSON",
    ayuda: "Incluí la rama, intervalos medidos, tarifas y uso en el formato de Active Delivery. La GUI verifica el PR y completa sus datos.",
    proyecto: "Proyecto", elegirProyecto: "Seleccioná un proyecto", proyectos: "Ver proyectos",
    proyectosCargando: "Cargando proyectos", proyectosError: "No se pudieron cargar los proyectos.",
    proyectosVacio: "Todavía no hay proyectos registrados.",
    error: "No se pudo validar la evidencia. Verificá el borrador, el PR fusionado y la disponibilidad de GitHub CLI y Python.",
    fallo: "No se pudo cargar el uso.", reinicio: "Se restablece",
    consultandoCupo: "Consultando cupo", sinConsultar: "Consultá el cupo para ver los límites actuales.",
    proveedorCupo: "Agente para consultar cupo", principal: "Ventana principal", secundaria: "Ventana secundaria", sinVentana: "Sin datos",
    cincoHoras: "Ventana de 5 horas", sieteDias: "Ventana de 7 días", fuenteClaude: "Observado en una terminal de esta GUI",
    ayudaClaude: "Abrí una terminal de Claude en Sesiones con «Compartir cupo con el panel» y esperá una respuesta.",
    cupoError: {
      quota_unobserved: "Todavía no hay una observación de Claude.",
      quota_stale: "La última observación de Claude venció.",
      quota_unsupported: "El agente seleccionado no admite la consulta de cupo.",
      quota_closed: "El panel se está cerrando. Volvé a abrirlo para consultar el cupo.",
      quota_subscription: "Iniciá sesión en la CLI del agente para consultar el cupo de tu suscripción.",
      quota_failed: "No se pudo consultar el cupo. Revisá la sesión del agente e intentá de nuevo.",
      quota_unavailable: "El agente no informó el cupo restante.",
    },
  },
  en: {
    carga: "Loading usage", consumo: "Usage by session", sesion: "Session", tokens: "Tokens",
    entrada: "input", salida: "output", reporte: "Latest token report", cupo: "Remaining quota",
    consulta: "Check quota", costo: "Cost", suscripcion: "API equivalent", equivalente: "Short-context Standard API equivalent",
    evidencia: "Usage evidence", revisar: "Review evidence", vista: "Evidence preview",
    no: "Unavailable", descargar: "Download validated JSON", segundos: "Active seconds",
    rama: "Branch", pr: "Merged PR", cerrar: "Close", archivo: "JSON evidence draft",
    ayuda: "Include the branch, measured intervals, rates and usage in Active Delivery format. The GUI verifies the PR and fills in its details.",
    proyecto: "Project", elegirProyecto: "Select a project", proyectos: "View projects",
    proyectosCargando: "Loading projects", proyectosError: "Projects could not be loaded.",
    proyectosVacio: "No projects have been registered yet.",
    error: "Could not validate evidence. Check the draft, merged PR, and availability of GitHub CLI and Python.",
    fallo: "Could not load usage.", reinicio: "Resets",
    consultandoCupo: "Checking quota", sinConsultar: "Check quota to see the current limits.",
    proveedorCupo: "Agent for quota check", principal: "Primary window", secundaria: "Secondary window", sinVentana: "No data",
    cincoHoras: "5-hour window", sieteDias: "7-day window", fuenteClaude: "Observed in a terminal opened from this panel",
    ayudaClaude: "Open a Claude terminal in Sessions with “Share quota with the panel” enabled, then wait for a response.",
    cupoError: {
      quota_unobserved: "Claude quota has not been observed yet.",
      quota_stale: "The last Claude quota observation expired.",
      quota_unsupported: "The selected agent does not support quota checks.",
      quota_closed: "The panel is shutting down. Reopen it to check the quota.",
      quota_subscription: "Sign in from the agent CLI to check your subscription quota.",
      quota_failed: "Could not check the quota. Check the agent session and try again.",
      quota_unavailable: "The agent did not report its remaining quota.",
    },
  },
} as const;

type RazonCupo = keyof typeof copy.es.cupoError;

function duracionVentana(idioma: string, minutos: number) {
  const divisor = minutos % 1440 === 0 ? 1440 : minutos % 60 === 0 ? 60 : 1;
  const unit = divisor === 1440 ? "day" : divisor === 60 ? "hour" : "minute";
  return new Intl.NumberFormat(idioma, {style: "unit", unit}).format(minutos / divisor);
}

async function read<T>(path: string, init?: RequestInit) {
  const response = await fetchAPI("/api/v1/usage" + path, init);
  if (!response.ok) throw new Error("Usage unavailable");
  return response.json() as Promise<T>;
}

export function UsoAgentes() {
  const {idioma} = useIdioma();
  const t = copy[idioma];
  const [overview, setOverview] = useState<Overview>();
  const [failed, setFailed] = useState(false);
  const [sessionID, setSessionID] = useState("");
  const [agent, setAgent] = useState("");
  const [quota, setQuota] = useState<Quota>();
  const [diagnostico, setDiagnostico] = useState<{razon: RazonCupo; observado?: number}>();
  const razonCupo = diagnostico?.razon;
  const [checking, setChecking] = useState(false);
  const consultaCupo = useRef<AbortController | null>(null);
  const [pullUrl, setPullUrl] = useState("");
  const [file, setFile] = useState<File>();
  const [working, setWorking] = useState(false);
  const [preview, setPreview] = useState<Preview>();
  const [badEvidence, setBadEvidence] = useState(false);
  const [proyectos, setProyectos] = useState<Proyecto[] | null>();
  const [projectId, setProjectId] = useState("");
  const proyectoSeleccionado = proyectos?.find(proyecto => proyecto.id === projectId);

  useEffect(() => {
    const control = new AbortController();
    void read<Overview>("", {signal: control.signal}).then(data => {
      if (control.signal.aborted) return;
      setOverview(data);
      setSessionID(data.sessions[0]?.id ?? "");
      setAgent(data.quotaProviders[0]?.id ?? "");
    }, () => {
      if (!control.signal.aborted) setFailed(true);
    });
    void crearApiProyectos().listar(control.signal).then(
      datos => { if (!control.signal.aborted) setProyectos(datos); },
      () => { if (!control.signal.aborted) setProyectos(null); },
    );
    return () => {
      control.abort();
      consultaCupo.current?.abort();
    };
  }, []);

  async function checkQuota() {
    if (!agent || consultaCupo.current) return;
    const control = new AbortController();
    consultaCupo.current = control;
    setQuota(undefined);
    setDiagnostico(undefined);
    setChecking(true);
    try {
      const result = await read<Quota>("/quota?" + new URLSearchParams({agent}), {signal: control.signal});
      if (control.signal.aborted) return;
      if (result.available === false || (!result.primary && !result.secondary)) {
        const {reason} = result;
        const razon = typeof reason === "string" && Object.hasOwn(copy.es.cupoError, reason)
          ? reason as RazonCupo
          : "quota_unavailable";
        setDiagnostico({razon, observado: result.observedAt});
      } else {
        setQuota(result);
      }
    } catch {
      if (!control.signal.aborted) setDiagnostico({razon:"quota_failed"});
    } finally {
      consultaCupo.current = null;
      if (!control.signal.aborted) setChecking(false);
    }
  }

  async function reviewEvidence() {
    if (!projectId || !file || working) return;
    setPreview(undefined);
    setBadEvidence(false);
    setWorking(true);
    try {
      if (file.size > 200 * 1024) throw new Error("Evidence is too large");
      const draft = JSON.parse(await file.text());
      if (draft === null || typeof draft !== "object" || Array.isArray(draft)) throw new Error("Invalid draft");
      // The PR comes from GitHub, including when a previous export is selected.
      delete draft.pr;
      const verified = await read<Preview>("/evidence", {
        method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({projectId, pullUrl, draft}),
      });
      setPreview(verified);
    } catch {
      setBadEvidence(true);
    } finally {
      setWorking(false);
    }
  }

  function download() {
    if (!preview) return;
    const blob = new Blob([JSON.stringify(preview.evidence, null, 2) + "\n"], {type: "application/json"});
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "active-stack-usage.json";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  const number = new Intl.NumberFormat(idioma);
  const time = new Intl.DateTimeFormat(idioma, {dateStyle: "short", timeStyle: "short"});
  const selected = overview?.sessions.find(session => session.id === sessionID);
  const cupoClaude = agent === "claude";
  const observado = cupoClaude ? quota?.observedAt ?? diagnostico?.observado : undefined;
  const fechaObservada = observado && new Date(observado * 1000);
  const ventanas = [
    {etiqueta:cupoClaude ? t.cincoHoras : t.principal, dato:quota?.primary},
    {etiqueta:cupoClaude ? t.sieteDias : t.secundaria, dato:quota?.secondary},
  ];
  return <div className={styles.columns}>
    <section className={styles.panel}>
      <h2>{t.consumo}</h2>
      {!overview && !failed && <EstadoCarga etiqueta={t.carga} />}
      {failed && <Aviso tono="error">{t.fallo}</Aviso>}
      {Boolean(overview?.sessions.length) && <Campo como="select" etiqueta={t.sesion} value={sessionID} onChange={event => setSessionID(event.target.value)}>
        {overview?.sessions.map(session => <option key={session.id} value={session.id}>
          {session.agent} · {time.format(new Date(session.observedAt))}
        </option>)}
      </Campo>}
      <dl>
        <dt>{selected?.usage && !selected.usage.cumulative ? t.reporte : t.tokens}</dt>
        <dd>{selected?.usage ? <>
          {selected.usage.inputTokens == null ? t.no : number.format(selected.usage.inputTokens)} {t.entrada}
          {" · "}{selected.usage.outputTokens == null ? t.no : number.format(selected.usage.outputTokens)} {t.salida}
        </> : t.no}</dd>
        <dt>{t.cupo}</dt>
        <dd>
          {Boolean(overview?.quotaProviders.length) && <div className={styles.actions}>
            <Campo como="select" className={styles.proveedor} aria-label={t.proveedorCupo} disabled={checking} value={agent} onChange={event => {
              setAgent(event.target.value);
              setQuota(undefined);
              setDiagnostico(undefined);
            }}>{overview?.quotaProviders.map(provider => <option key={provider.id} value={provider.id}>{provider.name}</option>)}</Campo>
            <Boton enCurso={checking} onClick={() => void checkQuota()}>{t.consulta}</Boton>
          </div>}
          {checking && <EstadoCarga etiqueta={t.consultandoCupo} />}
          {razonCupo && <Aviso tono={
            ["quota_unavailable", "quota_unobserved", "quota_stale"].includes(razonCupo) ? "info" : "error"
          }>
            {t.cupoError[razonCupo]}{(razonCupo === "quota_unobserved" || razonCupo === "quota_stale") && " " + t.ayudaClaude}
          </Aviso>}
          {fechaObservada && Number.isFinite(fechaObservada.getTime()) && <p className={styles.fuenteCupo}>
            <span>{t.fuenteClaude}</span>{" · "}<time dateTime={fechaObservada.toISOString()}>{time.format(fechaObservada)}</time>
          </p>}
          {overview && !checking && !razonCupo && !quota && <p className={styles.cupoVacio}>
            {overview.quotaProviders.length > 0 ? t.sinConsultar : t.cupoError.quota_unsupported}
          </p>}
          {quota && <div aria-live="polite"><ul className={styles.ventanas}>{ventanas.map(({etiqueta, dato}) => {
            const reinicio = dato?.resetsAt ? new Date(dato.resetsAt * 1000) : undefined;
            const duracion = dato?.windowDurationMins;
            return <li key={etiqueta} aria-label={etiqueta}>
              <span>{etiqueta}</span>
              {dato ? <>
                <strong className={styles.porcentaje}>{number.format(dato.remainingPercent)}%</strong>
                {!cupoClaude && duracion != null && duracion > 0 && <small>{duracionVentana(idioma, duracion)}</small>}
                {reinicio && Number.isFinite(reinicio.getTime()) && <small>
                  {t.reinicio} <time dateTime={reinicio.toISOString()}>{time.format(reinicio)}</time>
                </small>}
              </> : <span className={styles.cupoVacio}>{t.sinVentana}</span>}
            </li>;
          })}</ul></div>}
        </dd>
        <dt>{t.costo}</dt>
        <dd>{selected?.equivalent ? <>
          USD {selected.equivalent.usd} · <a href={selected.equivalent.source} target="_blank" rel="noreferrer">{t.equivalente}</a>
          {" · "}{selected.equivalent.checkedOn}
        </> : selected?.usage?.subscription ? `${t.no} · ${t.suscripcion}` : t.no}</dd>
      </dl>
    </section>
    <section className={styles.panel}>
      <h2>{t.evidencia}</h2>
      {proyectos === undefined && <EstadoCarga etiqueta={t.proyectosCargando} />}
      {proyectos === null && <Aviso tono="error">{t.proyectosError}</Aviso>}
      {proyectos?.length === 0 && <p>{t.proyectosVacio} <a href="#/proyectos">{t.proyectos}</a></p>}
      {Boolean(proyectos?.length) && <form onSubmit={event => {event.preventDefault(); void reviewEvidence();}}>
        <Campo como="select" etiqueta={t.proyecto} value={projectId} disabled={working} onChange={event => {
          setProjectId(event.target.value);
          setPullUrl("");
          setFile(undefined);
          setPreview(undefined);
          setBadEvidence(false);
        }}>
          <option value="">{t.elegirProyecto}</option>
          {proyectos?.map(p => <option key={p.id} value={p.id}>{p.name} · {p.path}</option>)}
        </Campo>
        {proyectoSeleccionado && <>
          <p className={styles.carpeta}>{proyectoSeleccionado.path}</p>
          <p>{t.ayuda}</p>
          <Campo etiqueta={t.pr} type="url" disabled={working} value={pullUrl} onChange={event => {
            setPullUrl(event.target.value);
            setPreview(undefined);
          }} required />
          <Campo etiqueta={t.archivo} key={projectId} type="file" disabled={working} accept=".json,application/json" required onChange={event => {
            setFile(event.target.files?.[0]);
            setPreview(undefined);
          }} />
          <Boton type="submit" variante="primario" enCurso={working}>{t.revisar}</Boton>
        </>}
      </form>}
      {badEvidence && <Aviso tono="error">{t.error}</Aviso>}
      {preview && <div className={styles.preview} aria-live="polite">
        <h3>{t.vista}</h3>
        <dl>
          <dt>{t.rama}</dt><dd>{preview.result.branch}</dd>
          <dt>{t.pr}</dt><dd><a href={preview.result.pr.url} target="_blank" rel="noreferrer">{preview.result.pr.url}</a></dd>
          <dt>{t.segundos}</dt><dd>{preview.result.active_seconds}</dd>
          <dt>{t.tokens}</dt><dd>{number.format(preview.result.total_tokens)}</dd>
          <dt>{t.suscripcion}</dt><dd>USD {preview.result.subscription_api_equivalent_usd}</dd>
        </dl>
        <div className={styles.actions}>
          <Boton onClick={download}>{t.descargar}</Boton>
          <Boton onClick={() => setPreview(undefined)}>{t.cerrar}</Boton>
        </div>
      </div>}
    </section>
  </div>;
}
