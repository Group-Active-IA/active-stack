import { useId, useLayoutEffect, useRef } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton } from "../ui";
import estilos from "./SesionesTerminal.module.css";

const textos = {
  es: {
    cancelar: "Cancelar", confirmar: "Cerrar y olvidar",
    detalle: "Se detendrá el proceso y se eliminará el historial de esta sesión del panel.",
  },
  en: {
    cancelar: "Cancel", confirmar: "Close and forget",
    detalle: "This stops the process and removes this session’s history from the panel.",
  },
} as const;

export function ConfirmarCierreSesion({ titulo, cancelar, confirmar }: {
  titulo: string;
  cancelar: () => void;
  confirmar: () => void;
}) {
  const { idioma } = useIdioma();
  const t = textos[idioma];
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
    <p id={id + "-detalle"}>{t.detalle}</p>
    <div className={estilos.accionesCierre}>
      <Boton autoFocus onClick={() => cerrar(cancelar)}>{t.cancelar}</Boton>
      <Boton variante="primario" onClick={() => cerrar(confirmar)}>{t.confirmar}</Boton>
    </div>
  </dialog>;
}
