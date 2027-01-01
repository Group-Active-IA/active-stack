import { useState } from "react";
import { ErrorCambioChat } from "../agents/chatApi";
import { etiquetaEsfuerzo, OpcionesChatCodex, useCatalogoCodex } from "../agents/modelosCodex";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo } from "../ui";
import { ErrorPantallaOcupada } from "./terminalApi";
import estilos from "./SesionesTerminal.module.css";

export interface CambioModelo {model?: string; effort?: string}

/** Cambia el modelo o el esfuerzo de una sesión abierta. El chat lo hace en caliente; la terminal reinicia el proceso con la misma conversación. */
export function CambiarModelo({proyecto, agente, terminal, modelos, nombres = {}, esfuerzos, aplicar}: {
  proyecto: string;
  agente: string;
  terminal: boolean;
  modelos: string[];
  nombres?: Record<string, string>;
  esfuerzos: string[];
  aplicar: (cambio: CambioModelo) => Promise<void>;
}) {
  const { t, idioma } = useIdioma();
  const [abierto, setAbierto] = useState(false);
  const [modelo, setModelo] = useState("");
  const [esfuerzo, setEsfuerzo] = useState("");
  const [estado, setEstado] = useState<"reposo" | "aplicando" | "hecho" | "error" | "ocupado" | "enCurso">("reposo");
  const codex = agente === "codex";
  const catalogo = useCatalogoCodex(abierto && codex ? proyecto : undefined);
  const modeloCodex = catalogo.resultado?.modelos?.find(item => item.id === modelo);
  const esfuerzoCodex = modeloCodex?.efforts.find(item => item.id === esfuerzo);
  const cambio: CambioModelo = codex
    ? {model: modeloCodex?.id, effort: esfuerzoCodex?.id}
    : {model: modelos.includes(modelo) ? modelo : undefined, effort: esfuerzos.includes(esfuerzo) ? esfuerzo : undefined};
  // Un esfuerzo de Codex pertenece a un modelo del catálogo: sin modelo no hay qué enviar.
  const hayCambio = codex ? Boolean(cambio.model) : Boolean(cambio.model || cambio.effort);

  async function enviar() {
    if (!hayCambio || estado === "aplicando") return;
    setEstado("aplicando");
    try {
      await aplicar(cambio);
      setModelo("");
      setEsfuerzo("");
      setEstado("hecho");
    } catch (error) {
      setEstado(error instanceof ErrorPantallaOcupada ? "enCurso"
        : error instanceof ErrorCambioChat && error.ocupado ? "ocupado" : "error");
    }
  }

  return <details className={estilos.opciones} onToggle={e => setAbierto(e.currentTarget.open)}>
    <summary>{t("sesiones.cambio.cambiar")}</summary>
    <div className={estilos.opcionesCuerpo}>
      <p>{t(terminal ? "sesiones.cambio.terminal" : "sesiones.cambio.chat")}</p>
      {codex ? <OpcionesChatCodex resultado={catalogo.resultado} reintentar={catalogo.reintentar} opcionRetirada={false}
        modelo={modeloCodex} esfuerzo={esfuerzoCodex?.id ?? ""} cambiarModelo={id => {setModelo(id); setEsfuerzo("");}} cambiarEsfuerzo={setEsfuerzo} />
        : <>
          {modelos.length > 0 && <Campo como="select" etiqueta={t("sesiones.modelo")} value={modelo} onChange={e => setModelo(e.target.value)}>
            <option value="">{t("sesiones.cambio.sin")}</option>
            {modelos.map(opcion => <option key={opcion} value={opcion}>{nombres[opcion] ?? opcion}</option>)}
          </Campo>}
          {esfuerzos.length > 0 && <Campo como="select" etiqueta={t("sesiones.cambio.esfuerzo")} value={esfuerzo} onChange={e => setEsfuerzo(e.target.value)}>
            <option value="">{t("sesiones.cambio.sin")}</option>
            {esfuerzos.map(opcion => <option key={opcion} value={opcion}>{etiquetaEsfuerzo(idioma, opcion)}</option>)}
          </Campo>}
        </>}
      {estado === "error" && <Aviso tono="error">{t("sesiones.cambio.error")}</Aviso>}
      {estado === "ocupado" && <Aviso tono="atencion">{t("sesiones.cambio.ocupado")}</Aviso>}
      {estado === "enCurso" && <Aviso tono="atencion">{t("sesiones.cambio.enCurso")}</Aviso>}
      {estado === "hecho" && <p role="status">{t("sesiones.cambio.hecho")}</p>}
      <Boton variante="primario" tamano="sm" enCurso={estado === "aplicando"} disabled={!hayCambio} onClick={() => void enviar()}>
        {t("sesiones.cambio.aplicar")}
      </Boton>
    </div>
  </details>;
}
