import { useEffect, useMemo, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EnlaceAccion, EstadoCarga, Insignia } from "../ui";
import { rutaProyecto } from "../shell/rutas";
import { IdentidadProyecto } from "./IdentidadProyecto";
import type { Proyecto } from "./proyectosApi";
import type { SesionTerminal, TamanoTerminal } from "./terminalApi";
import { medirTerminal, TerminalMedicion } from "./TerminalViewport";
import estilos from "./FundacionProyecto.module.css";

interface Fase {
  id: string;
  required: boolean;
  skill: string;
  purpose: string;
  requirements: string;
  variants: string[];
  action: string | null;
  status: string;
}
interface Cliente { id: string; name: string; launchable: boolean }
interface Fundacion {
  status: string;
  step?: string;
  version?: number;
  phases: Fase[];
  agents: Cliente[];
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
  const [intento, reintentar] = useState(0);
  const modal = useRef<HTMLDialogElement>(null);
  const medida = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const control = new AbortController();
    void api.leer(control.signal).then(
      vista => {
        if (control.signal.aborted) return;
        guardar(vista);
        guardarAgente(vista.agents.find(a => a.launchable)?.id ?? vista.agents[0]?.id ?? "");
      },
      () => { if (!control.signal.aborted) guardarError(true); },
    );
    return () => control.abort();
  }, [api, ruta, intento]);

  async function pedir(idFase: string, confirmado: boolean) {
    if (ocupado || !idFase || !agente) return;
    guardarOcupado(true);
    guardarFaseOcupada(idFase);
    guardarError(false);
    guardarCopia(undefined);
    try {
      const size = confirmado ? await medirTerminal(medida.current) : undefined;
      const resultado = await api.pedir(idFase, agente, confirmado, size);
      if (confirmado && resultado.session) {
        sessionStorage.setItem(`active-stack.terminal-selection.${project}`, resultado.session.id);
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
    const clave = `fundacion.phases.${id}`;
    return esClaveTexto(clave) ? t(clave) : id;
  }
  function estado(status: string) {
    const clave = `fundacion.states.${status}`;
    return esClaveTexto(clave) ? t(clave) : t("fundacion.states.unknown");
  }

  if (!datos) return error ? <><Aviso tono="error">{t("fundacion.error")}</Aviso><Boton onClick={() => {
    guardarError(false);
    reintentar(intento + 1);
  }}>{t("proyecto.reintentar")}</Boton></> : <EstadoCarga etiqueta={t("fundacion.loading")}/>;

  return <div className={estilos.marco}>
    {pedido?.launchable && <TerminalMedicion nodo={medida} />}
    <div className={estilos.fundacion}>
    <div className={estilos.encabezado}>
      <h2>{t("fundacion.fases")}</h2>
      <Campo como="select" etiqueta={t("fundacion.agente")} value={agente} onChange={event => guardarAgente(event.target.value)} disabled={ocupado}>
        {datos.agents.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </Campo>
    </div>
    {datos.status === "unsupported" && <Aviso tono="atencion">{t("fundacion.unsupported")}</Aviso>}
    {datos.status === "unavailable" && <Aviso tono="neutro">{t("fundacion.missing")}</Aviso>}
    {datos.status === "available" && datos.step === "done" && <Aviso tono="ok">
      {t("fundacion.completa")} <EnlaceAccion href={"#/" + rutaProyecto(project, "trabajo")}>{t("fundacion.trabajo")}</EnlaceAccion>
    </Aviso>}
    {error && <Aviso tono="error">{t("fundacion.error")}</Aviso>}
    <div className={estilos.fases}>
      {datos.phases.map(item => <section key={item.id} className={estilos.panel} aria-labelledby={`fase-${item.id}`}>
        <div className={estilos.fila}>
          <h3 id={`fase-${item.id}`}>{nombre(item.id)}</h3>
          <div className={estilos.insignias}>
            <span className={estilos.secundario}>{item.required ? t("fundacion.requerida") : t("fundacion.opcional")}</span>
            <Insignia tono={item.status === "done" || item.status === "reused" ? "ok"
              : item.status === "failed" ? "error" : "info"}>{estado(item.status)}</Insignia>
          </div>
        </div>
        {item.purpose && <p lang="en"><TextoFase texto={item.purpose} /></p>}
        {(item.requirements || item.skill || !!item.variants?.length) && <details className={estilos.detalles}>
          <summary>{t("fundacion.detalles")}</summary>
          <dl className={estilos.datos}>
            {item.requirements && <div><dt>{t("fundacion.requisitos")}</dt><dd lang="en"><TextoFase texto={item.requirements} /></dd></div>}
            {item.skill && <div><dt>{t("fundacion.skill")}</dt><dd><code>{item.skill}</code></dd></div>}
            {!!item.variants?.length && <div><dt>{t("fundacion.variantes")}</dt><dd className={estilos.variantes}>
              {item.variants.map(variante => <code key={variante}>{variante}</code>)}
            </dd></div>}
          </dl>
        </details>}
        {item.action ? <Boton disabled={!agente || (ocupado && faseOcupada !== item.id)} enCurso={faseOcupada === item.id}
          onClick={() => void pedir(item.id, false)}>{t("fundacion.revision")}</Boton>
          : item.id === "roadmap" && <p className={estilos.secundario}>{t("fundacion.nonStandalone")}</p>}
      </section>)}
    </div>
    <dialog ref={modal} className={estilos.dialogo} aria-labelledby="fundacion-pedido" onCancel={event => {
      if (ocupado) event.preventDefault();
    }}>
      <h2 id="fundacion-pedido">{t("fundacion.tituloPedido")}</h2>
      <IdentidadProyecto proyecto={proyecto} />
      <p>{nombre(fase)}</p>
      <p className={estilos.comando}><code>{pedido?.command}</code></p>
      {pedido && !pedido.launchable && <p>{t("fundacion.copyOnly")}</p>}
      {copia && <Aviso tono={copia}>{copia === "ok" ? t("fundacion.copiado") : t("fundacion.errorCopia")}</Aviso>}
      <div className={estilos.acciones}>
        <Boton onClick={() => modal.current?.close()} disabled={ocupado}>{t("accion.volver")}</Boton>
        <Boton onClick={() => void copiar()} disabled={ocupado}>{t("fundacion.copiar")}</Boton>
        {pedido?.launchable && <Boton variante="primario" enCurso={ocupado} onClick={() => void pedir(fase, true)}>{t("fundacion.terminal")}</Boton>}
      </div>
    </dialog>
    </div>
  </div>;
}
