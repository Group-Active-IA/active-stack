import { useEffect, useId, useRef } from "react";
import { type ClaveTexto } from "../i18n/es";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga } from "../ui";
import { type AgenteOperacion, type Operacion, type Plan } from "./datosOperaciones";
import estilos from "./OperacionesMaquina.module.css";

export type Vista = { plan: Plan; accion: Operacion; entidad: string; idBackup?: string; agente?: AgenteOperacion };

const pasos = new Map<string, ClaveTexto>([
  ["snapshot", "operacion.paso.snapshot"],
  ["uninstall-snapshot", "operacion.paso.snapshot"],
  ["verify-hook", "operacion.paso.verify"],
  ["receipt:update", "operacion.paso.receipt"],
  ["backup:create", "operacion.paso.create"],
  ["skills:refresh", "operacion.paso.skills"],
  ["backup:rename", "operacion.paso.rename"],
  ["backup:restore", "operacion.paso.restore"],
  ["restore-from-backup", "operacion.paso.restore"],
  ["permissions-removal:permissions", "operacion.paso.keepPermissions"],
]);

const familias = new Map<string, ClaveTexto>([
  ["external", "operacion.paso.external"],
  ["config", "operacion.paso.config"],
  ["skill", "operacion.paso.skill"],
  ["command", "operacion.paso.command"],
  ["permissions", "operacion.paso.permissions"],
  ["marker", "operacion.paso.remove"],
  ["skill-removal", "operacion.paso.remove"],
  ["command-removal", "operacion.paso.remove"],
  ["permissions-removal", "operacion.paso.keepPermissions"],
]);

type Props = {
  vista: Vista | undefined;
  ocupada: boolean;
  resolver: (aplicar: boolean) => void;
  devolverFoco: () => void;
};

export function VistaPreviaOperacion({ vista, ocupada, resolver, devolverFoco }: Props) {
  const { t, idioma } = useIdioma();
  const cancelar = useRef<HTMLButtonElement>(null);
  const dialogo = useRef<HTMLDialogElement>(null);
  const idDialogo = useId();
  const idAccion = useId();
  const idPasos = useId();
  const idDestinos = useId();

  useEffect(() => {
    const elemento = dialogo.current;
    if (vista && elemento && !elemento.open) {
      elemento.showModal();
      cancelar.current?.focus({ preventScroll: true });
    }
    if (!vista && elemento?.open) {
      elemento.close();
      devolverFoco();
    }
  }, [vista, devolverFoco]);

  function nombreComponente(id: string) {
    return vista?.agente?.components.find(item => item.id === id)?.name ?? id;
  }

  function detallePaso({ id, stage }: Plan["steps"][number]) {
    const nombre = pasos.get(id);
    if (nombre) return t(nombre);
    const separador = id.indexOf(":");
    const familia = familias.get(id.slice(0, separador));
    if (familia) return <>{t(familia)} · {nombreComponente(id.slice(separador + 1))}</>;
    return <>{t(stage === "prepare" ? "operacion.preparar" : "operacion.aplicarPaso")} · <code>{id}</code></>;
  }

  const plan = vista?.plan;
  const destructiva = vista?.accion === "restore" || vista?.accion === "uninstall";
  const fecha = new Intl.DateTimeFormat(idioma, { dateStyle: "short", timeStyle: "short" });
  const vencimiento = plan?.expiresAt && Number.isFinite(Date.parse(plan.expiresAt))
    ? fecha.format(new Date(plan.expiresAt)) : undefined;

  return (
    <dialog ref={dialogo} className={estilos.dialogo} aria-labelledby={idDialogo} onCancel={evento => {
      evento.preventDefault();
      resolver(false);
    }}>
      <header className={estilos.encabezadoVista}>
        <h2 id={idDialogo}>{t("operacion.vista")}</h2>
        {vista && <h3 id={idAccion}>{t(`operacion.accion.${vista.accion}`)} · {vista.entidad}</h3>}
      </header>
      {vista && plan && (
        <>
          <section className={estilos.contenidoVista} aria-labelledby={idAccion} tabIndex={0}>
            {vista.idBackup && <p>{t("operacion.backupID")} <code>{vista.idBackup}</code></p>}
            {vista.accion === "rename" && plan.name && <dl className={estilos.resumen}>
              <dt>{t("operacion.nombreAnterior")}</dt><dd>{plan.previousName || vista.entidad}</dd>
              <dt>{t("operacion.nombreNuevo")}</dt><dd>{plan.name}</dd>
            </dl>}
            {(plan.mode || plan.tier || !!plan.custom?.length) && <dl className={estilos.resumen}>
              {plan.mode && <><dt>{t("operacion.modo")}</dt><dd>{plan.mode === "custom" ? t("operacion.personalizado") : plan.mode === "full" ? "Full" : "Lite"}</dd></>}
              {plan.tier && <><dt>{t("operacion.permisos")}</dt><dd>{t(`operacion.tier.${plan.tier}`)}</dd></>}
              {!!plan.custom?.length && <><dt>{t("operacion.componentes")}</dt><dd>{plan.custom.map(nombreComponente).join(", ")}</dd></>}
            </dl>}
            {plan.tier === "bypass" && <Aviso tono="atencion">{t("operacion.bypassAviso")}</Aviso>}
            {vista.accion === "restore" && <Aviso tono="atencion">{t("operacion.avisoRestaurar")}</Aviso>}
            {vista.accion === "uninstall" && <Aviso tono="atencion">{t("operacion.alcanceDesinstalar")}</Aviso>}
            {plan.steps.length > 0 && <section className={estilos.bloqueVista} aria-labelledby={idPasos}>
              <h4 id={idPasos}>{t("operacion.pasosPlan")}</h4>
              <ol>{plan.steps.map((paso, indice) => <li key={indice}>{detallePaso(paso)}</li>)}</ol>
            </section>}
            {!!(plan.restoreTargets?.length || plan.targets?.length) && <section className={estilos.bloqueVista} aria-labelledby={idDestinos}>
              <h4 id={idDestinos}>{t("operacion.destinos")}</h4>
              {plan.restoreTargets?.length ? <ul>{plan.restoreTargets.map(item => (
                <li key={item.path} className={estilos.destinoRestauracion}>
                  <span className={item.action === "remove" ? estilos.retirarDestino : estilos.reemplazarDestino}>{t(`operacion.destino.${item.action}`)}</span>
                  <code>{item.path}</code>
                </li>
              ))}</ul> : <ul>{plan.targets.map(path => <li key={path}><code>{path}</code></li>)}</ul>}
            </section>}
            {vista.accion === "rename" && <p>{t("operacion.alcanceRenombrar")}</p>}
            {(vista.accion === "install" || vista.accion === "reinstall" || vista.accion === "uninstall" || vista.accion === "permissions")
              && <p>{t("operacion.avisoCambios")}</p>}
          </section>
          <footer className={estilos.pieVista}>
            {vencimiento && <p>{t("operacion.vencimiento")} <time dateTime={plan.expiresAt}>{vencimiento}</time></p>}
            {ocupada && <EstadoCarga etiqueta={t("operacion.aplicando")} />}
            <div className={estilos.botones}>
              <Boton ref={cancelar} disabled={ocupada} onClick={() => resolver(false)}>{t("operacion.cancelar")}</Boton>
              <Boton variante={destructiva ? "peligro" : "primario"} enCurso={ocupada} onClick={() => resolver(true)}>
                {t("operacion.aplicar")}
              </Boton>
            </div>
          </footer>
        </>
      )}
    </dialog>
  );
}
