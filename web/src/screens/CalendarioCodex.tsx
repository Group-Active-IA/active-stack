import { useEffect, useRef, useState } from "react";
import { chatAPI, ErrorCalendarioCodex, type VistaPreviaCalendario } from "../agents/chatApi";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo } from "../ui";
import estilos from "./SesionesTerminal.module.css";

export function CalendarioCodex({projectId}: {projectId: string}) {
  const {t} = useIdioma();
  const [zonaInicial] = useState(() => Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC");
  const [resultado, setResultado] = useState<VistaPreviaCalendario>();
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState<"invalid" | "unavailable">();
  const consulta = useRef<AbortController | null>(null);
  useEffect(() => () => consulta.current?.abort(), []);

  async function calcular(formulario: FormData) {
    if (consulta.current) return;
    const control = new AbortController();
    consulta.current = control;
    setOcupado(true);
    setResultado(undefined);
    setError(undefined);
    try {
      const datos = await chatAPI.calendario(projectId, {
        frequency: String(formulario.get("frequency")),
        date: String(formulario.get("date")),
        time: String(formulario.get("time")),
        zone: String(formulario.get("zone")).trim(),
      }, control.signal);
      if (!control.signal.aborted) setResultado(datos);
    } catch (fallo) {
      if (!control.signal.aborted) setError(fallo instanceof ErrorCalendarioCodex ? "invalid" : "unavailable");
    } finally {
      if (!control.signal.aborted) setOcupado(false);
      consulta.current = null;
    }
  }

  return <details className={`${estilos.panel} ${estilos.opciones}`}>
    <summary>{t("calendario.titulo")}</summary>
    <p>{t("calendario.ayuda")}</p>
    <form className={estilos.opcionesCuerpo} onSubmit={e => {
      e.preventDefault();
      void calcular(new FormData(e.currentTarget));
    }} onChange={() => {setResultado(undefined); setError(undefined);}}>
      <Campo como="select" etiqueta={t("calendario.frecuencia")} name="frequency" defaultValue="once" disabled={ocupado}>
        <option value="once">{t("calendario.unaVez")}</option>
        <option value="daily">{t("calendario.diaria")}</option>
        <option value="weekly">{t("calendario.semanal")}</option>
      </Campo>
      <Campo type="date" etiqueta={t("calendario.fecha")} name="date" required disabled={ocupado} min="0001-01-01" max="9999-12-31" />
      <Campo type="time" etiqueta={t("calendario.hora")} name="time" required disabled={ocupado} />
      <Campo etiqueta={t("calendario.zona")} name="zone" defaultValue={zonaInicial} required disabled={ocupado} maxLength={128} spellCheck={false} />
      <Boton type="submit" enCurso={ocupado}>{t("calendario.calcular")}</Boton>
    </form>
    <div role="status">
      {resultado && (resultado.nextAt === null ? <p>{t("calendario.sinOcurrencia")}</p> :
        <p>{t("calendario.proxima", resultado.date, resultado.time, resultado.zone)}
          {" · "}<time dateTime={resultado.nextAt}>{resultado.nextAt}</time></p>)}
    </div>
    {error && <Aviso tono="error">{t(`calendario.error.${error}`)}</Aviso>}
  </details>;
}
