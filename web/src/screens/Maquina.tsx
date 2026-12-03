import { useEffect, useState } from "react";
import { EstadoConfiguracion, EstadoPrograma, EstadoSesion } from "../agents/EstadosAgente";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Insignia } from "../ui";
import { cargarMaquina, type LecturaMaquina } from "./datosMaquina";
import estilos from "./Maquina.module.css";

type Estado = { estado: "carga" | "error" } | { estado: "listo"; datos: LecturaMaquina };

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

  if (lectura.estado === "carga") return <EstadoCarga etiqueta={t("maquina.cargando")} />;
  if (lectura.estado !== "listo") {
    return <><Aviso tono="error">{t("maquina.error")}</Aviso>
      <Boton onClick={() => { setLectura({ estado: "carga" }); setIntento(anterior => anterior + 1); }}>
        {t("catalogo.reintentar")}
      </Boton>
    </>;
  }

  const { agents, dependencies, backups, backupsAvailable } = lectura.datos;

  if (mostrarBackups) {
    if (!backupsAvailable) return <Aviso tono="atencion">{t("maquina.backupsNoDisponibles")}</Aviso>;
    if (backups.length === 0) return <EstadoVacio titulo={t("maquina.sinBackups")} />;
    const fecha = new Intl.DateTimeFormat(idioma, { dateStyle: "medium", timeStyle: "short" });
    const cantidad = new Intl.NumberFormat(idioma);
    return <div className={estilos.tarjeta}>
      <ul aria-label={t("ruta.backups")} className={estilos.lista}>{backups.map(backup => (
        <li key={backup.id}>
          <strong>{backup.id}</strong>
          <span className={estilos.datosBackup}>
            <time dateTime={backup.createdAt}>{fecha.format(new Date(backup.createdAt))}</time>
            <span>{cantidad.format(backup.fileCount)} {backup.fileCount === 1 ? texto.archivo : texto.archivos}</span>
          </span>
        </li>
      ))}</ul>
    </div>;
  }

  return <div className={estilos.secciones}>
    <div className={estilos.tarjeta}>
      <p className={estilos.descripcion}>{t("agente.registro")}</p>
      {agents.length === 0 ? <EstadoVacio titulo={t("maquina.sinAgentes")} /> : (
        <table role="table" aria-label={t("ruta.agentes")} className={estilos.tabla}>
          <thead role="rowgroup"><tr role="row"><th scope="col" role="columnheader">{t("maquina.agente")}</th><th scope="col" role="columnheader">{t("maquina.programa")}</th><th scope="col" role="columnheader">{t("agente.sesion")}</th><th scope="col" role="columnheader">Active Stack</th></tr></thead>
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
            </tr>
          ))}</tbody>
        </table>
      )}
    </div>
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
