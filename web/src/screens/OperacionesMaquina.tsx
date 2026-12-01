import { useEffect, useId, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Insignia } from "../ui";
import { cargarMaquina, type LecturaMaquina } from "./datosMaquina";
import estilos from "./OperacionesMaquina.module.css";

type Agente = {
  id: string;
  name: string;
  configured: boolean;
  permissionTiers: boolean;
  components: { id: string; name: string }[];
};
type Operacion = "install" | "reinstall" | "uninstall" | "permissions" | "backup" | "restore";
type Plan = { id: string; steps: { stage: string; id: string }[]; targets: string[]; expiresAt: string };
type Estado = "applied" | "degraded" | "dependencies" | "stale" | "failed";
type Resultado = { status: Estado; rollback?: "restored" | "failed" };
type Datos = { agents: Agente[]; maquina: LecturaMaquina };
const control = "/api/v1/machine/operations";

const acciones = ["install", "reinstall", "uninstall", "permissions", "backup", "restore"] as const;
const estados = ["applied", "degraded", "dependencies", "stale", "failed"] as const;
const tiers = ["estricto", "balanceado", "bypass"] as const;

async function mutation(path: string, body: unknown): Promise<Response> {
  return fetchAPI(control + "/" + path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export function OperacionesMaquina() {
  const { t, idioma } = useIdioma();
  const [datos, setDatos] = useState<Datos>();
  const [carga, setCarga] = useState<"cargando" | "lista" | "error">("cargando");
  const [actualizar, setActualizar] = useState(0);
  const [agente, setAgente] = useState("");
  const [accion, setAccion] = useState<Operacion>("install");
  const [modo, setModo] = useState("lite");
  const [tier, setTier] = useState<(typeof tiers)[number]>("balanceado");
  const [componentes, setComponentes] = useState<string[]>([]);
  const [backup, setBackup] = useState("");
  const [plan, setPlan] = useState<Plan>();
  const [ocupada, setOcupada] = useState(false);
  const [mensaje, setMensaje] = useState<Resultado>();
  const [error, setError] = useState("");
  const foco = useRef<HTMLButtonElement>(null);
  const dialogo = useRef<HTMLDialogElement>(null);
  const dialogoTitulo = useId();

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    async function cargar() {
      try {
        const [opciones, maquina] = await Promise.all([
          fetchAPI(control + "?lang=" + idioma, { signal }),
          cargarMaquina(fetch, signal),
        ]);
        if (!opciones.ok) throw new Error("operation options unavailable");
        const lista = (await opciones.json()).agents as Agente[];
        if (signal.aborted) return;
        setDatos({ agents: lista, maquina });
        setAgente(anterior => lista.some(item => item.id === anterior) ? anterior : lista[0]?.id ?? "");
        setBackup(anterior => maquina.backups.some(item => item.id === anterior) ? anterior : maquina.backups[0]?.id ?? "");
        setCarga("lista");
      } catch {
        if (!signal.aborted) setCarga("error");
      }
    }
    void cargar();
    return () => controller.abort();
  }, [actualizar, idioma]);

  useEffect(() => {
    const elemento = dialogo.current;
    if (plan && elemento && !elemento.open) elemento.showModal();
    if (!plan && elemento?.open) {
      elemento.close();
      foco.current?.focus();
    }
  }, [plan]);

  const configuracion = datos?.agents.find(item => item.id === agente);
  const requiereModo = accion === "install" || (accion === "uninstall" && !configuracion?.configured);
  const requiereTier = (accion === "install" || accion === "permissions") && configuracion?.permissionTiers;
  const deshabilitada = accion === "restore" ? !backup
    : !configuracion || (accion === "permissions" && !configuracion.permissionTiers)
      || (accion === "reinstall" && !configuracion.configured);

  async function revisar() {
    setError("");
    setMensaje(undefined);
    setOcupada(true);
    try {
      const respuesta = await mutation("preview", {
        action: accion,
        ...(accion === "restore" ? { backupId: backup } : { agent: agente }),
        ...(requiereModo ? { mode: modo, ...(modo === "custom" ? { custom: componentes } : {}) } : {}),
        ...(requiereTier ? { tier } : {}),
      });
      if (!respuesta.ok) throw new Error("preview unavailable");
      setPlan(await respuesta.json() as Plan);
    } catch {
      setError(t("operacion.errorVista"));
    } finally {
      setOcupada(false);
    }
  }

  async function resolver(aplicar: boolean) {
    if (!plan || ocupada) return;
    setOcupada(true);
    setError("");
    try {
      const respuesta = await mutation(aplicar ? "apply" : "cancel", { id: plan.id });
      if (respuesta.status === 409) setMensaje({ status: "stale" });
      else if (!respuesta.ok) throw new Error("operation unavailable");
      else if (aplicar) {
        const resultado = await respuesta.json() as Resultado;
        if (!estados.includes(resultado.status)) throw new Error("unknown outcome");
        setMensaje(resultado);
        setActualizar(n => n + 1);
      }
    } catch {
      setError(t("operacion.errorConfirmar"));
    } finally {
      setPlan(undefined);
      setOcupada(false);
    }
  }

  const titulo = <p>{t("operacion.descripcion")}</p>;
  if (carga === "cargando") return <>{titulo}<EstadoCarga etiqueta={t("maquina.cargando")} /></>;
  if (carga !== "lista" || !datos) {
    return <>{titulo}<Aviso tono="error">{t("maquina.error")}</Aviso><Boton onClick={() => setActualizar(n => n + 1)}>{t("catalogo.reintentar")}</Boton></>;
  }

  const formatoFecha = new Intl.DateTimeFormat(idioma, { dateStyle: "short", timeStyle: "short" });
  return (
    <>
      {titulo}
      <div className={estilos.operacion}>
        <section className={estilos.tarjeta}>
          <h2>{t("operacion.agentes")}</h2>
          {datos.maquina.agents.length > 0 ? (
            <dl className={estilos.lista}>
              {datos.maquina.agents.map(item => (
                <div key={item.id}>
                  <dt>{item.name}</dt>
                  <dd>
                    <Insignia tono={item.configuration === "managed" || item.installed ? "ok" : "info"}>
                      {t(item.configuration === "managed" ? "operacion.configurado" : item.installed ? "maquina.instalado" : "maquina.noDetectado")}
                    </Insignia>
                  </dd>
                </div>
              ))}
            </dl>
          ) : <EstadoVacio titulo={t("maquina.sinAgentes")} />}
        </section>
        <section className={estilos.tarjeta}>
          <h2>{t("operacion.titulo")}</h2>
          <label>{t("operacion.accion")}
            <select value={accion} onChange={evento => setAccion(evento.target.value as Operacion)}>
              {acciones.map(item => <option key={item} value={item}>{t(`operacion.accion.${item}`)}</option>)}
            </select>
          </label>
          {accion === "restore" ? (
            <label>{t("operacion.backup")}
              <select value={backup} onChange={evento => setBackup(evento.target.value)}>
                {datos.maquina.backups.map(item => <option key={item.id} value={item.id}>{item.id} · {formatoFecha.format(new Date(item.createdAt))}</option>)}
              </select>
            </label>
          ) : (
            <label>{t("maquina.agente")}
              <select value={agente} onChange={evento => { setAgente(evento.target.value); setComponentes([]); setTier("balanceado"); }}>
                {datos.agents.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
              </select>
            </label>
          )}
          {requiereModo && (
            <label>{t("operacion.modo")}
              <select value={modo} onChange={evento => setModo(evento.target.value)}>
                <option value="lite">Lite</option><option value="full">Full</option>
                <option value="custom">{t("operacion.personalizado")}</option>
              </select>
            </label>
          )}
          {requiereModo && modo === "custom" && configuracion && (
            <fieldset className={estilos.componentes}>
              <legend>{t("operacion.componentes")}</legend>
              {configuracion.components.map(item => (
                <label key={item.id}>
                  <input type="checkbox" checked={componentes.includes(item.id)} onChange={evento => {
                    const checked = evento.target.checked;
                    setComponentes(actual => checked ? [...actual, item.id] : actual.filter(id => id !== item.id));
                  }} />
                  {item.name}
                </label>
              ))}
            </fieldset>
          )}
          {requiereTier && (
            <>
              <label>{t("operacion.permisos")}
                <select value={tier} onChange={evento => setTier(evento.target.value as (typeof tiers)[number])}>
                  {tiers.map(item => <option key={item} value={item}>{t(`operacion.tier.${item}`)}</option>)}
                </select>
              </label>
              {tier === "bypass" && <Aviso tono="atencion">{t("operacion.bypassAviso")}</Aviso>}
            </>
          )}
          {deshabilitada && <p>{t("operacion.noDisponible")}</p>}
          <Boton variante="primario" enCurso={ocupada} disabled={deshabilitada} onClick={event => { foco.current = event.currentTarget; void revisar(); }}>
            {t("operacion.revisar")}
          </Boton>
        </section>
      </div>
      {error && <Aviso tono="error">{error}</Aviso>}
      {mensaje && <Aviso tono={mensaje.status === "applied" ? "ok" : "atencion"}>
        {t(`operacion.estado.${mensaje.status}`)}
        {mensaje.rollback && <p>{t(`operacion.rollback.${mensaje.rollback}`)}</p>}
      </Aviso>}
      <dialog ref={dialogo} className={estilos.dialogo} aria-labelledby={dialogoTitulo} onCancel={evento => {
        evento.preventDefault();
        void resolver(false);
      }}>
        <h2 id={dialogoTitulo}>{t("operacion.vista")}</h2>
        {plan && (
          <>
            <p>{t(`operacion.accion.${accion}`)}</p>
            <ol>{plan.steps.map((step, index) => (
              <li key={index}>
                {t(step.stage === "prepare" ? "operacion.preparar" : "operacion.aplicarPaso")} · <code>{step.id}</code>
              </li>
            ))}</ol>
            <h3>{t("operacion.destinos")}</h3>
            <ul>{plan.targets.map((path, index) => <li key={index}><code>{path}</code></li>)}</ul>
            <p>{t("operacion.avisoCambios")}</p>
            {accion === "restore" && <p>{t("operacion.avisoRestaurar")}</p>}
            <div className={estilos.botones}>
              <Boton disabled={ocupada} onClick={() => void resolver(false)}>{t("operacion.cancelar")}</Boton>
              <Boton variante="primario" enCurso={ocupada} onClick={() => void resolver(true)}>{t("operacion.aplicar")}</Boton>
            </div>
          </>
        )}
      </dialog>
    </>
  );
}
