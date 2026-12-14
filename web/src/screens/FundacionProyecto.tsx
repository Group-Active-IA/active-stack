import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EnlaceAccion, EstadoCarga, Insignia } from "../ui";
import { rutaProyecto } from "../shell/rutas";
import { IdentidadProyecto } from "./IdentidadProyecto";
import { PoliticaVisual } from "./PoliticaVisual";
import type { Proyecto } from "./proyectosApi";
import { chatAPI, ErrorInicioChat, type OpcionesInicioChat, type PerfilChat } from "../agents/chatApi";
import { terminalAPI, type SesionTerminal, type TamanoTerminal } from "./terminalApi";
import { medirTerminal, TerminalMedicion } from "./TerminalViewport";
import estilos from "./FundacionProyecto.module.css";

interface Artefacto { path: string; present: boolean; detail?: string }
interface Fase {
  id: string;
  required: boolean;
  skill: string;
  purpose: string;
  requirements: string;
  variants: string[];
  action: string | null;
  status: string;
  variant?: string;
  display?: string;
  blockedBy?: string[];
  artifacts?: Artefacto[];
  drift?: boolean;
  unrecorded?: boolean;
  requestable?: boolean;
  planned?: boolean;
}
interface Cliente { id: string; name: string; launchable: boolean }
interface Fundacion {
  status: string;
  step?: string;
  version?: number;
  phases: Fase[];
  agents: Cliente[];
  route?: "none" | "foundation";
  progress?: { requiredPresent: number; requiredTotal: number; optionalPresent: number; optionalTotal: number };
}
interface Pedido {
  command: string;
  launchable: boolean;
  session?: SesionTerminal;
}

