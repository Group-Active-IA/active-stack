import { useEffect, useState } from "react";
import { EstadoConfiguracion, EstadoPrograma, EstadoSesion } from "../agents/EstadosAgente";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Insignia, Pestanas } from "../ui";
import { cargarMaquina, type LecturaMaquina } from "./datosMaquina";
import estilos from "./Maquina.module.css";

type Estado = { estado: "carga" | "error" } | { estado: "listo"; datos: LecturaMaquina };

export function Maquina({ mostrarBackups = false }: { mostrarBackups?: boolean }) {
  const { t, idioma } = useIdioma();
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

  const descripcion = <p className={estilos.descripcion}>{t("maquina.descripcion")}</p>;
  if (lectura.estado === "carga") return <>{descripcion}<EstadoCarga etiqueta={t("maquina.cargando")} /></>;
  if (lectura.estado !== "listo") {
    return <>{descripcion}<Aviso tono="error">{t("maquina.error")}</Aviso>
      <Boton onClick={() => { setLectura({ estado: "carga" }); setIntento(anterior => anterior + 1); }}>
        {t("catalogo.reintentar")}
      </Boton>
    </>;
  }

  const { agents, dependencies, backups, backupsAvailable } = lectura.datos;
  const fecha = new Intl.DateTimeFormat(idioma, { dateStyle: "medium", timeStyle: "short" });
  const pestanas = [
    {
      id: "agentes",
      etiqueta: t("ruta.agentes"),
      contenido: (
        <section className={estilos.tarjeta}>
          <h2>{t("ruta.agentes")}</h2>
          <p className={estilos.descripcion}>{t("agente.registro")}</p>
          {agents.length === 0 ? <EstadoVacio titulo={t("maquina.sinAgentes")} /> : (
            <table role="table" className={estilos.tabla}>
              <thead role="rowgroup"><tr role="row"><th scope="col" role="columnheader">{t("maquina.agente")}</th><th scope="col" role="columnheader">{t("maquina.programa")}</th><th scope="col" role="columnheader">{t("agente.sesion")}</th><th scope="col" role="columnheader">Active Stack</th></tr></thead>
              <tbody role="rowgroup">{agents.map(agente => (
                <tr key={agente.id} role="row">
                  <th scope="row" role="rowheader">{agente.name}</th>
                  <td role="cell"><span aria-hidden="true" className={estilos.etiquetaMovil}>{t("maquina.programa")}</span><EstadoPrograma instalado={agente.installed} /></td>
                  <td role="cell"><span aria-hidden="true" className={estilos.etiquetaMovil}>{t("agente.sesion")}</span><EstadoSesion estado={agente.session} /></td>
                  <td role="cell"><span aria-hidden="true" className={estilos.etiquetaMovil}>Active Stack</span><EstadoConfiguracion estado={agente.configuration} /></td>
                </tr>
              ))}</tbody>
            </table>
          )}
        </section>
      ),
    },
    {
      id: "dependencias",
      etiqueta: t("maquina.dependencias"),
      contenido: (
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
      ),
    },
    {
      id: "backups",
      etiqueta: t("ruta.backups"),
      contenido: (
        <section className={estilos.tarjeta}>
          <h2>{t("ruta.backups")}</h2>
          {!backupsAvailable ? <Aviso tono="atencion">{t("maquina.backupsNoDisponibles")}</Aviso>
            : backups.length === 0 ? <EstadoVacio titulo={t("maquina.sinBackups")} /> : (
              <ul className={estilos.lista}>{backups.map(backup => (
                <li key={backup.id}><strong>{backup.id}</strong>
                  <time dateTime={backup.createdAt}>{fecha.format(new Date(backup.createdAt))}</time>
                </li>
              ))}</ul>
            )}
        </section>
      ),
    },
  ];

  return <>{descripcion}<p><a href="#/maquina/operaciones">{t("operacion.titulo")}</a></p><div className={estilos.paneles}><Pestanas etiqueta={t("maquina.paneles")} pestanas={pestanas} inicial={mostrarBackups ? 2 : 0} /></div></>;
}
