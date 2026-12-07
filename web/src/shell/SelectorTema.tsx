import { useIdioma } from "../i18n/idioma";
import { Segmentado } from "../ui";
import { cambiarTema, useTema, type Tema } from "./tema";

export function SelectorTema() {
  const { t } = useIdioma();
  const tema = useTema();
  return (
    <Segmentado<Tema> etiqueta={t("tema.etiqueta")} valor={tema} cambiar={cambiarTema}
      opciones={[{ valor: "claro", contenido: t("tema.claro") }, { valor: "oscuro", contenido: t("tema.oscuro") }]} />
  );
}
