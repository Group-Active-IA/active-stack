import { useImperativeHandle, useRef, type ReactNode, type Ref } from "react";
import { useIdioma } from "../i18n/idioma";
import { Pestanas } from "../ui";
import styles from "./PanelSesion.module.css";

interface DatosSesion {
  agentName: string;
  directory: string;
  branch?: string;
  mode?: string;
  workItem?: { id: string; title: string; mode?: string };
}

export interface ControlPanelSesion {
  enfocarAccion: () => void;
}

export function PanelSesion({ sesion, acciones, detalles, ref }: {
  sesion: DatosSesion;
  acciones?: ReactNode;
  detalles?: readonly { etiqueta: string; valor?: string }[];
  ref?: Ref<ControlPanelSesion>;
}) {
  const { t } = useIdioma();
  const contenedor = useRef<HTMLElement>(null);
  useImperativeHandle(ref, () => ({
    enfocarAccion() {
      // Acción is the first tab. Activating the existing tab preserves the pending request state.
      const accion = contenedor.current?.querySelector<HTMLButtonElement>('[role="tab"]');
      accion?.click();
      accion?.focus();
    },
  }), []);

  const modo = sesion.workItem?.mode ?? sesion.mode;
  const campos = [
    { etiqueta: t("panelSesion.agente"), valor: sesion.agentName },
    { etiqueta: t("panelSesion.carpeta"), valor: sesion.directory },
    { etiqueta: t("comun.rama"), valor: sesion.branch },
    { etiqueta: t("panelSesion.ficha"), valor: sesion.workItem ? `${sesion.workItem.id} · ${sesion.workItem.title}` : undefined },
    { etiqueta: t("panelSesion.modo"), valor: modo === "foundation" ? t("panelSesion.fundacion") : modo === "SDD" || modo === "ODD" ? modo : undefined },
    ...(detalles ?? []),
  ];

  return <aside ref={contenedor} className={styles.panel} aria-label={t("panelSesion.panel")}>
    <Pestanas etiqueta={t("panelSesion.panel")} inicial={acciones == null ? 1 : 0} pestanas={[
      { id: "accion", etiqueta: t("panelSesion.accion"), contenido: <div className={styles.acciones}>{acciones ?? <p>{t("panelSesion.sinAccion")}</p>}</div> },
      { id: "detalles", etiqueta: t("panelSesion.detalles"), contenido: <dl className={styles.detalles}>
        {campos.map(({etiqueta, valor}) => valor && <div key={etiqueta}>
          <dt>{etiqueta}</dt><dd>{valor}</dd>
        </div>)}
      </dl> },
    ]} />
  </aside>;
}
