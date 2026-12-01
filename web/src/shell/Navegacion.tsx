import { useIdioma } from "../i18n/idioma";
import { Icono } from "../ui/Icono";
import estilos from "./Navegacion.module.css";
import { GRUPOS, RUTAS } from "./rutas";

interface Props {
  actual: string;
  id: string;
  /** En el ancho chico la navegación está plegada y se abre con el botón de menú. */
  abierta: boolean;
  alSeleccionar: (ruta: string) => void;
}

export function Navegacion({ actual, id, abierta, alSeleccionar }: Props) {
  const { t } = useIdioma();
  return (
    <nav id={id} aria-label={t("nav.principal")} className={`${estilos.nav} ${abierta ? estilos.abierta : ""}`}>
      {GRUPOS.map((g) => (
        <section key={g.grupo}>
          <h2 className={estilos.titulo}>{t(g.texto)}</h2>
          <ul className={estilos.lista}>
            {RUTAS.filter((r) => r.grupo === g.grupo).map((r) => (
              <li key={r.ruta}>
                <a
                  href={`#/${r.ruta}`}
                  title={t(r.texto)}
                  className={estilos.enlace}
                  aria-current={r.ruta === actual ? "page" : undefined}
                  onClick={() => alSeleccionar(r.ruta)}
                >
                  <Icono nombre={r.icono} clase={estilos.icono} />
                  <span className={estilos.etiqueta}>{t(r.texto)}</span>
                </a>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </nav>
  );
}
