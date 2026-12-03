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

const textos = {
  es: {
    panel: "Información de la sesión", accion: "Acción", detalles: "Detalles",
    agente: "Agente", carpeta: "Carpeta", rama: "Rama", ficha: "Unidad de trabajo",
    modo: "Modo de trabajo", fundacion: "Pedido de fundación", sinAccion: "Gestioná los pedidos del agente en la terminal.",
  },
  en: {
    panel: "Session information", accion: "Action", detalles: "Details",
    agente: "Agent", carpeta: "Folder", rama: "Branch", ficha: "Work item",
    modo: "Work mode", fundacion: "Foundation request", sinAccion: "Handle agent requests in the terminal.",
  },
} as const;

export function PanelSesion({ sesion, acciones, detalles, ref }: {
  sesion: DatosSesion;
  acciones?: ReactNode;
  detalles?: readonly { etiqueta: string; valor?: string }[];
  ref?: Ref<ControlPanelSesion>;
}) {
  const { idioma } = useIdioma();
  const t = textos[idioma];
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
    { etiqueta: t.agente, valor: sesion.agentName },
    { etiqueta: t.carpeta, valor: sesion.directory },
    { etiqueta: t.rama, valor: sesion.branch },
    { etiqueta: t.ficha, valor: sesion.workItem ? `${sesion.workItem.id} · ${sesion.workItem.title}` : undefined },
    { etiqueta: t.modo, valor: modo === "foundation" ? t.fundacion : modo === "SDD" || modo === "ODD" ? modo : undefined },
    ...(detalles ?? []),
  ];

  return <aside ref={contenedor} className={styles.panel} aria-label={t.panel}>
    <Pestanas etiqueta={t.panel} inicial={acciones == null ? 1 : 0} pestanas={[
      { id: "accion", etiqueta: t.accion, contenido: <div className={styles.acciones}>{acciones ?? <p>{t.sinAccion}</p>}</div> },
      { id: "detalles", etiqueta: t.detalles, contenido: <dl className={styles.detalles}>
        {campos.map(({etiqueta, valor}) => valor && <div key={etiqueta}>
          <dt>{etiqueta}</dt><dd>{valor}</dd>
        </div>)}
      </dl> },
    ]} />
  </aside>;
}
