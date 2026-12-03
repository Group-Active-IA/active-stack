import { useId, useRef } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton } from "../ui";
import type { CarpetaTrabajo, DirectorioSesion } from "./terminalApi";
import estilos from "./SeleccionCarpeta.module.css";

export function SeleccionCarpeta({ estado, seleccion, cambiar, ocupado, continuar }: {
  estado: CarpetaTrabajo;
  seleccion: DirectorioSesion;
  cambiar: (dato: DirectorioSesion) => void;
  ocupado: boolean;
  continuar: () => Promise<void>;
}) {
  const { t } = useIdioma();
  const id = useId();
  const dialogo = useRef<HTMLDialogElement>(null);

  return <>
    <div className={estilos.columnas}>
      <section className={estilos.tarjeta}>
        <h3>{t("carpetaTrabajo.donde")}</h3>
        {estado.shared > 0 && <Aviso tono="atencion">{t("carpetaTrabajo.compartida")}</Aviso>}
        <fieldset>
          <legend>{t("carpetaTrabajo.carpeta")}</legend>
          <label>
            <input type="radio" name={id} value="current" checked={seleccion === "current"} onChange={() => cambiar("current")} />
            {t("carpetaTrabajo.actual")}
          </label>
          <label>
            <input type="radio" name={id} value="isolated" checked={seleccion === "isolated"}
              disabled={!estado.createAllowed} onChange={() => cambiar("isolated")} />
            {t("carpetaTrabajo.separada")}
          </label>
        </fieldset>
        <Boton variante="primario" disabled={ocupado} onClick={() => dialogo.current?.showModal()}>{t("carpetaTrabajo.revisar")}</Boton>
      </section>
      <section className={estilos.tarjeta}>
        <h3>{t("carpetaTrabajo.detalles")}</h3>
        <dl>
          <div><dt>{t("carpetaTrabajo.rama")}</dt><dd>{estado.branch || t("carpetaTrabajo.noDisponible")}</dd></div>
          <div><dt>{t("carpetaTrabajo.sesiones")}</dt><dd>{estado.shared}</dd></div>
          <div><dt>{t("carpetaTrabajo.cambios")}</dt><dd>{t("carpetaTrabajo.seConservan")}</dd></div>
        </dl>
        <p className={estilos.ruta}>{estado.directory}</p>
      </section>
    </div>
    <dialog ref={dialogo} className={estilos.dialogo} aria-labelledby={id + "-title"} onCancel={evento => {
      if (ocupado) evento.preventDefault();
    }}>
      <h3 id={id + "-title"}>{t("carpetaTrabajo.confirmar")}</h3>
      <p>{seleccion === "isolated" ? t("carpetaTrabajo.separada") : t("carpetaTrabajo.actual")}</p>
      {seleccion === "current" && estado.shared > 0 && <Aviso tono="atencion">{t("carpetaTrabajo.avisar")}</Aviso>}
      <p>{t(seleccion === "isolated" ? "carpetaTrabajo.cuidado" : "carpetaTrabajo.cuidadoActual")}</p>
      <div className={estilos.botones}>
        <Boton disabled={ocupado} onClick={() => dialogo.current?.close()}>{t("carpetaTrabajo.volver")}</Boton>
        <Boton variante="primario" enCurso={ocupado} onClick={() => {
          void continuar().finally(() => dialogo.current?.close());
        }}>{t("carpetaTrabajo.abrir")}</Boton>
      </div>
    </dialog>
  </>;
}
