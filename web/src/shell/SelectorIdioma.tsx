import { useIdioma, type Idioma } from "../i18n/idioma";
import estilos from "./SelectorIdioma.module.css";

const OPCIONES: readonly Idioma[] = ["es", "en"];

export function SelectorIdioma() {
  const { idioma, cambiar, t } = useIdioma();
  return (
    <div role="group" aria-label={t("idioma.etiqueta")} className={estilos.grupo}>
      {OPCIONES.map((o) => (
        <button key={o} type="button" aria-pressed={idioma === o} className={estilos.opcion} onClick={() => cambiar(o)}>
          {o.toUpperCase()}
        </button>
      ))}
    </div>
  );
}
