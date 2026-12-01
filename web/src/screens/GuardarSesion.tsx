import { useRef, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton } from "../ui";
import { terminalAPI } from "./terminalApi";
import estilos from "./SesionesTerminal.module.css";

const textos = {
  es:{titulo:"Guardado de la sesión", guardar:"Guardar copia del contenido en este proyecto",
    nota:"Se conservan los metadatos. La copia guarda hasta 256 KiB de salida desde que se activa.",
    borrar:"Borrar copia del contenido", confirmar:"Borrar la copia", aviso:"Se eliminará la copia del proyecto y se desactivará el guardado.",
    cancelar:"Volver", error:"No se pudo actualizar el guardado.", listo:"Se borró la copia guardada."},
  en:{titulo:"Session storage", guardar:"Save a copy of this project's terminal output",
    nota:"Session metadata is retained. Up to 256 KiB of output is saved after you enable recording.",
    borrar:"Delete saved content", confirmar:"Delete the copy", aviso:"The project copy will be deleted and recording will turn off.",
    cancelar:"Back", error:"Session storage could not be updated.", listo:"The saved copy was deleted."},
} as const;

export function GuardarSesion({projectId, activo, alCambiar}: {
  projectId:string; activo:boolean; alCambiar:(activo:boolean, borrada?:boolean)=>void;
}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const dialogo = useRef<HTMLDialogElement>(null);
  const [ocupado,setOcupado] = useState(false);
  const [error,setError] = useState(false);
  const [borrada,setBorrada] = useState(false);

  async function actualizar(activar:boolean, borrar = false) {
    if (ocupado) return;
    setOcupado(true); setError(false); setBorrada(false);
    try {
      if (borrar) await terminalAPI.borrar(projectId);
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
    <h2>{t.titulo}</h2>
    <label className={estilos.guardar}><input type="checkbox" checked={activo} disabled={ocupado}
      onChange={e => void actualizar(e.target.checked)} />{t.guardar}</label>
    <p>{t.nota}</p>
    <Boton disabled={ocupado} onClick={() => dialogo.current?.showModal()}>{t.borrar}</Boton>
    {error && <Aviso tono="error">{t.error}</Aviso>}
    {borrada && <p role="status">{t.listo}</p>}
    <dialog ref={dialogo} aria-labelledby="borrar-terminal-titulo">
      <h2 id="borrar-terminal-titulo">{t.confirmar}</h2>
      <p>{t.aviso}</p>
      <div className={estilos.sesiones}>
        <Boton disabled={ocupado} onClick={() => dialogo.current?.close()}>{t.cancelar}</Boton>
        <Boton variante="primario" enCurso={ocupado} onClick={() => void actualizar(false,true)}>{t.borrar}</Boton>
      </div>
    </dialog>
  </section>;
}
