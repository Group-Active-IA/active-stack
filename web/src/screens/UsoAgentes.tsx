import { useEffect, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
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

type ClaveErrorCupo = Extract<ClaveTexto, `uso.cupoError.${string}`>;

// G11 descarta la observación a los 15 minutos en claudeQuotaStore.read.
const VIGENCIA_CLAUDE_MS = 15 * 60 * 1000;
const CUPO_BAJO_CLAUDE = 10;

function venceVentanaClaude(observado: number | undefined, ventana: Window | null | undefined) {
  if (!observado || observado < 0 || !Number.isFinite(observado) || !ventana) return 0;
  const venceObservacion = observado * 1000 + VIGENCIA_CLAUDE_MS;
  return ventana.resetsAt == null ? venceObservacion : Math.min(venceObservacion, ventana.resetsAt * 1000);
}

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
  const { t, idioma } = useIdioma();
  const [overview, setOverview] = useState<Overview>();
  const [failed, setFailed] = useState(false);
  const [sessionID, setSessionID] = useState("");
  const [agent, setAgent] = useState("");
  const [quota, setQuota] = useState<Quota>();
  const [ahoraCupo, setAhoraCupo] = useState(0);
  const [diagnostico, setDiagnostico] = useState<{razon: ClaveErrorCupo; observado?: number}>();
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
  const cupoClaude = agent === "claude";
  const vencePrimaria = cupoClaude ? venceVentanaClaude(quota?.observedAt, quota?.primary) : 0;
  const venceSecundaria = cupoClaude ? venceVentanaClaude(quota?.observedAt, quota?.secondary) : 0;

  useEffect(() => {
    const proximosVencimientos = [vencePrimaria, venceSecundaria].filter(vence => vence > ahoraCupo);
    if (!proximosVencimientos.length) return;
    const proximoVencimiento = Math.min(...proximosVencimientos);
    const timer = window.setTimeout(() => setAhoraCupo(Date.now()), Math.max(0, proximoVencimiento - Date.now()));
    return () => window.clearTimeout(timer);
  }, [ahoraCupo, vencePrimaria, venceSecundaria]);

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
        const clave = typeof reason === "string" ? `uso.cupoError.${reason}` as const : "uso.cupoError.quota_unavailable";
        const razon = esClaveTexto(clave) ? clave
          : "uso.cupoError.quota_unavailable";
        setDiagnostico({razon, observado: result.observedAt});
      } else {
        setAhoraCupo(Date.now());
        setQuota(result);
      }
    } catch {
      if (!control.signal.aborted) setDiagnostico({razon:"uso.cupoError.quota_failed"});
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
  const observado = cupoClaude ? quota?.observedAt ?? diagnostico?.observado : undefined;
  const fechaObservada = observado && new Date(observado * 1000);
  const primaria = !cupoClaude || vencePrimaria > ahoraCupo ? quota?.primary : undefined;
  const secundaria = !cupoClaude || venceSecundaria > ahoraCupo ? quota?.secondary : undefined;
  const hayCupo = Boolean(primaria || secundaria);
  const razonCupo = diagnostico?.razon ?? (cupoClaude && quota && !hayCupo ? "uso.cupoError.quota_stale" : undefined);
  const ventanas = [
    {etiqueta:cupoClaude ? t("uso.cincoHoras") : t("uso.principal"), dato:primaria},
    {etiqueta:cupoClaude ? t("uso.sieteDias") : t("uso.secundaria"), dato:secundaria},
  ];
  return <div className={styles.columns}>
    <section className={styles.panel}>
      <h2>{t("uso.consumo")}</h2>
      {!overview && !failed && <EstadoCarga etiqueta={t("uso.carga")} />}
      {failed && <Aviso tono="error">{t("uso.fallo")}</Aviso>}
      {Boolean(overview?.sessions.length) && <Campo como="select" etiqueta={t("uso.sesion")} value={sessionID} onChange={event => setSessionID(event.target.value)}>
        {overview?.sessions.map(session => <option key={session.id} value={session.id}>
          {session.agent} · {time.format(new Date(session.observedAt))}
        </option>)}
      </Campo>}
      <dl>
        <dt>{selected?.usage && !selected.usage.cumulative ? t("uso.reporte") : t("uso.tokens")}</dt>
        <dd>{selected?.usage ? <>
          {selected.usage.inputTokens == null ? t("comun.noDisponible") : number.format(selected.usage.inputTokens)} {t("uso.entrada")}
          {" · "}{selected.usage.outputTokens == null ? t("comun.noDisponible") : number.format(selected.usage.outputTokens)} {t("uso.salida")}
        </> : t("comun.noDisponible")}</dd>
        <dt>{t("uso.cupo")}</dt>
        <dd>
          {Boolean(overview?.quotaProviders.length) && <div className={styles.actions}>
            <Campo como="select" className={styles.proveedor} aria-label={t("uso.proveedorCupo")} disabled={checking} value={agent} onChange={event => {
              setAgent(event.target.value);
              setQuota(undefined);
              setDiagnostico(undefined);
            }}>{overview?.quotaProviders.map(provider => <option key={provider.id} value={provider.id}>{provider.name}</option>)}</Campo>
            <Boton enCurso={checking} onClick={() => void checkQuota()}>{t("uso.consulta")}</Boton>
          </div>}
          {checking && <EstadoCarga etiqueta={t("uso.consultandoCupo")} />}
          {razonCupo && <Aviso tono={
            ["uso.cupoError.quota_unavailable", "uso.cupoError.quota_unobserved", "uso.cupoError.quota_stale"].includes(razonCupo) ? "info" : "error"
          }>
            {t(razonCupo)}{(razonCupo === "uso.cupoError.quota_unobserved" || razonCupo === "uso.cupoError.quota_stale") && " " + t("uso.ayudaClaude")}
          </Aviso>}
          {fechaObservada && Number.isFinite(fechaObservada.getTime()) && <p className={styles.fuenteCupo}>
            <span>{t("uso.fuenteClaude")}</span>{" · "}<time dateTime={fechaObservada.toISOString()}>{time.format(fechaObservada)}</time>
          </p>}
          {overview && !checking && !razonCupo && !quota && <p className={styles.cupoVacio}>
            {overview.quotaProviders.length > 0 ? t("uso.sinConsultar") : t("uso.cupoError.quota_unsupported")}
          </p>}
          {hayCupo && <ul className={styles.ventanas} aria-live="polite">{ventanas.map(({etiqueta, dato}) => {
            const reinicio = dato?.resetsAt ? new Date(dato.resetsAt * 1000) : undefined;
            const duracion = dato?.windowDurationMins;
            const cupoBajo = cupoClaude && dato != null && dato.remainingPercent >= 0 && dato.remainingPercent <= CUPO_BAJO_CLAUDE;
            const contenido = <span className={styles.contenidoVentana}>
              <span>{etiqueta}</span>
              {dato ? <>
                <strong className={styles.porcentaje}>{number.format(dato.remainingPercent)}%</strong>
                {!cupoClaude && duracion != null && duracion > 0 && <small>{duracionVentana(idioma, duracion)}</small>}
                {reinicio && Number.isFinite(reinicio.getTime()) && <small>
                  {t("uso.reinicio")} <time dateTime={reinicio.toISOString()}>{time.format(reinicio)}</time>
                </small>}
              </> : <span className={styles.cupoVacio}>{t("uso.sinVentana")}</span>}
            </span>;
            return <li key={etiqueta} aria-label={etiqueta}>
              {cupoBajo ? <Aviso tono="atencion" titulo={t("uso.avisoCupoClaude")}>{contenido}</Aviso> : contenido}
            </li>;
          })}</ul>}
        </dd>
        <dt>{t("uso.costo")}</dt>
        <dd>{selected?.equivalent ? <>
          USD {selected.equivalent.usd} · <a href={selected.equivalent.source} target="_blank" rel="noreferrer">{t("uso.equivalente")}</a>
          {" · "}{selected.equivalent.checkedOn}
        </> : selected?.usage?.subscription ? `${t("comun.noDisponible")} · ${t("uso.suscripcion")}` : t("comun.noDisponible")}</dd>
      </dl>
    </section>
    <section className={styles.panel}>
      <h2>{t("uso.evidencia")}</h2>
      {proyectos === undefined && <EstadoCarga etiqueta={t("uso.proyectosCargando")} />}
      {proyectos === null && <Aviso tono="error">{t("uso.proyectosError")}</Aviso>}
      {proyectos?.length === 0 && <p>{t("uso.proyectosVacio")} <a href="#/proyectos">{t("proyecto.verLista")}</a></p>}
      {Boolean(proyectos?.length) && <form onSubmit={event => {event.preventDefault(); void reviewEvidence();}}>
        <Campo como="select" etiqueta={t("uso.proyecto")} value={projectId} disabled={working} onChange={event => {
          setProjectId(event.target.value);
          setPullUrl("");
          setFile(undefined);
          setPreview(undefined);
          setBadEvidence(false);
        }}>
          <option value="">{t("uso.elegirProyecto")}</option>
          {proyectos?.map(p => <option key={p.id} value={p.id}>{p.name} · {p.path}</option>)}
        </Campo>
        {proyectoSeleccionado && <>
          <p className={styles.carpeta}>{proyectoSeleccionado.path}</p>
          <p>{t("uso.ayuda")}</p>
          <Campo etiqueta={t("uso.pr")} type="url" disabled={working} value={pullUrl} onChange={event => {
            setPullUrl(event.target.value);
            setPreview(undefined);
          }} required />
          <Campo etiqueta={t("uso.archivo")} key={projectId} type="file" disabled={working} accept=".json,application/json" required onChange={event => {
            setFile(event.target.files?.[0]);
            setPreview(undefined);
          }} />
          <Boton type="submit" variante="primario" enCurso={working}>{t("uso.revisar")}</Boton>
        </>}
      </form>}
      {badEvidence && <Aviso tono="error">{t("uso.error")}</Aviso>}
      {preview && <div className={styles.preview} aria-live="polite">
        <h3>{t("uso.vista")}</h3>
        <dl>
          <dt>{t("comun.rama")}</dt><dd>{preview.result.branch}</dd>
          <dt>{t("uso.pr")}</dt><dd><a href={preview.result.pr.url} target="_blank" rel="noreferrer">{preview.result.pr.url}</a></dd>
          <dt>{t("uso.segundos")}</dt><dd>{preview.result.active_seconds}</dd>
          <dt>{t("uso.tokens")}</dt><dd>{number.format(preview.result.total_tokens)}</dd>
          <dt>{t("uso.suscripcion")}</dt><dd>USD {preview.result.subscription_api_equivalent_usd}</dd>
        </dl>
        <div className={styles.actions}>
          <Boton onClick={download}>{t("uso.descargar")}</Boton>
          <Boton onClick={() => setPreview(undefined)}>{t("uso.cerrar")}</Boton>
        </div>
      </div>}
    </section>
  </div>;
}
