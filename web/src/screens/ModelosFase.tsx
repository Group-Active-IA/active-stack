import { useEffect, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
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

const idiomaModelo = {
  es: {
    selection: "Selección de modelos", keep: "La elección se conserva al reinstalar.",
    application: "Se aplica a la tabla de delegación de Claude Code al instalar o reinstalar con el enrutamiento de modelos habilitado.",
    other: "El ajuste por fase no está disponible para los demás agentes.",
    changed: "Las preferencias cambiaron en otro panel. Volvé a cargarlas antes de guardar.",
    automatic: "Automático", preview: "Revisar y guardar", review: "Revisar configuración",
    save: "Guardar selección", back: "Volver", loading: "Cargando modelos", retry: "Reintentar",
    error: "No se pudo acceder a la preferencia de modelos.", saved: "Selección guardada.",
    names: {
      orchestrator: "Orquestar", explore: "Explorar", propose: "Proponer",
      apply: "Aplicar", verify: "Verificar", archive: "Archivar", default: "Predeterminado",
    },
  },
  en: {
    selection: "Model selection", keep: "Your choice is preserved when you reinstall.",
    application: "Applies to the Claude Code delegation table on installation or reinstallation with model routing enabled.",
    other: "Per-phase model selection is unavailable for other agents.",
    changed: "Preferences changed in another panel. Reload them before saving.",
    automatic: "Automatic", preview: "Review and save", review: "Review configuration",
    save: "Save selection", back: "Back", loading: "Loading models", retry: "Try again",
    error: "Could not access the model preferences.", saved: "Selection saved.",
    names: {
      orchestrator: "Orchestrate", explore: "Explore", propose: "Propose",
      apply: "Apply", verify: "Verify", archive: "Archive", default: "Default",
    },
  },
} as const;

export function ModelosFase({ enviar = fetch }: { enviar?: typeof fetch }) {
  const { idioma } = useIdioma();
  const texto = idiomaModelo[idioma];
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
  const nombre = (fase: Fase) => (texto.names as Record<string, string>)[fase.phase] ?? fase.phase;
  const automatico = (fase: Fase) => {
    const defaultChoice = borrador.default ?? fases.find(item => item.phase === "default")?.defaultModel;
    const agentDefault = fase.phase === "verify" ? defaultChoice ?? fase.defaultModel : fase.defaultModel;
    return `${texto.automatic} (${agentDefault})`;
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
    return error ? <><Aviso tono="error">{texto.error}</Aviso><Boton onClick={() => {
      cambiarError(false);
      reintentar(intento + 1);
    }}>{texto.retry}</Boton></> : <EstadoCarga etiqueta={texto.loading} />;
  }

  return <section className={estilos.panel}>
    <h2>{texto.selection}</h2>
    <p>{texto.keep}</p>
    <p className={estilos.ayuda}>{texto.application} {texto.other}</p>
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
    {guardado && <Aviso tono="info">{texto.saved}</Aviso>}
    {error && <Aviso tono="error">{texto.error}</Aviso>}
    {desactualizado && <><Aviso tono="error">{texto.changed}</Aviso><Boton onClick={() => reintentar(intento + 1)}>{texto.retry}</Boton></>}
    <Boton variante="primario" disabled={!cambios.length || guardando || desactualizado} onClick={() => modal.current?.showModal()}>{texto.preview}</Boton>
    <dialog ref={modal} className={estilos.dialogo} aria-labelledby="modelos-por-fase-confirmar" onCancel={evento => {
      if (guardando) evento.preventDefault();
    }}>
      <h2 id="modelos-por-fase-confirmar">{texto.review}</h2>
      <ul>
        {cambios.map(fase => <li key={fase.phase}>
          {nombre(fase)} · {borrador[fase.phase] ?? automatico(fase)}
        </li>)}
      </ul>
      <div className={estilos.acciones}>
        <Boton disabled={guardando} onClick={() => modal.current?.close()}>{texto.back}</Boton>
        <Boton variante="primario" enCurso={guardando} onClick={() => void guardar()}>{texto.save}</Boton>
      </div>
    </dialog>
  </section>;
}
