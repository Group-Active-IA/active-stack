import { useIdioma } from "../i18n/idioma";
import type { Proyecto } from "../screens/proyectosApi";
import { Icono } from "../ui/Icono";
import estilos from "./Navegacion.module.css";
import { RUTAS, RUTA_MAQUINA, rutaProyecto, type Ruta } from "./rutas";

interface Props {
  actual?: Ruta;
  proyecto: Proyecto | null;
  id: string;
  /** En el ancho chico la navegación está plegada y se abre con el botón de menú. */
  abierta: boolean;
  compacta: boolean;
  alSeleccionar: (ruta: string) => void;
}

export function Navegacion({ actual, proyecto, id, abierta, compacta, alSeleccionar }: Props) {
  const { t } = useIdioma();

  function enlaces(rutas: readonly Ruta[]) {
    return rutas.map(r => {
      const destino = proyecto ? rutaProyecto(proyecto.id, r.ruta) : r.ruta;
      return (
        <li key={r.ruta}>
          <a
            href={"#/" + destino}
            title={compacta ? undefined : t(r.texto)}
            className={estilos.enlace}
            aria-current={r.ruta === actual?.ruta ? "page" : actual?.ruta.startsWith(r.ruta + "/") ? "location" : undefined}
            onClick={() => alSeleccionar(destino)}
          >
            <Icono nombre={r.icono} clase={estilos.icono} />
            <span className={estilos.etiqueta}>{t(r.texto)}</span>
          </a>
        </li>
      );
    });
  }

  return (
    <nav
      id={id}
      aria-label={t("nav.principal")}
      className={[estilos.nav, abierta && estilos.abierta, compacta && estilos.compacta].filter(Boolean).join(" ")}
    >
      {proyecto ? <>
        <a href="#/proyectos" title={compacta ? undefined : t("nav.todosProyectos")} className={estilos.enlace} onClick={() => alSeleccionar("proyectos")}>
          <Icono nombre="carpeta" clase={estilos.icono} />
          <span className={estilos.etiqueta}>{t("nav.todosProyectos")}</span>
        </a>
        <p className={estilos.contexto}>{proyecto.name}</p>
        <ul className={estilos.listaProyecto} aria-label={proyecto.name}>{enlaces(RUTAS.filter(r => r.grupo === "proyecto"))}</ul>
      </> : (
        <ul className={estilos.lista}>
          {enlaces(RUTAS.filter(r => r.grupo === "interfaz"))}
          <li>
            <a
              href={"#/" + RUTA_MAQUINA}
              title={compacta ? undefined : t("nav.grupo.maquina")}
              className={estilos.enlace}
              aria-current={actual?.grupo === "maquina" ? "location" : undefined}
              onClick={() => alSeleccionar(RUTA_MAQUINA)}
            >
              <Icono nombre="computadora" clase={estilos.icono} />
              <span className={estilos.etiqueta}>{t("nav.grupo.maquina")}</span>
            </a>
          </li>
        </ul>
      )}
    </nav>
  );
}
