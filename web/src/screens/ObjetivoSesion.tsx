import { useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton } from "../ui";
import styles from "./IntencionGUI.module.css";

const textos = {
  es: {
    objetivo: "Objetivo del proyecto", copia: "Copiar objetivo", copiado: "Objetivo copiado.",
    error: "No se pudo copiar. Podés seleccionar y copiar el texto del objetivo.",
    borrar: "Quitar borrador", preparar: "Preparar sesión", sinTraspaso: "Este agente no admite recibir el objetivo desde este flujo. Podés copiarlo y pegarlo en el agente.",
    traspaso: "El objetivo aparecerá en el chat para que lo revises y lo envíes.",
  },
  en: {
    objetivo: "Project goal", copia: "Copy goal", copiado: "Goal copied.",
    error: "Copy failed. You can select and copy the goal text.",
    borrar: "Remove draft", preparar: "Prepare session", sinTraspaso: "This agent cannot receive the goal from this flow. You can copy it and paste it into the agent.",
    traspaso: "Review the goal in the chat before sending.",
  },
};

export function ObjetivoSesion({problema, agente, traspaso, preparar, quitar}: {
  problema: string;
  agente?: string;
  traspaso: boolean;
  preparar?: () => void;
  quitar: () => void;
}) {
  const {idioma} = useIdioma();
  const t = textos[idioma];
  const [copia, setCopia] = useState<"ok" | "error">();
  async function copiar() {
    try {
      await navigator.clipboard.writeText(problema);
      setCopia("ok");
    } catch { setCopia("error"); }
  }
  return <section className={styles.panel}>
    <h2>{t.objetivo}</h2>
    <p className={styles.draft}>{problema}</p>
    <p>{traspaso ? t.traspaso : t.sinTraspaso}</p>
    <div className={styles.acciones}>
      {preparar && <Boton variante="primario" onClick={preparar}>{t.preparar}{agente && ` · ${agente}`}</Boton>}
      <Boton onClick={() => void copiar()}>{t.copia}</Boton>
      <Boton onClick={quitar}>{t.borrar}</Boton>
    </div>
    {copia && <Aviso tono={copia}>{copia === "ok" ? t.copiado : t.error}</Aviso>}
  </section>;
}
