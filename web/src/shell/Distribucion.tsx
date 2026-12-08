import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import logo from "../../../design-system/assets/logo.svg";
import { useIdioma } from "../i18n/idioma";
import type { Proyecto } from "../screens/proyectosApi";
import { Boton } from "../ui/Boton";
import { Icono } from "../ui/Icono";
import type { Ruta } from "./rutas";
import estilos from "./Distribucion.module.css";
import { NOMBRE_MARCA } from "./marca";
import { PaletaComandos } from "./PaletaComandos";
import { Navegacion } from "./Navegacion";
import { PreferenciasMenu } from "./PreferenciasMenu";

const CLAVE_BARRA = "active-stack.barra";

/** La barra arranca plegada (solo íconos); la elección de la persona se recuerda. */
function barraPlegadaGuardada(): boolean {
  try { return localStorage.getItem(CLAVE_BARRA) !== "abierta"; } catch { return true; }
}

export function Distribucion({ actual, ruta, proyecto, children }: { actual: string; ruta?: Ruta; proyecto: Proyecto | null; children: ReactNode }) {
  const { t } = useIdioma();
  const idNav = useId();
  const menu = useRef<HTMLButtonElement>(null);
  const [abierto, setAbierto] = useState(false);
  const [compacta, setCompacta] = useState(barraPlegadaGuardada);
  const accionBarra = t(compacta ? "nav.expandir" : "nav.contraer");

  useEffect(() => {
    setAbierto(false);
  }, [actual]);

  function seleccionarRuta(ruta: string) {
    if (!abierto) return;
    setAbierto(false);
    if (ruta === actual) menu.current?.focus();
  }

  return (
    <div className={compacta ? estilos.app + " " + estilos.compacta : estilos.app}>
      <aside className={abierto ? estilos.lateral + " " + estilos.abierta : estilos.lateral} onKeyDown={evento => {
        if (evento.key === "Escape" && abierto && !evento.defaultPrevented &&
            menu.current && getComputedStyle(menu.current).display !== "none") {
          evento.preventDefault();
          setAbierto(false);
          menu.current.focus();
        }
      }}>
        <div className={estilos.cabeceraLateral}>
          <div className={estilos.marca}>
            <img src={logo} alt="" className={estilos.logo} />
            <div className={estilos.textoMarca}>
              <span className={estilos.nombre}>{NOMBRE_MARCA}</span>
              <span className={estilos.subtitulo}>{t("nav.panelLocal")}</span>
            </div>
          </div>
          <Boton
            variante="lateral"
            className={estilos.controlBarra}
            aria-label={accionBarra}
            title={accionBarra}
            aria-expanded={!compacta}
            aria-controls={idNav}
            icono={<Icono nombre={compacta ? "expandirBarra" : "contraerBarra"} clase={estilos.iconoControl} />}
            onClick={() => setCompacta(valor => {
              try { localStorage.setItem(CLAVE_BARRA, valor ? "abierta" : "plegada"); } catch { /* sin almacenamiento: vale solo en esta pestaña */ }
              return !valor;
            })}
          />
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
        <Navegacion actual={ruta} proyecto={proyecto} id={idNav} abierta={abierto} compacta={compacta} alSeleccionar={seleccionarRuta} />
        <div className={estilos.preferencias}><PreferenciasMenu /></div>
        <div className={estilos.local} title={t("nav.local")}>
          <span className={estilos.punto} aria-hidden="true" />
          <span className={estilos.textoLocal}>{t("nav.local")}</span>
          <span className={estilos.direccion}>{window.location.host}</span>
        </div>
      </aside>
      <main className={estilos.principal}>{children}</main>
      <PaletaComandos proyecto={proyecto} />
    </div>
  );
}
