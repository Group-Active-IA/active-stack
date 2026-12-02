import { useIdioma } from "../i18n/idioma";
import type { Proyecto } from "../screens/proyectosApi";
import { Icono } from "../ui/Icono";
import estilos from "./Navegacion.module.css";
import { GRUPOS_GLOBALES, RUTAS, rutaProyecto, type Ruta } from "./rutas";

interface Props {
  actual?: Ruta;
  proyecto: Proyecto | null;
  id: string;
  /** En el ancho chico la navegación está plegada y se abre con el botón de menú. */
  abierta: boolean;
  alSeleccionar: (ruta: string) => void;
}

export function Navegacion({ actual, proyecto, id, abierta, alSeleccionar }: Props) {
  const { t } = useIdioma();

  function enlaces(rutas: readonly Ruta[]) {
    return <ul className={estilos.lista}>
      {rutas.map(r => {
        const destino = proyecto ? rutaProyecto(proyecto.id, r.ruta) : r.ruta;
        return <li key={r.ruta}>
          <a
            href={"#/" + destino}
            title={t(r.texto)}
            className={estilos.enlace}
            aria-current={r.ruta === actual?.ruta ? "page" : undefined}
            onClick={() => alSeleccionar(destino)}
          >
            <Icono nombre={r.icono} clase={estilos.icono} />
            <span className={estilos.etiqueta}>{t(r.texto)}</span>
          </a>
        </li>;
      })}
    </ul>;
  }

  return (
    <nav id={id} aria-label={t("nav.principal")} className={abierta ? estilos.nav + " " + estilos.abierta : estilos.nav}>
      {proyecto ? <>
        <a href="#/proyectos" title={t("nav.todosProyectos")} className={estilos.enlace} onClick={() => alSeleccionar("proyectos")}>
          <Icono nombre="carpeta" clase={estilos.icono} />
          <span className={estilos.etiqueta}>{t("nav.todosProyectos")}</span>
        </a>
        <h2 className={estilos.contexto}>{proyecto.name}</h2>
        {enlaces(RUTAS.filter(r => r.grupo === "proyecto"))}
      </> : GRUPOS_GLOBALES.map(grupo => <section key={grupo.grupo}>
        {grupo.texto && <h2 className={estilos.titulo}>{t(grupo.texto)}</h2>}
        {enlaces(RUTAS.filter(r => r.grupo === grupo.grupo))}
      </section>)}
    </nav>
  );
}
