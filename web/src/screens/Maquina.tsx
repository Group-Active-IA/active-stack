import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { EstadoConfiguracion, EstadoPrograma, EstadoSesion } from "../agents/EstadosAgente";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Insignia } from "../ui";
import { cargarMaquina, type LecturaMaquina } from "./datosMaquina";
import { cargarOpciones, type AgenteOperacion, type Operacion } from "./datosOperaciones";
import { FormularioOperacion, type ContextoOperacion } from "./FormularioOperacion";
import estilos from "./Maquina.module.css";

type Estado = { estado: "carga" | "error" } | { estado: "listo"; datos: LecturaMaquina };
type Opciones = { estado: "carga" | "error" } | { estado: "listo"; agentes: AgenteOperacion[] };

const textos = {
  es: {
    sesionNoDisponible: "No se pudo determinar el estado de sesión desde el agente.",
    registroNoDisponible: "No se pudo consultar el registro de instalación de Active Stack.",
    archivo: "archivo",
    archivos: "archivos",
  },
  en: {
    sesionNoDisponible: "The session status could not be determined from the agent.",
    registroNoDisponible: "The Active Stack installation record could not be read.",
    archivo: "file",
    archivos: "files",
  },
};

export function Maquina({ mostrarBackups = false }: { mostrarBackups?: boolean }) {
  const { t, idioma } = useIdioma();
  const texto = textos[idioma];
  const [lectura, setLectura] = useState<Estado>({ estado: "carga" });
  const [intento, setIntento] = useState(0);
  const [opciones, setOpciones] = useState<Opciones>({ estado: "carga" });
  const [contexto, setContexto] = useState<ContextoOperacion>();
  const [bloqueada, setBloqueada] = useState(false);
  const origen = useRef<HTMLButtonElement>(null);
  const secciones = useRef<HTMLDivElement>(null);

  const actualizar = () => setIntento(anterior => anterior + 1);
  const devolverFoco = useCallback(() => {
    if (origen.current?.isConnected && !origen.current.disabled) origen.current.focus();
    else {
      const encabezado = secciones.current?.closest("main")?.querySelector("h1");
      (encabezado ?? secciones.current)?.focus();
    }
  }, []);

  useLayoutEffect(() => {
    if (origen.current && !origen.current.isConnected && document.activeElement === document.body) devolverFoco();
  }, [lectura, opciones, devolverFoco]);

  useEffect(() => {
    const controlador = new AbortController();
    void cargarMaquina(fetch, controlador.signal).then(
      datos => {
        if (!controlador.signal.aborted) setLectura({ estado: "listo", datos });
      },
      () => {
        if (!controlador.signal.aborted) setLectura({ estado: "error" });
      },
    );
    return () => controlador.abort();
  }, [intento]);

  useEffect(() => {
    const controlador = new AbortController();
    void cargarOpciones(idioma, controlador.signal).then(
      agentes => {
        if (!controlador.signal.aborted) setOpciones({ estado: "listo", agentes });
      },
      () => {
        if (!controlador.signal.aborted) setOpciones({ estado: "error" });
      },
    );
    return () => controlador.abort();
  }, [intento, idioma]);

  if (lectura.estado === "carga") return <EstadoCarga etiqueta={t("maquina.cargando")} />;
  if (lectura.estado !== "listo") {
    return <><Aviso tono="error">{t("maquina.error")}</Aviso>
      <Boton onClick={() => { setLectura({ estado: "carga" }); actualizar(); }}>
        {t("catalogo.reintentar")}
      </Boton>
    </>;
  }

  const { agents, dependencies, backups, backupsAvailable } = lectura.datos;
  const agentes = opciones.estado === "listo" ? opciones.agentes : [];
  const catalogoError = opciones.estado === "error";

  function abrir(evento: React.MouseEvent<HTMLButtonElement>, seleccion: ContextoOperacion) {
    origen.current = evento.currentTarget;
    setContexto(seleccion);
  }

  function cerrar() {
    setBloqueada(false);
    setContexto(undefined);
    devolverFoco();
  }

  const panel = contexto && <FormularioOperacion
    key={`${contexto.accion}:${"agente" in contexto ? contexto.agente.id : "backup" in contexto ? contexto.backup.id : ""}`}
    contexto={contexto} agentes={agentes} backups={backups} actualizar={actualizar} cerrar={cerrar}
    devolverFoco={devolverFoco} bloquear={setBloqueada}
  />;

  const accionesNoDisponibles = catalogoError && <div className={estilos.relectura}>
    <Aviso tono="atencion">{t("operacion.errorOpciones")}</Aviso>
    <Boton onClick={actualizar}>{t("catalogo.reintentar")}</Boton>
  </div>;

  if (mostrarBackups) {
    const fecha = new Intl.DateTimeFormat(idioma, { dateStyle: "medium", timeStyle: "short" });
    const cantidad = new Intl.NumberFormat(idioma);
    return <div className={estilos.secciones} ref={secciones} tabIndex={-1}>
      <div className={estilos.tarjeta}>
        <div className={estilos.cabecera}>
          <Boton variante="primario" disabled={!backupsAvailable || !agentes.length} aria-disabled={bloqueada}
            onClick={evento => abrir(evento, { accion: "backup" })}>{t("operacion.crearAhora")}</Boton>
        </div>
        {opciones.estado === "carga" && <EstadoCarga etiqueta={t("operacion.cargandoOpciones")} />}
        {accionesNoDisponibles}
        {opciones.estado === "listo" && !agentes.length && <p>{t("operacion.sinAgentesElegibles")}</p>}
        {!backupsAvailable && <div className={estilos.relectura}>
          <Aviso tono="atencion">{t("maquina.backupsNoDisponibles")}</Aviso>
          <Boton onClick={actualizar}>{t("operacion.reintentarBackups")}</Boton>
        </div>}
        {backupsAvailable && (backups.length === 0 ? <EstadoVacio titulo={t("maquina.sinBackups")} /> :
          <ul aria-label={t("ruta.backups")} className={estilos.lista}>{backups.map(backup => {
            const nombre = backup.description || backup.id;
            return <li key={backup.id}>
              <div className={estilos.detalleBackup}>
                <strong>{nombre}</strong>
                {backup.description && <code className={estilos.idBackup}>{backup.id}</code>}
                <span className={estilos.datosBackup}>
                  <time dateTime={backup.createdAt}>{fecha.format(new Date(backup.createdAt))}</time>
                  <span>{cantidad.format(backup.fileCount)} {backup.fileCount === 1 ? texto.archivo : texto.archivos}</span>
                </span>
              </div>
              <div className={estilos.accionesFila}>
                {backup.renameAvailable ? <Boton tamano="sm" aria-disabled={bloqueada}
                  aria-label={`${t("operacion.accion.rename")} ${nombre}`}
                  onClick={evento => abrir(evento, { accion: "rename", backup })}>{t("operacion.accion.rename")}</Boton>
                  : <span className={estilos.detalleEstado}>{t("operacion.nombreFijo")}</span>}
                <Boton tamano="sm" aria-disabled={bloqueada}
                  aria-label={`${t("operacion.restaurar")} ${nombre}`}
                  onClick={evento => abrir(evento, { accion: "restore", backup })}>{t("operacion.restaurar")}</Boton>
              </div>
            </li>;
          })}</ul>)}
      </div>
      {panel}
    </div>;
  }

  const revisarRegistro = agents.some(agente => {
    const opcion = agentes.find(item => item.id === agente.id);
    return agente.configuration === "unknown" || (opcion && opcion.configured !== (agente.configuration === "managed"));
  });

  return <div className={estilos.secciones} ref={secciones} tabIndex={-1}>
    <div className={estilos.tarjeta}>
      <p className={estilos.descripcion}>{t("agente.registro")}</p>
      {opciones.estado === "carga" && <EstadoCarga etiqueta={t("operacion.cargandoOpciones")} />}
      {accionesNoDisponibles}
      {!catalogoError && revisarRegistro && <div className={estilos.relectura}>
        <Boton tamano="sm" onClick={actualizar}>{t("operacion.reintentarRegistro")}</Boton>
      </div>}
      {agents.length === 0 ? <EstadoVacio titulo={t("maquina.sinAgentes")} /> : (
        <table role="table" aria-label={t("ruta.agentes")} className={estilos.tabla}>
          <thead role="rowgroup"><tr role="row">
            <th scope="col" role="columnheader">{t("maquina.agente")}</th>
            <th scope="col" role="columnheader">{t("maquina.programa")}</th>
            <th scope="col" role="columnheader">{t("agente.sesion")}</th>
            <th scope="col" role="columnheader">Active Stack</th>
            <th scope="col" role="columnheader">{t("operacion.accionesFila")}</th>
          </tr></thead>
          <tbody role="rowgroup">{agents.map(agente => (
            <tr key={agente.id} role="row">
              <th scope="row" role="rowheader">{agente.name}</th>
              <td role="cell"><span aria-hidden="true" className={estilos.etiquetaMovil}>{t("maquina.programa")}</span><EstadoPrograma instalado={agente.installed} /></td>
              <td role="cell">
                <span aria-hidden="true" className={estilos.etiquetaMovil}>{t("agente.sesion")}</span><EstadoSesion estado={agente.session} />
                {agente.session === "unknown" && <span className={estilos.detalleEstado}>{texto.sesionNoDisponible}</span>}
              </td>
              <td role="cell">
                <span aria-hidden="true" className={estilos.etiquetaMovil}>Active Stack</span><EstadoConfiguracion estado={agente.configuration} />
                {agente.configuration === "unknown" && <span className={estilos.detalleEstado}>{texto.registroNoDisponible}</span>}
              </td>
              <td role="cell">
                {opciones.estado === "listo" && (() => {
                  const opcion = agentes.find(item => item.id === agente.id);
                  if (!opcion) return <span className={estilos.detalleEstado}>{t("operacion.agenteSinAcciones")}</span>;
                  const gestionado = agente.configuration === "managed";
                  if (agente.configuration === "unknown" || opcion.configured !== gestionado) {
                    return <span className={estilos.detalleEstado}>{t("operacion.registroNecesario")}</span>;
                  }
                  const disponibles: Extract<Operacion, "install" | "reinstall" | "uninstall" | "permissions">[] =
                    gestionado ? ["reinstall", "uninstall"] : ["install"];
                  if (opcion.permissionTiers) disponibles.push("permissions");
                  return <div className={estilos.accionesFila}>{disponibles.map(accion => {
                    const etiqueta = t(`operacion.accion.${accion}`);
                    return <Boton key={accion} tamano="sm" aria-disabled={bloqueada} aria-label={`${etiqueta} ${agente.name}`}
                      onClick={evento => abrir(evento, { accion, agente: opcion })}>{etiqueta}</Boton>;
                  })}</div>;
                })()}
              </td>
            </tr>
          ))}</tbody>
        </table>
      )}
    </div>
    {panel}
    <section className={estilos.tarjeta}>
      <h2>{t("maquina.dependencias")}</h2>
      {dependencies.length === 0 ? <EstadoVacio titulo={t("maquina.sinDependencias")} /> : (
        <ul className={estilos.lista}>{dependencies.map(dependencia => (
          <li key={dependencia.name}><strong>{dependencia.name}</strong>
            <Insignia tono={dependencia.detected ? "ok" : "info"}>{t(dependencia.detected ? "maquina.detectado" : "maquina.noDetectado")}</Insignia>
          </li>
        ))}</ul>
      )}
    </section>
  </div>;
}
