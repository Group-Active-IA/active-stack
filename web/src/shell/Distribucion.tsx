import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import logo from "../../../design-system/assets/logo.svg";
import { useIdioma } from "../i18n/idioma";
import type { Proyecto } from "../screens/proyectosApi";
import { Boton } from "../ui/Boton";
import type { Ruta } from "./rutas";
import estilos from "./Distribucion.module.css";
import { NOMBRE_MARCA } from "./marca";
import { Navegacion } from "./Navegacion";
import { SelectorIdioma } from "./SelectorIdioma";

// Barra lateral con íconos y texto en escritorio, solo íconos en el ancho medio y un
// menú plegable en el móvil (D13). No se pierde ninguna entrada en ningún ancho.
export function Distribucion({ actual, ruta, proyecto, children }: { actual: string; ruta?: Ruta; proyecto: Proyecto | null; children: ReactNode }) {
  const { t } = useIdioma();
  const idNav = useId();
  const menu = useRef<HTMLButtonElement>(null);
  const [abierto, setAbierto] = useState(false);

  useEffect(() => {
    setAbierto(false);
  }, [actual]);

  function seleccionarRuta(ruta: string) {
    if (!abierto) return;
    setAbierto(false);
    if (ruta === actual) menu.current?.focus();
  }

  return (
    <div className={estilos.app}>
      <aside className={estilos.lateral}>
        <div className={estilos.marca}>
          <img src={logo} alt="" className={estilos.logo} />
          <div className={estilos.textoMarca}>
            <span className={estilos.nombre}>{NOMBRE_MARCA}</span>
            <span className={estilos.subtitulo}>{t("nav.panelLocal")}</span>
          </div>
        </div>
        <Boton
          ref={menu}
          variante="lateral"
          className={estilos.menu}
          aria-expanded={abierto}
          aria-controls={idNav}
          onClick={() => setAbierto((a) => !a)}
        >
          {t("nav.menu")}
        </Boton>
        <Navegacion actual={ruta} proyecto={proyecto} id={idNav} abierta={abierto} alSeleccionar={seleccionarRuta} />
        <div className={estilos.local} title={t("nav.local")}>
          <span className={estilos.punto} aria-hidden="true" />
          <span className={estilos.textoLocal}>{t("nav.local")}</span>
          <span className={estilos.direccion}>{window.location.host}</span>
        </div>
      </aside>
      <div className={estilos.contenido}>
        <header className={estilos.barra}>
          <SelectorIdioma />
        </header>
        <main className={estilos.principal}>{children}</main>
      </div>
    </div>
  );
}
