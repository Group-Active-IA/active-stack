import { useId, useLayoutEffect, useRef } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton } from "../ui";
import estilos from "./SesionesTerminal.module.css";

export function ConfirmarCierreSesion({ titulo, cancelar, confirmar }: {
  titulo: string;
  cancelar: () => void;
  confirmar: () => void;
}) {
  const { t } = useIdioma();
  const dialogo = useRef<HTMLDialogElement>(null);
  const id = useId();

  useLayoutEffect(() => {
    if (!dialogo.current?.open) dialogo.current?.showModal();
  }, []);

  function cerrar(accion: () => void) {
    dialogo.current?.close();
    accion();
  }

  return <dialog ref={dialogo} className={estilos.cierre} aria-labelledby={id} aria-describedby={id + "-detalle"}
    onCancel={evento => { evento.preventDefault(); cerrar(cancelar); }}>
    <h2 id={id}>{titulo}</h2>
    <p id={id + "-detalle"}>{t("cerrarSesion.detalle")}</p>
    <div className={estilos.accionesCierre}>
      <Boton autoFocus onClick={() => cerrar(cancelar)}>{t("accion.cancelar")}</Boton>
      <Boton variante="peligro" onClick={() => cerrar(confirmar)}>{t("cerrarSesion.confirmar")}</Boton>
    </div>
  </dialog>;
}
