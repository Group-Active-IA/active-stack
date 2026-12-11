import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  chatAPI, ErrorCalendarioCodex, ErrorTareaProgramada,
  type BorradorProgramado, type OcurrenciaProgramada, type TareaProgramada, type VistaPreviaCalendario,
} from "../agents/chatApi";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, Insignia } from "../ui";
import estilos from "./SesionesTerminal.module.css";
import calendario from "./CalendarioCodex.module.css";

type Lectura<T> = {estado: "loading" | "error"} | {estado: "ready"; datos: T};
const frecuencia = {once: "calendario.unaVez", daily: "calendario.diaria", weekly: "calendario.semanal"} as const;
const texto = (formulario: FormData, nombre: string) => String(formulario.get(nombre) ?? "");
const leerRegla = (datos: FormData) => ({
  frequency: texto(datos, "frequency") as BorradorProgramado["frequency"],
  date: texto(datos, "date"),
  time: texto(datos, "time"),
  zone: texto(datos, "zone").trim(),
});

export function CalendarioCodex({projectId}: {projectId: string}) {
  return <CalendarioProyecto key={projectId} projectId={projectId} />;
}

function CalendarioProyecto({projectId}: {projectId: string}) {
  const {t} = useIdioma();
  const [zonaInicial] = useState(() => Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC");
  const [abierto, setAbierto] = useState(false);
  const [lista, setLista] = useState<Lectura<TareaProgramada[]>>({estado: "loading"});
  const [refrescarLista, setRefrescarLista] = useState(0);
  const [editando, setEditando] = useState<TareaProgramada>();
  const [formularioVersion, setFormularioVersion] = useState(0);
  const [cancelar, setCancelar] = useState<string>();
  const [historialId, setHistorialId] = useState<string>();
  const [historial, setHistorial] = useState<Lectura<OcurrenciaProgramada[]>>({estado: "loading"});
  const [refrescarHistorial, setRefrescarHistorial] = useState(0);
  const [resultado, setResultado] = useState<VistaPreviaCalendario>();
  const [actividad, setActividad] = useState<"preview" | "save" | "pause" | "cancel">();
  const [errorVista, setErrorVista] = useState<"invalid" | "unavailable">();
  const [errorTarea, setErrorTarea] = useState<ErrorTareaProgramada["motivo"]>();
  const [mensajeTarea, setMensajeTarea] = useState<"saved" | "paused" | "cancelled">();
  const solicitud = useRef<AbortController | null>(null);
  const altaPendiente = useRef<{borrador: string; requestId: string}>(null);
  const formulario = useRef<HTMLFormElement>(null);
  const titulo = useRef<HTMLInputElement>(null);
  const editandoId = editando?.id;
  useEffect(() => () => solicitud.current?.abort(), []);
  useEffect(() => {
    if (editandoId) titulo.current?.focus();
  }, [editandoId, formularioVersion]);

  useEffect(() => {
    if (!abierto) return;
    const control = new AbortController();
    setLista({estado: "loading"});
    chatAPI.tareasProgramadas(projectId, control.signal).then(datos => {
      if (!control.signal.aborted) setLista({estado: "ready", datos});
    }).catch(() => {
      if (!control.signal.aborted) setLista({estado: "error"});
    });
    return () => control.abort();
  }, [abierto, projectId, refrescarLista]);

  useEffect(() => {
    if (!abierto || !historialId) return;
    const control = new AbortController();
    setHistorial({estado: "loading"});
    chatAPI.historialProgramado(projectId, historialId, control.signal).then(datos => {
      if (!control.signal.aborted) setHistorial({estado: "ready", datos});
    }).catch(() => {
      if (!control.signal.aborted) setHistorial({estado: "error"});
    });
    return () => control.abort();
  }, [abierto, projectId, historialId, refrescarHistorial]);

  function elegirEdicion(tarea?: TareaProgramada) {
    setEditando(tarea);
    setFormularioVersion(version => version + 1);
    setResultado(undefined);
    setErrorVista(undefined);
    setErrorTarea(undefined);
    setMensajeTarea(undefined);
  }

  async function calcular() {
    const form = formulario.current;
    if (!form || solicitud.current) return;
    for (const nombre of ["date", "time", "zone"]) {
      const campo = form.elements.namedItem(nombre);
      if (campo instanceof HTMLInputElement && !campo.reportValidity()) return;
    }
    const regla = leerRegla(new FormData(form));
    const control = new AbortController();
    solicitud.current = control;
    setActividad("preview");
    setResultado(undefined);
    setErrorVista(undefined);
    try {
      const datos = await chatAPI.calendario(projectId, regla, control.signal);
      if (!control.signal.aborted) setResultado(datos);
    } catch (fallo) {
      if (!control.signal.aborted) setErrorVista(fallo instanceof ErrorCalendarioCodex ? "invalid" : "unavailable");
    } finally {
      if (!control.signal.aborted) setActividad(undefined);
      solicitud.current = null;
    }
  }

  async function cambiar(cambio: Parameters<typeof chatAPI.cambiarTareaProgramada>[1]) {
    if (solicitud.current) return;
    const control = new AbortController();
    solicitud.current = control;
    setActividad(cambio.action);
    setErrorTarea(undefined);
    setMensajeTarea(undefined);
    try {
      const tarea = await chatAPI.cambiarTareaProgramada(projectId, cambio, control.signal);
      if (control.signal.aborted) return;
      if ("requestId" in cambio) altaPendiente.current = null;
      setRefrescarLista(version => version + 1);
      if (cambio.action === "save" || (cambio.action === "cancel" && editando?.id === tarea.id)) elegirEdicion();
      if (cambio.action === "cancel") setCancelar(undefined);
      if (cambio.action === "pause" && editando?.id === tarea.id) {
        setEditando(actual => actual && {...actual, revision: tarea.revision, status: tarea.status});
      }
      if (historialId === tarea.id) setRefrescarHistorial(version => version + 1);
      setMensajeTarea(cambio.action === "save" ? "saved" : cambio.action === "pause" ? "paused" : "cancelled");
    } catch (fallo) {
      if (control.signal.aborted) return;
      const motivo = fallo instanceof ErrorTareaProgramada ? fallo.motivo : "unavailable";
      setErrorTarea(motivo);
      if (motivo === "conflict") {
        setCancelar(undefined);
        setRefrescarLista(version => version + 1);
      }
    } finally {
      if (!control.signal.aborted) setActividad(undefined);
      solicitud.current = null;
    }
  }

  function enviarFormulario(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    if (solicitud.current || lista.estado !== "ready") return;
    const datos = new FormData(evento.currentTarget);
    const title = texto(datos, "title").trim();
    const prompt = texto(datos, "prompt");
    const encoder = new TextEncoder();
    if (!title || !prompt.trim() || encoder.encode(title).length > 200 || encoder.encode(prompt).length > 16_384) {
      setMensajeTarea(undefined);
      setErrorTarea("invalid");
      return;
    }
    const borrador = {...leerRegla(datos), title, prompt};
    if (editando) {
      void cambiar({action: "save", ...borrador, id: editando.id, revision: editando.revision});
      return;
    }
    const serializado = JSON.stringify(borrador);
    if (altaPendiente.current?.borrador !== serializado) {
      altaPendiente.current = {borrador: serializado, requestId: crypto.randomUUID().replaceAll("-", "")};
    }
    void cambiar({action: "save", ...borrador, requestId: altaPendiente.current.requestId});
  }

  const bloqueado = actividad !== undefined;
  const tareaHistorial = lista.estado === "ready" ? lista.datos.find(tarea => tarea.id === historialId) : undefined;
  return <details className={`${estilos.panel} ${estilos.opciones} ${calendario.panel}`} onToggle={evento => setAbierto(evento.currentTarget.open)}>
    <summary>{t("calendario.titulo")}</summary>
    <p>{t("calendario.deshabilitada")}</p>
    <section className={calendario.seccion}>
      <h3>{t(editando ? "calendario.edicion" : "calendario.nuevo")}</h3>
      <p className={calendario.secundario}>{t("calendario.ayuda")}</p>
      <form className={calendario.formulario} ref={formulario} key={formularioVersion} onSubmit={enviarFormulario} onChange={() => {
        setResultado(undefined);
        setErrorVista(undefined);
        setMensajeTarea(undefined);
      }}>
        <Campo ref={titulo} etiqueta={t("calendario.nombreTarea")} name="title" defaultValue={editando?.title} required maxLength={200} disabled={bloqueado} />
        <Campo como="textarea" etiqueta={t("calendario.consigna")} name="prompt" defaultValue={editando?.prompt} required maxLength={16_384} rows={3} disabled={bloqueado} />
        <div className={calendario.recurrencia}>
          <Campo como="select" etiqueta={t("calendario.frecuencia")} name="frequency" defaultValue={editando?.frequency ?? "once"} disabled={bloqueado}>
            <option value="once">{t("calendario.unaVez")}</option>
            <option value="daily">{t("calendario.diaria")}</option>
            <option value="weekly">{t("calendario.semanal")}</option>
          </Campo>
          <Campo type="date" etiqueta={t("calendario.fecha")} name="date" defaultValue={editando?.date} required disabled={bloqueado} min="0001-01-01" max="9999-12-31" />
          <Campo type="time" etiqueta={t("calendario.hora")} name="time" defaultValue={editando?.time} required disabled={bloqueado} />
          <Campo etiqueta={t("calendario.zona")} name="zone" defaultValue={editando?.zone ?? zonaInicial} required disabled={bloqueado} maxLength={128} spellCheck={false} />
        </div>
        <div className={calendario.acciones}>
          <Boton type="submit" variante="primario" enCurso={actividad === "save"}
            disabled={lista.estado !== "ready" || (bloqueado && actividad !== "save")}>
            {t(editando ? "calendario.guardarCambios" : "calendario.guardar")}
          </Boton>
          <Boton enCurso={actividad === "preview"} disabled={bloqueado && actividad !== "preview"}
            onClick={() => void calcular()}>{t("calendario.calcular")}</Boton>
          {editando && <Boton variante="fantasma" disabled={bloqueado} onClick={() => elegirEdicion()}>{t("calendario.salirEdicion")}</Boton>}
        </div>
      </form>
      <div role="status">
        {resultado && (resultado.nextAt === null ? <p>{t("calendario.sinOcurrencia")}</p> :
          <p>{t("calendario.proxima", resultado.date, resultado.time, resultado.zone)}
            {" · "}<time dateTime={resultado.nextAt}>{resultado.nextAt}</time></p>)}
      </div>
      {errorVista && <Aviso tono="error">{t(`calendario.error.${errorVista}`)}</Aviso>}
      {errorTarea && <Aviso tono="error">{t(`calendario.tarea.error.${errorTarea}`)}</Aviso>}
      {mensajeTarea && <p role="status">{t(`calendario.tarea.mensaje.${mensajeTarea}`)}</p>}
    </section>
    <section className={calendario.seccion}>
      <h3>{t("calendario.tareas")}</h3>
      {lista.estado === "loading" && <p role="status">{t("calendario.cargandoTareas")}</p>}
      {lista.estado === "error" && <div className={calendario.acciones}>
        <p role="status">{t("calendario.errorLista")}</p>
        <Boton tamano="sm" onClick={() => setRefrescarLista(version => version + 1)}>{t("calendario.reintentar")}</Boton>
      </div>}
      {lista.estado === "ready" && (lista.datos.length ? <ul className={calendario.lista} role="list">
        {lista.datos.map(tarea => <li key={tarea.id}>
          <div className={calendario.resumen}>
            <strong>{tarea.title}</strong>
            <Insignia tono="neutro">{t(`calendario.tarea.estado.${tarea.status}`)}</Insignia>
          </div>
          <p className={calendario.secundario}>{t(frecuencia[tarea.frequency])} {" · "}{tarea.date} {" · "}{tarea.time} ({tarea.zone})</p>
          <div className={calendario.acciones}>
            {tarea.status !== "cancelled" && <>
              <Boton tamano="sm" disabled={bloqueado} onClick={() => elegirEdicion(tarea)}>{t("calendario.editar")}</Boton>
              {tarea.status === "draft" && <Boton tamano="sm" disabled={bloqueado}
                onClick={() => void cambiar({action: "pause", id: tarea.id, revision: tarea.revision})}>{t("calendario.pausar")}</Boton>}
              <Boton tamano="sm" variante="fantasma" disabled={bloqueado} aria-expanded={cancelar === tarea.id}
                onClick={() => setCancelar(actual => actual === tarea.id ? undefined : tarea.id)}>{t("calendario.cancelar")}</Boton>
            </>}
            <Boton tamano="sm" variante="fantasma" disabled={bloqueado} aria-expanded={historialId === tarea.id}
              onClick={() => {
                setHistorial({estado: "loading"});
                setHistorialId(actual => actual === tarea.id ? undefined : tarea.id);
              }}>{t(historialId === tarea.id ? "calendario.ocultarHistorial" : "calendario.verHistorial")}</Boton>
          </div>
          {cancelar === tarea.id && <div className={calendario.confirmacion}>
            <p>{t("calendario.avisoCancelacion")}</p>
            <div className={calendario.acciones}>
              <Boton tamano="sm" variante="peligro" enCurso={actividad === "cancel"} disabled={bloqueado && actividad !== "cancel"}
                onClick={() => void cambiar({action: "cancel", id: tarea.id, revision: tarea.revision})}>{t("calendario.confirmarCancelacion")}</Boton>
              <Boton tamano="sm" disabled={bloqueado} onClick={() => setCancelar(undefined)}>{t("calendario.volver")}</Boton>
            </div>
          </div>}
        </li>)}
      </ul> : <p>{t("calendario.sinTareas")}</p>)}
    </section>
    {tareaHistorial && <section className={calendario.seccion}>
      <h3>{t("calendario.historialDe", tareaHistorial.title)}</h3>
      {historial.estado === "loading" && <p role="status">{t("calendario.cargandoHistorial")}</p>}
      {historial.estado === "error" && <div className={calendario.acciones}>
        <Aviso tono="error">{t("calendario.errorHistorial")}</Aviso>
        <Boton tamano="sm" onClick={() => setRefrescarHistorial(version => version + 1)}>{t("calendario.reintentar")}</Boton>
      </div>}
      {historial.estado === "ready" && (historial.datos.length ? <ul className={calendario.lista} role="list">
        {historial.datos.map(ocurrencia => <li key={ocurrencia.scheduledAt}>
          <div className={calendario.resumen}>
            <time dateTime={ocurrencia.scheduledAt}>{ocurrencia.scheduledAt}</time>
            <Insignia tono="neutro">{t(`calendario.ocurrencia.${ocurrencia.status}`)}</Insignia>
          </div>
          <p className={calendario.secundario}>{t("calendario.actualizada")}{" "}
            <time dateTime={ocurrencia.updatedAt}>{ocurrencia.updatedAt}</time></p>
        </li>)}
      </ul> : <p>{t("calendario.sinHistorial")}</p>)}
    </section>}
  </details>;
}
