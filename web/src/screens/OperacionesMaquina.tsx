import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Insignia } from "../ui";
import { FormularioOperacion } from "./FormularioOperacion";
import { cargarMaquina, type LecturaMaquina } from "./datosMaquina";
import { cargarOpciones, type AgenteOperacion } from "./datosOperaciones";
import estilos from "./OperacionesMaquina.module.css";

type Datos = { agents: AgenteOperacion[]; maquina: LecturaMaquina };

export function OperacionesMaquina() {
  const { t, idioma } = useIdioma();
  const [datos, setDatos] = useState<Datos>();
  const [error, setError] = useState(false);
  const [intento, setIntento] = useState(0);
  const actualizar = () => setIntento(anterior => anterior + 1);

  useEffect(() => {
    const controlador = new AbortController();
    const { signal } = controlador;
    void Promise.all([cargarOpciones(idioma, signal), cargarMaquina(fetch, signal)]).then(
      ([agents, maquina]) => {
        if (!signal.aborted) {
          setDatos({ agents, maquina });
          setError(false);
        }
      },
      () => {
        if (!signal.aborted) setError(true);
      },
    );
    return () => controlador.abort();
  }, [intento, idioma]);

  return <>
    <p>{t("operacion.descripcion")}</p>
    {error && <div className={estilos.relectura}>
      <Aviso tono="error">{t("maquina.error")}</Aviso>
      <Boton onClick={actualizar}>{t("catalogo.reintentar")}</Boton>
    </div>}
    {!datos && !error && <EstadoCarga etiqueta={t("maquina.cargando")} />}
    {datos && <div className={estilos.operacion}>
      <section className={estilos.tarjeta}>
        <h2>{t("operacion.agentes")}</h2>
        {datos.maquina.agents.length ? (
          <dl className={estilos.lista}>{datos.maquina.agents.map(item => (
            <div key={item.id}>
              <dt>{item.name}</dt>
              <dd>
                <Insignia tono={item.configuration === "managed" || item.installed ? "ok" : "info"}>
                  {t(item.configuration === "managed" ? "operacion.configurado" : item.installed ? "maquina.instalado" : "maquina.noDetectado")}
                </Insignia>
              </dd>
            </div>
          ))}</dl>
        ) : <EstadoVacio titulo={t("maquina.sinAgentes")} />}
      </section>
      <FormularioOperacion agentes={error ? [] : datos.agents} backups={error ? [] : datos.maquina.backups} actualizar={actualizar} />
    </div>}
  </>;
}
