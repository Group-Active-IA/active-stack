import { useIdioma, type Idioma } from "../i18n/idioma";
import { Segmentado } from "../ui";

const OPCIONES: readonly Idioma[] = ["es", "en"];

export function SelectorIdioma() {
  const { idioma, cambiar, t } = useIdioma();
  return (
    <Segmentado etiqueta={t("idioma.etiqueta")} valor={idioma} cambiar={cambiar}
      opciones={OPCIONES.map(valor => ({ valor, contenido: valor.toUpperCase() }))} />
  );
}
