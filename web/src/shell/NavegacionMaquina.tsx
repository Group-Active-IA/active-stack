import { useIdioma } from "../i18n/idioma";
import estilos from "./NavegacionMaquina.module.css";
import { ENLACES_MAQUINA, SECCIONES_MAQUINA, type Ruta } from "./rutas";

export function NavegacionMaquina({ actual }: { actual: Ruta }) {
  const { t } = useIdioma();

  function enlaces(rutas: readonly Ruta[]) {
    return rutas.map(({ ruta, texto }) => (
      <li key={ruta}>
        <a
          href={"#/" + ruta}
          aria-current={actual.ruta === ruta ? "page" : actual.ruta.startsWith(ruta + "/") ? "location" : undefined}
        >
          {t(texto)}
        </a>
      </li>
    ));
  }

  return (
    <nav aria-label={t("nav.seccionesMaquina")} className={estilos.nav}>
      <ul className={estilos.secciones}>{enlaces(SECCIONES_MAQUINA)}</ul>
      <ul className={estilos.secundarias}>{enlaces(ENLACES_MAQUINA)}</ul>
    </nav>
  );
}
