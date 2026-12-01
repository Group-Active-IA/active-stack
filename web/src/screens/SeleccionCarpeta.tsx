import { useId, useRef } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton } from "../ui";
import type { CarpetaTrabajo, DirectorioSesion } from "./terminalApi";
import estilos from "./SeleccionCarpeta.module.css";

const textos = {
  es: {
    donde: "Elegí dónde trabajar", carpeta: "Carpeta de esta sesión", actual: "Usar la carpeta actual",
    separada: "Crear un worktree separado", revisar: "Revisar y continuar",
    compartida: "La carpeta actual ya tiene una sesión abierta.", detalles: "Carpeta actual",
    rama: "Rama", sesiones: "Sesiones abiertas", cambios: "Cambios",
    seConservan: "Se conservan al cerrar", noDisponible: "No disponible",
    confirmar: "Confirmar carpeta de trabajo", abrir: "Abrir sesión", volver: "Volver",
    cuidado: "El worktree con cambios se conserva al cerrar. La rama se mantiene.",
    avisar: "La sesión compartirá archivos con otra terminal activa.",
  },
  en: {
    donde: "Choose where to work", carpeta: "Folder for this session", actual: "Use the current folder",
    separada: "Create a separate worktree", revisar: "Review and continue",
    compartida: "The current folder already has an open session.", detalles: "Current folder",
    rama: "Branch", sesiones: "Open sessions", cambios: "Changes",
    seConservan: "Kept on close", noDisponible: "Unavailable",
    confirmar: "Confirm working folder", abrir: "Open session", volver: "Back",
    cuidado: "Worktrees with changes are kept on close. The branch is retained.",
    avisar: "This session will share files with another active terminal.",
  },
} as const;

export function SeleccionCarpeta({ estado, seleccion, cambiar, ocupado, continuar }: {
  estado: CarpetaTrabajo;
  seleccion: DirectorioSesion;
  cambiar: (dato: DirectorioSesion) => void;
  ocupado: boolean;
  continuar: () => Promise<void>;
}) {
  const { idioma } = useIdioma();
  const t = textos[idioma];
  const id = useId();
  const dialogo = useRef<HTMLDialogElement>(null);

  return <>
    <div className={estilos.columnas}>
      <section className={estilos.tarjeta}>
        <h3>{t.donde}</h3>
        {estado.shared > 0 && <Aviso tono="atencion">{t.compartida}</Aviso>}
        <fieldset>
          <legend>{t.carpeta}</legend>
          <label>
            <input type="radio" name={id} value="current" checked={seleccion === "current"} onChange={() => cambiar("current")} />
            {t.actual}
          </label>
          <label>
            <input type="radio" name={id} value="isolated" checked={seleccion === "isolated"}
              disabled={!estado.createAllowed} onChange={() => cambiar("isolated")} />
            {t.separada}
          </label>
        </fieldset>
        <Boton variante="primario" disabled={ocupado} onClick={() => dialogo.current?.showModal()}>{t.revisar}</Boton>
      </section>
      <section className={estilos.tarjeta}>
        <h3>{t.detalles}</h3>
        <dl>
          <div><dt>{t.rama}</dt><dd>{estado.branch || t.noDisponible}</dd></div>
          <div><dt>{t.sesiones}</dt><dd>{estado.shared}</dd></div>
          <div><dt>{t.cambios}</dt><dd>{t.seConservan}</dd></div>
        </dl>
        <p className={estilos.ruta}>{estado.directory}</p>
      </section>
    </div>
    <dialog ref={dialogo} className={estilos.dialogo} aria-labelledby={id + "-title"} onCancel={evento => {
      if (ocupado) evento.preventDefault();
    }}>
      <h3 id={id + "-title"}>{t.confirmar}</h3>
      <p>{seleccion === "isolated" ? t.separada : t.actual}</p>
      {seleccion === "current" && estado.shared > 0 && <Aviso tono="atencion">{t.avisar}</Aviso>}
      <p>{t.cuidado}</p>
      <div className={estilos.botones}>
        <Boton disabled={ocupado} onClick={() => dialogo.current?.close()}>{t.volver}</Boton>
        <Boton variante="primario" enCurso={ocupado} onClick={() => {
          void continuar().finally(() => dialogo.current?.close());
        }}>{t.abrir}</Boton>
      </div>
    </dialog>
  </>;
}
