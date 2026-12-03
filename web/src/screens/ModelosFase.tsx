import { useEffect, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import estilos from "./ModelosFase.module.css";

const ruta = "/api/v1/machine/model-assignments";

interface Fase {
  phase: string;
  defaultModel: string;
}
interface Preferencias {
  phases: Fase[];
  aliases: string[];
  overrides: Record<string, string>;
}
type Override = Preferencias["overrides"];

export function ModelosFase({ enviar = fetch }: { enviar?: typeof fetch }) {
  const { t: texto } = useIdioma();
  const [preferencias, cambiarPreferencias] = useState<Preferencias | null>(null);
  const [borrador, cambiarBorrador] = useState<Override>({});
  const [intento, reintentar] = useState(0);
  const [error, cambiarError] = useState(false);
  const [desactualizado, setDesactualizado] = useState(false);
  const [guardando, cambiarGuardando] = useState(false);
  const [guardado, cambiarGuardado] = useState(false);
  const modal = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const controller = new AbortController();
    void fetchAPI(ruta, { signal: controller.signal }, enviar)
      .then(async response => {
        if (!response.ok) throw new Error("model preferences unavailable");
        const datos = await response.json() as Preferencias;
        if (!controller.signal.aborted) {
          cambiarPreferencias(datos);
          cambiarBorrador(datos.overrides);
          setDesactualizado(false);
        }
      })
      .catch(() => { if (!controller.signal.aborted) cambiarError(true); });
    return () => controller.abort();
  }, [enviar, intento]);

  const fases = preferencias?.phases ?? [];
  const cambios = fases.filter(fase => (preferencias?.overrides[fase.phase] ?? "") !== (borrador[fase.phase] ?? ""));
  function nombre(fase: Fase) {
    const clave = `modelosFase.names.${fase.phase}`;
    return esClaveTexto(clave) ? texto(clave) : fase.phase;
  }
  const automatico = (fase: Fase) => {
    const defaultChoice = borrador.default ?? fases.find(item => item.phase === "default")?.defaultModel;
    const agentDefault = fase.phase === "verify" ? defaultChoice ?? fase.defaultModel : fase.defaultModel;
    return `${texto("modelosFase.automatic")} (${agentDefault})`;
  };

  async function guardar() {
    if (!preferencias || desactualizado) return;
    cambiarGuardando(true);
    cambiarError(false);
    try {
      const response = await fetchAPI(ruta, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ confirmed: true, overrides: borrador, reviewed: preferencias.overrides }),
      }, enviar);
      if (response.status === 409) {
        setDesactualizado(true);
        return;
      }
      if (!response.ok) throw new Error("save failed");
      cambiarPreferencias(viejo => viejo && { ...viejo, overrides: borrador });
      cambiarGuardado(true);
    } catch {
      cambiarError(true);
    } finally {
      cambiarGuardando(false);
      modal.current?.close();
    }
  }

  if (!preferencias) {
    return error ? <><Aviso tono="error">{texto("modelosFase.error")}</Aviso><Boton onClick={() => {
      cambiarError(false);
      reintentar(intento + 1);
    }}>{texto("proyecto.reintentar")}</Boton></> : <EstadoCarga etiqueta={texto("modelosFase.loading")} />;
  }

  return <section className={estilos.panel}>
    <h2>{texto("modelosFase.selection")}</h2>
    <p>{texto("modelosFase.keep")}</p>
    <p className={estilos.ayuda}>{texto("modelosFase.application")} {texto("modelosFase.other")}</p>
    <div className={estilos.fases}>
      {fases.map(fase => <label key={fase.phase} className={estilos.fase}>
        <span>{nombre(fase)}</span>
        <Campo como="select" value={borrador[fase.phase] ?? ""} disabled={guardando} onChange={evento => {
          const alias = evento.target.value;
          cambiarBorrador(previamente => {
            const siguiente = { ...previamente };
            if (alias) siguiente[fase.phase] = alias;
            else delete siguiente[fase.phase];
            return siguiente;
          });
          cambiarGuardado(false);
          cambiarError(false);
        }}>
          <option value="">{automatico(fase)}</option>
          {preferencias.aliases.map(alias => <option key={alias} value={alias}>{alias}</option>)}
        </Campo>
      </label>)}
    </div>
    {guardado && <Aviso tono="info">{texto("modelosFase.saved")}</Aviso>}
    {error && <Aviso tono="error">{texto("modelosFase.error")}</Aviso>}
    {desactualizado && <><Aviso tono="error">{texto("modelosFase.changed")}</Aviso><Boton onClick={() => reintentar(intento + 1)}>{texto("proyecto.reintentar")}</Boton></>}
    <Boton variante="primario" disabled={!cambios.length || guardando || desactualizado} onClick={() => modal.current?.showModal()}>{texto("modelosFase.preview")}</Boton>
    <dialog ref={modal} className={estilos.dialogo} aria-labelledby="modelos-por-fase-confirmar" onCancel={evento => {
      if (guardando) evento.preventDefault();
    }}>
      <h2 id="modelos-por-fase-confirmar">{texto("modelosFase.review")}</h2>
      <ul>
        {cambios.map(fase => <li key={fase.phase}>
          {nombre(fase)} · {borrador[fase.phase] ?? automatico(fase)}
        </li>)}
      </ul>
      <div className={estilos.acciones}>
        <Boton disabled={guardando} onClick={() => modal.current?.close()}>{texto("accion.volver")}</Boton>
        <Boton variante="primario" enCurso={guardando} onClick={() => void guardar()}>{texto("modelosFase.save")}</Boton>
      </div>
    </dialog>
  </section>;
}
