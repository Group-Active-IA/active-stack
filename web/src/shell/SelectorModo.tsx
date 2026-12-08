import { useIdioma } from "../i18n/idioma";
import { Segmentado } from "../ui";
import { cambiarModo, useModo, type Modo } from "./modo";

export function SelectorModo() {
  const { t } = useIdioma();
  const modo = useModo();
  return (
    <Segmentado<Modo> etiqueta={t("modo.etiqueta")} valor={modo} cambiar={cambiarModo}
      opciones={[{ valor: "calmo", contenido: t("modo.calmo") }, { valor: "detallado", contenido: t("modo.detallado") }]} />
  );
}
