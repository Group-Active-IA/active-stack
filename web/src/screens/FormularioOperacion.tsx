import { useEffect, useId, useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo } from "../ui";
import { type Backup } from "./datosMaquina";
import {
  consultarResultado, enviarOperacion, leerResultado, niveles, operaciones,
  type AgenteOperacion, type Nivel, type Operacion, type Plan, type Resultado,
} from "./datosOperaciones";
import { VistaPreviaOperacion, type Vista } from "./VistaPreviaOperacion";
import estilos from "./OperacionesMaquina.module.css";

export type ContextoOperacion =
  | { accion: "install" | "reinstall" | "uninstall" | "permissions"; agente: AgenteOperacion }
  | { accion: "backup" | "skills" }
  | { accion: "restore" | "rename"; backup: Backup };

type Desenlace = { vista: Vista; resultado: Resultado };

type Props = {
  agentes: AgenteOperacion[];
  backups: Backup[];
  contexto?: ContextoOperacion;
  actualizar: () => void;
  cerrar?: () => void;
  devolverFoco?: () => void;
  bloquear?: (valor: boolean) => void;
};

const nombreValido = (nombre: string) => nombre.trim() !== "" && !/\p{Cc}/u.test(nombre);

export function FormularioOperacion({ agentes, backups, contexto, actualizar, cerrar, devolverFoco, bloquear }: Props) {
  const { t, idioma } = useIdioma();
  const [agenteID, setAgente] = useState(contexto ? "" : agentes[0]?.id ?? "");
  const [accionLibre, setAccion] = useState<Operacion>("install");
  const [modo, setModo] = useState("lite");
  const [tier, setTier] = useState<Nivel>("balanceado");
  const [componentes, setComponentes] = useState<string[]>([]);
  const backupContexto = contexto && "backup" in contexto ? contexto.backup : undefined;
  const [backupID, setBackup] = useState(backups[0]?.id ?? "");
  const [nombre, setNombre] = useState(backupContexto?.description ?? "");
  const [vista, setVista] = useState<Vista>();
  const [ocupada, setOcupada] = useState(false);
  const [desenlace, setDesenlace] = useState<Desenlace>();
  const [pendiente, setPendiente] = useState<Vista>();
  const [enVerificacion, setEnVerificacion] = useState(false);
  const [error, setError] = useState("");
  const titulo = useRef<HTMLHeadingElement>(null);
  const foco = useRef<HTMLButtonElement>(null);
  const solicitudActiva = useRef(false);
  const lecturaResultado = useRef<AbortController>(undefined);
  const idTitulo = useId();

  useEffect(() => {
    if (contexto) titulo.current?.focus();
    return () => lecturaResultado.current?.abort();
  }, [contexto]);

  const accion = contexto?.accion ?? accionLibre;
  const agente = contexto && "agente" in contexto ? contexto.agente : agentes.find(item => item.id === agenteID);
  const backup = backupContexto ?? backups.find(item => item.id === backupID);
  const actuaSobreBackup = accion === "restore" || accion === "rename";
  const global = accion === "skills";
  const seleccionAgente = !actuaSobreBackup && !global && (!contexto || accion === "backup");
  const requiereModo = accion === "install" || (accion === "uninstall" && !agente?.configured);
  const requiereTier = (accion === "install" || accion === "permissions") && agente?.permissionTiers;
  const noDisponible = global ? false : actuaSobreBackup ? !backup
    : !agente || (accion === "permissions" && !agente.permissionTiers) || (accion === "reinstall" && !agente.configured);
  const nombreInvalido = accion === "rename" && !nombreValido(nombre);
  const completada = !!contexto && (desenlace?.resultado.status === "applied" || desenlace?.resultado.status === "degraded");
  const formularioBloqueado = ocupada || !!pendiente || completada;
  const tituloPanel = accion === "install" ? t("operacion.instalacion") : t(`operacion.accion.${accion}`);

  function iniciar() {
    if (solicitudActiva.current) return false;
    solicitudActiva.current = true;
    setOcupada(true);
    return true;
  }

  function terminar() {
    solicitudActiva.current = false;
    setOcupada(false);
  }

  async function revisar() {
    if (noDisponible || nombreInvalido || pendiente || completada || !iniciar()) return;
    setError("");
    setDesenlace(undefined);
    try {
      const respuesta = await enviarOperacion("preview", {
        action: accion,
        ...(actuaSobreBackup ? { backupId: backup?.id } : global ? {} : { agent: agente?.id }),
        ...(accion === "rename" ? { name: nombre.trim() } : {}),
        ...(requiereModo ? { mode: modo, ...(modo === "custom" ? { custom: componentes } : {}) } : {}),
        ...(requiereTier ? { tier } : {}),
      });
      if (!respuesta.ok) {
        setError(t(respuesta.status === 409 ? "operacion.errorConflicto" : "operacion.errorVista"));
        return;
      }
      const plan = await respuesta.json() as Plan;
      setVista({
        plan,
        accion,
        entidad: global ? t("operacion.entidad.maquina")
          : actuaSobreBackup
            ? (accion === "restore" && plan.name) || backup?.description || backup?.id || ""
            : agente?.name ?? "",
        idBackup: actuaSobreBackup ? backup?.id : undefined,
        agente: actuaSobreBackup ? undefined : agente,
      });
    } catch {
      setError(t("operacion.errorVista"));
    } finally {
      terminar();
    }
  }

  function recibir(vistaRevisada: Vista, resultado: Resultado) {
    setDesenlace({ vista: vistaRevisada, resultado });
    setPendiente(resultado.status === "indeterminate" ? vistaRevisada : undefined);
    bloquear?.(resultado.status === "indeterminate");
    actualizar();
  }

  async function verificar(vistaRevisada: Vista) {
    if (lecturaResultado.current) return;
    const controlador = new AbortController();
    lecturaResultado.current = controlador;
    setEnVerificacion(true);
    try {
      const respuesta = await consultarResultado(vistaRevisada.plan.id, controlador.signal);
      if (respuesta.status === 200) recibir(vistaRevisada, await leerResultado(respuesta));
      else if (respuesta.status === 202) {
        setDesenlace(undefined);
        actualizar();
      }
      else recibir(vistaRevisada, { status: "indeterminate" });
    } catch {
      if (!controlador.signal.aborted) recibir(vistaRevisada, { status: "indeterminate" });
    } finally {
      if (!controlador.signal.aborted) setEnVerificacion(false);
      lecturaResultado.current = undefined;
    }
  }

  async function resolver(aplicar: boolean) {
    if (!vista || !iniciar()) return;
    setError("");
    if (aplicar) bloquear?.(true);
    const vistaRevisada = vista;
    try {
      const respuesta = await enviarOperacion(aplicar ? "apply" : "cancel", { id: vistaRevisada.plan.id });
      if (respuesta.status === 409) recibir(vistaRevisada, { status: "stale" });
      else if (!respuesta.ok) throw new Error("Operation unavailable");
      else if (aplicar) recibir(vistaRevisada, await leerResultado(respuesta));
    } catch {
      if (aplicar) {
        setPendiente(vistaRevisada);
        actualizar();
        void verificar(vistaRevisada);
      } else {
        setError(t("operacion.errorCancelar"));
      }
    } finally {
      setVista(undefined);
      terminar();
    }
  }

  const fecha = new Intl.DateTimeFormat(idioma, { dateStyle: "short", timeStyle: "short" });

  return (
    <section className={estilos.tarjeta} aria-labelledby={idTitulo} onKeyDown={evento => {
      if (evento.key === "Escape" && !vista && !ocupada && !pendiente && cerrar) {
        evento.preventDefault();
        cerrar();
      }
    }}>
      <h2 id={idTitulo} ref={titulo} tabIndex={contexto ? -1 : undefined}>
        {contexto ? tituloPanel : t("operacion.titulo")}
      </h2>
      {contexto && (agente || backup) && accion !== "backup" && <p>{agente?.name ?? (backup?.description || backup?.id)}</p>}
      {!contexto && (
        <Campo como="select" etiqueta={t("operacion.accion")} value={accion} disabled={formularioBloqueado}
          onChange={evento => {
            const nuevaAccion = evento.target.value as Operacion;
            setAccion(nuevaAccion);
            if (nuevaAccion === "backup") setAgente("");
          }}>
          {operaciones.filter(item => item !== "rename").map(item => <option key={item} value={item}>{t(`operacion.accion.${item}`)}</option>)}
        </Campo>
      )}
      {seleccionAgente && (
        <Campo como="select" etiqueta={t("maquina.agente")} value={agenteID} disabled={formularioBloqueado}
          onChange={evento => { setAgente(evento.target.value); setComponentes([]); setTier("balanceado"); }}>
          <option value="">{t("operacion.elegirAgente")}</option>
          {agentes.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
        </Campo>
      )}
      {!contexto && accion === "restore" && (
        <Campo como="select" etiqueta={t("operacion.backup")} value={backupID} disabled={formularioBloqueado}
          onChange={evento => setBackup(evento.target.value)}>
          <option value="">{t("operacion.elegirBackup")}</option>
          {backups.map(item => <option key={item.id} value={item.id}>
            {item.description || item.id} · {fecha.format(new Date(item.createdAt))}
          </option>)}
        </Campo>
      )}
      {accion === "backup" && <p>{t("operacion.alcanceBackup")}</p>}
      {accion === "skills" && <p>{t("operacion.alcanceSkills")}</p>}
      {accion === "install" && <p>{t("operacion.alcanceInstalar")}</p>}
      {accion === "reinstall" && <p>{t("operacion.alcanceReinstalar")}</p>}
      {accion === "uninstall" && <p>{t("operacion.alcanceDesinstalar")}</p>}
      {accion === "rename" && (
        <>
          <Campo etiqueta={t("operacion.nombreNuevo")} value={nombre} disabled={formularioBloqueado}
            aria-invalid={nombreInvalido && nombre.length > 0} onChange={evento => setNombre(evento.target.value)} />
          <p>{t("operacion.alcanceRenombrar")}</p>
          {nombreInvalido && nombre.length > 0 && <Aviso tono="error">{t("operacion.nombreInvalido")}</Aviso>}
        </>
      )}
      {requiereModo && (
        <Campo como="select" etiqueta={t("operacion.modo")} value={modo} disabled={formularioBloqueado}
          onChange={evento => setModo(evento.target.value)}>
          <option value="lite">Lite</option><option value="full">Full</option>
          <option value="custom">{t("operacion.personalizado")}</option>
        </Campo>
      )}
      {requiereModo && modo === "custom" && agente && (
        <fieldset className={estilos.componentes} disabled={formularioBloqueado}>
          <legend>{t("operacion.componentes")}</legend>
          {agente.components.map(item => (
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
          <Campo como="select" etiqueta={t("operacion.permisos")} value={tier} disabled={formularioBloqueado}
            onChange={evento => setTier(evento.target.value as Nivel)}>
            {niveles.map(item => <option key={item} value={item}>{t(`operacion.tier.${item}`)}</option>)}
          </Campo>
          {tier === "bypass" && <Aviso tono="atencion">{t("operacion.bypassAviso")}</Aviso>}
        </>
      )}
      {noDisponible && <p>{t("operacion.noDisponible")}</p>}
      <div className={estilos.botones}>
        {cerrar && <Boton disabled={ocupada || (!!pendiente && !desenlace) || enVerificacion}
          onClick={cerrar}>{t("operacion.cerrarPanel")}</Boton>}
        <Boton ref={foco} variante="primario" enCurso={ocupada && !vista} disabled={noDisponible || nombreInvalido || !!pendiente || completada}
          onClick={() => void revisar()}>{t("operacion.revisar")}</Boton>
      </div>
      {error && <Aviso tono="error">{error}</Aviso>}
      {desenlace && (
        <Aviso tono={desenlace.resultado.status === "applied" ? "ok" : "atencion"}>
          <strong>{t(`operacion.accion.${desenlace.vista.accion}`)} · {desenlace.vista.entidad}</strong>
          <p>{t(`operacion.estado.${desenlace.resultado.status}`)}</p>
          {desenlace.resultado.rollback && <p>{t(`operacion.rollback.${desenlace.resultado.rollback}`)}</p>}
          {desenlace.resultado.backupId && <p>{t("operacion.backupID")} <code>{desenlace.resultado.backupId}</code></p>}
          {desenlace.resultado.recoveryId && <p>{t("operacion.recuperacionID")} <code>{desenlace.resultado.recoveryId}</code></p>}
        </Aviso>
      )}
      {pendiente && (
        <div>
          {!desenlace && <Aviso tono="info">{t("operacion.resultadoEnCurso")}</Aviso>}
          <Boton enCurso={enVerificacion} onClick={() => void verificar(pendiente)}>{t("operacion.consultarResultado")}</Boton>
        </div>
      )}
      <VistaPreviaOperacion vista={vista} ocupada={ocupada} resolver={aplicar => void resolver(aplicar)}
        devolverFoco={devolverFoco ?? (() => foco.current?.focus())} />
    </section>
  );
}