function TextoFase({ texto }: { texto: string }) {
  return texto.split(/(`[^`]+`)/).map((parte, indice) => parte.startsWith("`") && parte.endsWith("`")
    ? <code key={indice}>{parte.slice(1, -1)}</code> : parte);
}

export function FundacionProyecto({ proyecto, enviar = fetch }: { proyecto: Proyecto; enviar?: typeof fetch }) {
  const { t } = useIdioma();
  const project = proyecto.id;
  const ruta = `/api/v1/projects/${encodeURIComponent(project)}/foundation`;
  const api = useMemo(() => ({
    leer: async (signal: AbortSignal) => {
      const response = await fetchAPI(ruta, { signal }, enviar);
      if (!response.ok) throw Error("foundation unavailable");
      return await response.json() as Fundacion;
    },
    pedir: async (phase: string, agent: string, confirmed: boolean, size?: TamanoTerminal) => {
      const response = await fetchAPI(ruta, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phase, agent, confirmed, ...size }),
      }, enviar);
      if (!response.ok) throw Error("phase request unavailable");
      return await response.json() as Pedido;
    },
  }), [ruta, enviar]);

  const [datos, guardar] = useState<Fundacion | null>(null);
  const [fase, guardarFase] = useState("");
  const [agente, guardarAgente] = useState("");
  const [pedido, guardarPedido] = useState<Pedido | null>(null);
  const [ocupado, guardarOcupado] = useState(false);
  const [error, guardarError] = useState(false);
  const [copia, guardarCopia] = useState<"ok" | "error">();
  const [faseOcupada, guardarFaseOcupada] = useState("");
  const [perfilesChat, guardarPerfilesChat] = useState<Record<string, PerfilChat>>({});
  const [falloChat, guardarFalloChat] = useState<string>();
  const [confirmarHooks, guardarConfirmarHooks] = useState(false);
  const [intento, reintentar] = useState(0);
  const modal = useRef<HTMLDialogElement>(null);
  const medida = useRef<HTMLDivElement>(null);
  const claveRecordatorio = `active-stack.fundacion.pedidos.${project}`;
  const [pedidas, guardarPedidas] = useState<Record<string, string>>(() => {
    try { return JSON.parse(sessionStorage.getItem(claveRecordatorio) ?? "{}") as Record<string, string>; } catch { return {}; }
  });

  useEffect(() => {
    const control = new AbortController();
    void terminalAPI.listar(project, control.signal).then(
      datos => { if (!control.signal.aborted) guardarPerfilesChat(datos.chatDrivers ?? {}); },
      () => { /* sin chat disponible: queda la terminal */ },
    );
    return () => control.abort();
  }, [project]);

  const releer = useCallback(() => reintentar(n => n + 1), []);
  useEffect(() => {
    const control = new AbortController();
    void api.leer(control.signal).then(
      vista => {
        if (control.signal.aborted) return;
        guardar(vista);
        guardarAgente(actual => actual && vista.agents.some(a => a.id === actual) ? actual
          : vista.agents.find(a => a.launchable)?.id ?? vista.agents[0]?.id ?? "");
      },
      () => { if (!control.signal.aborted) guardarError(true); },
    );
    return () => control.abort();
  }, [api, ruta, intento]);
  // La verdad está en el archivo de estado: se relee al volver a esta ventana.
  useEffect(() => {
    window.addEventListener("focus", releer);
    return () => window.removeEventListener("focus", releer);
  }, [releer]);

  async function pedir(idFase: string, confirmado: boolean) {
    if (ocupado || !idFase || !agente) return;
    guardarOcupado(true);
    guardarFaseOcupada(idFase);
    guardarError(false);
    guardarCopia(undefined);
    guardarFalloChat(undefined);
    guardarConfirmarHooks(false);
    try {
      const size = confirmado ? await medirTerminal(medida.current) : undefined;
      const resultado = await api.pedir(idFase, agente, confirmado, size);
      if (confirmado && resultado.session) {
        sessionStorage.setItem(`active-stack.terminal-selection.${project}`, resultado.session.id);
        const siguientes = { ...pedidas, [idFase]: resultado.session.id };
        guardarPedidas(siguientes);
        sessionStorage.setItem(claveRecordatorio, JSON.stringify(siguientes));
        modal.current?.close();
        window.location.hash = "#/" + rutaProyecto(project, "sesiones");
      } else {
        guardarFase(idFase);
        guardarPedido(resultado);
        if (!modal.current?.open) modal.current?.showModal();
      }
    } catch {
      modal.current?.close();
      guardarError(true);
    } finally {
      guardarOcupado(false);
      guardarFaseOcupada("");
    }
  }

  async function abrirEnChat(opciones?: OpcionesInicioChat) {
    if (!pedido || ocupado || !agente) return;
    guardarOcupado(true);
    guardarFalloChat(undefined);
    guardarConfirmarHooks(false);
    try {
      const { id } = await chatAPI.iniciar(project, agente, "current", false, undefined, undefined, undefined, opciones);
      sessionStorage.setItem(`active-stack.chat-inicial.${project}`, JSON.stringify({ id, texto: pedido.command }));
      const siguientes = { ...pedidas, [fase]: id };
      guardarPedidas(siguientes);
      sessionStorage.setItem(claveRecordatorio, JSON.stringify(siguientes));
      modal.current?.close();
      window.location.hash = "#/" + rutaProyecto(project, "sesiones") + "?chat=" + encodeURIComponent(id);
    } catch (e) {
      const razon = e instanceof ErrorInicioChat ? e.razon : "agent_start";
      if (razon === "confirm_hooks") { guardarConfirmarHooks(true); return; }
      const clave = `sesiones.causasChat.${razon}`;
      guardarFalloChat(esClaveTexto(clave) ? t(clave) : t("sesiones.causasChat.agent_start"));
    } finally {
      guardarOcupado(false);
    }
  }

  async function copiar() {
    if (!pedido) return;
    try {
      await navigator.clipboard.writeText(pedido.command);
      guardarCopia("ok");
    } catch {
      guardarCopia("error");
    }
  }

  function nombre(id: string) {
    if (id === "init") return t("fundacion.montar");
    const clave = `fundacion.phases.${id}`;
    return esClaveTexto(clave) ? t(clave) : id;
  }
  function estado(item: Fase) {
    const clave = `fundacion.display.${item.display ?? "unknown"}`;
    return esClaveTexto(clave) ? t(clave) : t("fundacion.states.unknown");
  }
  function tono(item: Fase) {
    switch (item.display) {
      case "present": case "reused": return "ok";
      case "failed": return "error";
      case "blocked": case "unsupported": case "waiting": return "atencion";
      case "in_progress": return "info";
      default: return "neutro";
    }
  }
  function textoAccion(item: Fase) {
    if (item.display === "in_progress") return t("fundacion.retomar");
    if (item.display === "failed") return t("fundacion.reintentar");
    if (item.display === "skipped" || item.display === "deferred") return t("fundacion.pedirIgual");
    return t("fundacion.pedir");
  }
  function descripcion(item: Fase) {
    const clave = `fundacion.desc.${item.id}`;
    return esClaveTexto(clave) ? { texto: t(clave), ingles: false } : { texto: item.purpose, ingles: true };
  }
  function requisitos(item: Fase) {
    const clave = `fundacion.req.${item.id}`;
    return esClaveTexto(clave) ? { texto: t(clave), ingles: false } : { texto: item.requirements, ingles: true };
  }

  if (!datos) return error ? <><Aviso tono="error">{t("fundacion.error")}</Aviso><Boton onClick={() => {
    guardarError(false);
    reintentar(intento + 1);
  }}>{t("proyecto.reintentar")}</Boton></> : <EstadoCarga etiqueta={t("fundacion.loading")}/>;

  const sinFundacion = datos.route === "none" || datos.status === "unavailable" || datos.status === "missing";
  const progreso = datos.progress;
  return <div className={estilos.marco}>
    {pedido?.launchable && <TerminalMedicion nodo={medida} />}
    <div className={estilos.fundacion}>
    <div className={estilos.encabezado}>
      <div>
        <h2>{t("fundacion.fases")}</h2>
        <p className={estilos.fuente}>{datos.status === "available"
          ? t("fundacion.fuente", String(datos.version ?? "?"), datos.step ?? "—") : t("fundacion.sinRegistro")}</p>
      </div>
      <div className={estilos.controles}>
        <Campo como="select" etiqueta={t("fundacion.agente")} value={agente} onChange={event => guardarAgente(event.target.value)} disabled={ocupado}>
          {datos.agents.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
        </Campo>
        <Boton onClick={releer} disabled={ocupado}>{t("fundacion.actualizar")}</Boton>
      </div>
    </div>
    {datos.status === "unsupported" && <Aviso tono="atencion">{t("fundacion.unsupported")}</Aviso>}
    {sinFundacion && <section className={estilos.ruta} aria-labelledby="fundacion-ruta">
      <h3 id="fundacion-ruta">{t("fundacion.sinRegistro")}</h3>
      <p>{t("fundacion.rutaExplicacion")}</p>
      <div className={estilos.opcionesRuta}>
        <div className={estilos.tarjeta}>
          <h4>{t("fundacion.rutaDirecta")}</h4>
          <p>{t("fundacion.rutaDirectaDetalle")}</p>
          <EnlaceAccion href={"#/" + rutaProyecto(project, "sesiones")}>{t("fundacion.irSesiones")}</EnlaceAccion>
        </div>
        <div className={estilos.tarjeta}>
          <h4>{t("fundacion.montar")}</h4>
          <p>{t("fundacion.montarDetalle")}</p>
          <Boton variante="primario" disabled={!agente || ocupado} enCurso={faseOcupada === "init"}
            onClick={() => void pedir("init", false)}>{t("fundacion.pedirInit")}</Boton>
        </div>
      </div>
    </section>}
    {datos.status === "available" && datos.step === "done" && <Aviso tono="ok">
      {t("fundacion.completa")} <EnlaceAccion href={"#/" + rutaProyecto(project, "trabajo")}>{t("fundacion.trabajo")}</EnlaceAccion>
    </Aviso>}
    {progreso && !sinFundacion && <div className={estilos.progreso} role="group" aria-label={t("fundacion.progreso")}>
      <span>{t("fundacion.obligatorias", String(progreso.requiredPresent), String(progreso.requiredTotal))}</span>
      <progress max={progreso.requiredTotal || 1} value={progreso.requiredPresent} aria-label={t("fundacion.progreso")} />
      <span className={estilos.secundario}>{t("fundacion.opcionales", String(progreso.optionalPresent), String(progreso.optionalTotal))}</span>
    </div>}
    {error && <Aviso tono="error">{t("fundacion.error")}</Aviso>}
    {!sinFundacion && <p className={estilos.secundario}>{t("fundacion.notaCentrales")}</p>}
    <ol className={`${estilos.fases} ${sinFundacion ? estilos.gris : ""}`}>
      {datos.phases.map((item, indice) => {
        const desc = descripcion(item);
        const req = requisitos(item);
        const idEstado = `estado-fase-${item.id}`;
        const accion = !sinFundacion && item.action && datos.status === "available";
        return <li key={item.id}><section className={estilos.panel} aria-labelledby={`fase-${item.id}`}>
          <div className={estilos.fila}>
            <h3 id={`fase-${item.id}`}><span className={estilos.numero} aria-hidden="true">{indice + 1}</span>{nombre(item.id)}</h3>
            <div className={estilos.insignias}>
              <span className={estilos.secundario}>{item.required ? t(item.id === "task-management" ? "fundacion.decisionObligatoria" : "fundacion.requerida") : t("fundacion.opcional")}</span>
              {item.planned === false && <span className={estilos.secundario}>{t("fundacion.fueraDelPlan")}</span>}
              <Insignia tono={tono(item)}>{estado(item)}</Insignia>
            </div>
          </div>
          {item.variant && <p className={estilos.secundario}>{t("fundacion.variante")}: <code>{item.variant}</code></p>}
          {desc.texto && <p lang={desc.ingles ? "en" : undefined}><TextoFase texto={desc.texto} /></p>}
          {!!item.artifacts?.length && <ul className={estilos.artefactos} aria-label={t("fundacion.artefactos")}>
            {item.artifacts.map(a => <li key={a.path}>
              <span aria-hidden="true">{a.present ? "✓" : "✗"}</span>
              <code>{a.path}</code>{a.detail && <span className={estilos.secundario}> {a.detail}</span>}
              <span className={estilos.oculto}>{a.present ? t("fundacion.presente") : t("fundacion.falta")}</span>
            </li>)}
          </ul>}
          {item.display === "blocked" && !!item.blockedBy?.length && <p className={estilos.necesita} id={idEstado}>
            {t("fundacion.necesita", item.blockedBy.map(nombre).join(", "))}
          </p>}
          {item.drift && <Aviso tono="atencion">{t("fundacion.deriva")}</Aviso>}
          {item.unrecorded && <Aviso tono="info">{t("fundacion.sinRegistrar")}</Aviso>}
          {item.display === "in_progress" && <p className={estilos.secundario}>{t("fundacion.advertenciaCurso")}</p>}
          {pedidas[item.id] && <p className={estilos.secundario}>{t("fundacion.pedida")} <EnlaceAccion href={"#/" + rutaProyecto(project, "sesiones")}>{t("fundacion.verSesion")}</EnlaceAccion></p>}
          {(req.texto || item.skill || !!item.variants?.length) && <details className={estilos.detalles}>
            <summary>{t("fundacion.detalles")}</summary>
            <dl className={estilos.datos}>
              {req.texto && <div><dt>{t("fundacion.requisitos")}</dt><dd lang={req.ingles ? "en" : undefined}><TextoFase texto={req.texto} /></dd></div>}
              {item.skill && <div><dt>{t("fundacion.skill")}</dt><dd><code>{item.skill}</code></dd></div>}
              {!!item.variants?.length && <div><dt>{t("fundacion.variantes")}</dt><dd className={estilos.variantes}>
                {item.variants.map(variante => <code key={variante}>{variante}</code>)}
              </dd></div>}
            </dl>
          </details>}
          {accion ? <Boton disabled={!agente || !item.requestable || (ocupado && faseOcupada !== item.id)}
            aria-describedby={item.display === "blocked" ? idEstado : undefined} enCurso={faseOcupada === item.id}
            onClick={() => void pedir(item.id, false)}>{textoAccion(item)}</Boton>
            : item.id === "roadmap" && !sinFundacion && <p className={estilos.secundario}>{t("fundacion.nonStandalone")}</p>}
        </section></li>;
      })}
    </ol>
    {!sinFundacion && <PoliticaVisual projectId={project} />}
    <dialog ref={modal} className={estilos.dialogo} aria-labelledby="fundacion-pedido" onCancel={event => {
      if (ocupado) event.preventDefault();
    }}>
      <h2 id="fundacion-pedido">{t("fundacion.tituloPedido")}</h2>
      <IdentidadProyecto proyecto={proyecto} />
      <p>{nombre(fase)}</p>
      <p className={estilos.comando}><code>{pedido?.command}</code></p>
      <p className={estilos.secundario}>{t("fundacion.sinEscribir")}</p>
      {pedido?.launchable && perfilesChat[agente]?.chat && <p className={estilos.secundario}>{t("fundacion.chatDetalle")}</p>}
      {pedido && !pedido.launchable && <p>{t("fundacion.copyOnly")}</p>}
      {falloChat && <Aviso tono="error">{falloChat}</Aviso>}
      {confirmarHooks && <>
        <Aviso tono="atencion">{t("sesiones.hooksConfirmar")}</Aviso>
        <div className={estilos.acciones}>
          <Boton variante="primario" disabled={ocupado} onClick={() => void abrirEnChat({ confirmHooks: true })}>{t("sesiones.hooksConfirmarSi")}</Boton>
          <Boton disabled={ocupado} onClick={() => void abrirEnChat({ hooks: false })}>{t("sesiones.hooksConfirmarNo")}</Boton>
        </div>
      </>}
      {copia && <Aviso tono={copia}>{copia === "ok" ? t("fundacion.copiado") : t("fundacion.errorCopia")}</Aviso>}
      <div className={estilos.acciones}>
        <Boton onClick={() => modal.current?.close()} disabled={ocupado}>{t("accion.volver")}</Boton>
        <Boton onClick={() => void copiar()} disabled={ocupado}>{t("fundacion.copiar")}</Boton>
        {pedido?.launchable && perfilesChat[agente]?.chat && !confirmarHooks && <Boton variante="primario" enCurso={ocupado} onClick={() => void abrirEnChat()}>{t("fundacion.chat")}</Boton>}
        {pedido?.launchable && <Boton variante={perfilesChat[agente]?.chat ? undefined : "primario"} enCurso={ocupado} onClick={() => void pedir(fase, true)}>{t("fundacion.terminal")}</Boton>}
      </div>
    </dialog>
    </div>
  </div>;
}
