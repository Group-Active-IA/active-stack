import { useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton } from "../ui";
import { vaciarSalidaGuardadaDe } from "./TerminalViewport";
import { terminalAPI } from "./terminalApi";
import estilos from "./SesionesTerminal.module.css";

export function GuardarSesion({projectId, activo, alCambiar}: {
  projectId:string; activo:boolean; alCambiar:(activo:boolean, borrada?:boolean)=>void;
}) {
  const { t } = useIdioma();
  const dialogo = useRef<HTMLDialogElement>(null);
  const [ocupado,setOcupado] = useState(false);
  const [error,setError] = useState(false);
  const [borrada,setBorrada] = useState(false);

  async function actualizar(activar:boolean, borrar = false) {
    if (ocupado) return;
    setOcupado(true); setError(false); setBorrada(false);
    try {
      if (borrar) {
        await terminalAPI.borrar(projectId);
        vaciarSalidaGuardadaDe(projectId);
      }
      else await terminalAPI.guardar(projectId,activar);
      alCambiar(activar,borrar);
      setBorrada(borrar);
      if (dialogo.current?.open) dialogo.current.close();
    } catch {
      setError(true);
      if (dialogo.current?.open) dialogo.current.close();
    } finally { setOcupado(false); }
  }

  return <section className={estilos.panel}>
    <h2>{t("guardarSesion.titulo")}</h2>
    <label className={estilos.guardar}><input type="checkbox" checked={activo} disabled={ocupado}
      onChange={e => void actualizar(e.target.checked)} />{t("guardarSesion.guardar")}</label>
    <p>{t("guardarSesion.nota")}</p>
    <Boton disabled={ocupado} onClick={() => dialogo.current?.showModal()}>{t("guardarSesion.borrar")}</Boton>
    {error && <Aviso tono="error">{t("guardarSesion.error")}</Aviso>}
    {borrada && <p role="status">{t("guardarSesion.listo")}</p>}
    <dialog ref={dialogo} aria-labelledby="borrar-terminal-titulo">
      <h2 id="borrar-terminal-titulo">{t("guardarSesion.confirmar")}</h2>
      <p>{t("guardarSesion.aviso")}</p>
      <div className={estilos.sesiones}>
        <Boton disabled={ocupado} onClick={() => dialogo.current?.close()}>{t("accion.volver")}</Boton>
        <Boton variante="peligro" enCurso={ocupado} onClick={() => void actualizar(false,true)}>{t("guardarSesion.borrar")}</Boton>
      </div>
    </dialog>
  </section>;
}
