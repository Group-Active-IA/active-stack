import { useEffect, useId, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EnlaceAccion, EstadoCarga, EstadoVacio } from "../ui";
import { FormularioOperacion } from "./FormularioOperacion";
import estilos from "./Actualizaciones.module.css";

const endpoint = "/api/v1/machine/maintenance";
const registros = ["started", "succeeded", "failed"] as const;

type Registro = (typeof registros)[number];
type Resumen = { current: string; historyAvailable: boolean; history: { action: string; status: Registro; finishedAt: string }[] };
type Oferta = { id: string; version: string; expiresAt: string };

async function leer<T>(ruta: string, init?: RequestInit): Promise<T> {
  const respuesta = await fetchAPI(endpoint + ruta, init);
  if (!respuesta.ok) throw new Error("maintenance operation unavailable");
  return (await respuesta.json()) as T;
}

export function Actualizaciones() {
  const { t, idioma } = useIdioma();
  const [resumen, setResumen] = useState<Resumen>();
  const [errorResumen, setErrorResumen] = useState(false);
  const [reintento, setReintento] = useState(0);
  const [oferta, setOferta] = useState<Oferta>();
  const [consultando, setConsultando] = useState(false);
  const [confirmando, setConfirmando] = useState(false);
  const [reiniciando, setReiniciando] = useState(false);
  const [estado, setEstado] = useState<"actual" | "error" | "vencido">();
  const [skills, setSkills] = useState(false);
  const dialogo = useRef<HTMLDialogElement>(null);
  const titulo = useId();
  const skillsTitulo = useId();

  useEffect(() => {
    const controlador = new AbortController();
    void leer<Resumen>("", { signal: controlador.signal }).then(
      datos => { if (!controlador.signal.aborted) setResumen(datos); },
      () => { if (!controlador.signal.aborted) setErrorResumen(true); },
    );
    return () => controlador.abort();
  }, [reintento]);

  async function buscar() {
    setConsultando(true);
    setOferta(undefined);
    setEstado(undefined);
    try {
      const dato = await leer<Oferta>("/check", { method: "POST" });
      if (!dato.version) setEstado("actual");
      else if (dato.id) setOferta(dato);
      else setEstado("error");
    } catch {
      setEstado("error");
    } finally {
      setConsultando(false);
    }
  }

  async function confirmar() {
    if (!oferta || confirmando) return;
    setConfirmando(true);
    try {
      const respuesta = await fetchAPI(endpoint + "/apply", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ id: oferta.id }),
      });
      if (respuesta.status === 409) setEstado("vencido");
      else if (!respuesta.ok) setEstado("error");
      else if ((await respuesta.json()).status === "restarting") {
        setReiniciando(true);
      } else setEstado("error");
    } catch {
      setEstado("error");
    } finally {
      setConfirmando(false);
      setOferta(undefined);
      dialogo.current?.close();
    }
  }

  const fecha = new Intl.DateTimeFormat(idioma, { dateStyle: "short", timeStyle: "short" });
  const descripcion = <p>{t("actualizacion.descripcion")}</p>;

  if (errorResumen) return <>{descripcion}<Aviso tono="error">{t("actualizacion.error")}</Aviso>
    <Boton onClick={() => { setErrorResumen(false); setReintento(n => n + 1); }}>{t("catalogo.reintentar")}</Boton></>;
  if (!resumen) return <>{descripcion}<EstadoCarga etiqueta={t("maquina.cargando")} /></>;

  return (
    <>
      {descripcion}
      <section className={`${estilos.tarjeta} ${estilos.version}`}>
        <div><h2>{t("ruta.actualizaciones")}</h2><p>Active Stack <strong>{resumen.current}</strong></p></div>
        <div className={estilos.botones}>
          <Boton variante="primario" disabled={reiniciando} enCurso={consultando || confirmando} onClick={() => void buscar()}>
            {t("actualizacion.buscar")}
          </Boton>
          {oferta && <Boton onClick={() => dialogo.current?.showModal()}>
            {t("actualizacion.revisar")} · {oferta.version}
          </Boton>}
        </div>
      </section>
      <section className={estilos.tarjeta} aria-labelledby={skillsTitulo}>
        <h2 id={skillsTitulo}>{t("actualizacion.skills.titulo")}</h2>
        <p>{t("actualizacion.skills.ayuda")}</p>
        {skills
          ? <FormularioOperacion agentes={[]} backups={[]} contexto={{ accion: "skills" }}
            actualizar={() => setReintento(n => n + 1)} cerrar={() => setSkills(false)} />
          : <Boton onClick={() => setSkills(true)}>{t("actualizacion.skills.abrir")}</Boton>}
      </section>
      <div className={estilos.detalle}>
        <section className={estilos.tarjeta}>
          <h2>{t("actualizacion.registro")}</h2>
          {!resumen.historyAvailable ? <Aviso tono="atencion">{t("actualizacion.registroError")}</Aviso>
            : resumen.history.length === 0 ? <EstadoVacio titulo={t("actualizacion.vacio")} /> : (
              <ul className={estilos.lista}>{resumen.history.map((item, index) => (
                <li key={index}>
                  {t(item.action === "create" ? "operacion.accion.backup" : "operacion.accion.restore")} · {t(`actualizacion.registro.${item.status}`)}
                  {item.status !== "started" && Number.isFinite(Date.parse(item.finishedAt)) && (
                    <time dateTime={item.finishedAt}>{fecha.format(new Date(item.finishedAt))}</time>
                  )}
                </li>
              ))}</ul>
            )}
        </section>
        <section className={estilos.tarjeta}>
          <h2>{t("actualizacion.verificacion")}</h2>
          <EnlaceAccion href="#/maquina/verificacion">{t("actualizacion.verificar")}</EnlaceAccion>
        </section>
      </div>
      {estado && <Aviso tono={estado === "actual" ? "info" : "atencion"}>{t(`actualizacion.estado.${estado}`)}</Aviso>}
      {reiniciando && <Aviso tono="info">{t("actualizacion.reiniciando")}</Aviso>}
      <dialog ref={dialogo} className={estilos.dialogo} aria-labelledby={titulo} onCancel={evento => {
        if (confirmando) evento.preventDefault();
      }}>
        <h2 id={titulo}>{t("actualizacion.reinicio")}</h2>
        <p>{resumen.current} → {oferta?.version}</p>
        <p>{t("actualizacion.explicacion")}</p>
        <div className={estilos.botones}>
          <Boton disabled={confirmando} onClick={() => dialogo.current?.close()}>{t("actualizacion.volver")}</Boton>
          <Boton variante="primario" enCurso={confirmando} onClick={() => void confirmar()}>{t("actualizacion.confirmar")}</Boton>
        </div>
      </dialog>
    </>
  );
}
