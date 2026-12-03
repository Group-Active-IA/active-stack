import { useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton } from "../ui";
import styles from "./IntencionGUI.module.css";

const textos = {
  es: {
    objetivo: "Objetivo del proyecto", ficha: "Unidad de trabajo", ir: "Ir a la sesión", terminal: "Copiá el objetivo para pegarlo en la terminal.", copia: "Copiar objetivo", copiado: "Objetivo copiado.",
    error: "No se pudo copiar. Podés seleccionar y copiar el texto del objetivo.",
    borrar: "Quitar borrador", preparar: "Preparar sesión", sinTraspaso: "Este agente no admite recibir el objetivo desde este flujo. Podés copiarlo y pegarlo en el agente.",
    traspaso: "El objetivo aparecerá en el chat para que lo revises y lo envíes.",
  },
  en: {
    objetivo: "Project goal", ficha: "Work item", ir: "Go to session", terminal: "Copy the goal to paste it in the terminal.", copia: "Copy goal", copiado: "Goal copied.",
    error: "Copy failed. You can select and copy the goal text.",
    borrar: "Remove draft", preparar: "Prepare session", sinTraspaso: "This agent cannot receive the goal from this flow. You can copy it and paste it into the agent.",
    traspaso: "Review the goal in the chat before sending.",
  },
};

export function ObjetivoSesion({problema, agente, traspaso, preparar, quitar, ficha, vinculada, ir}: {
  problema: string;
  agente?: string;
  traspaso: boolean;
  preparar?: () => void;
  ficha?: {mode?: string};
  vinculada?: boolean;
  ir?: () => void;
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
    <h2>{ficha ? t.ficha : t.objetivo}{ficha?.mode && ` · ${ficha.mode}`}</h2>
    <p className={styles.draft}>{problema}</p>
    {!ir && <p>{vinculada ? t.terminal : traspaso ? t.traspaso : t.sinTraspaso}</p>}
    <div className={styles.acciones}>
      {ir && <Boton variante="primario" onClick={ir}>{t.ir}</Boton>}
      {preparar && <Boton variante="primario" onClick={preparar}>{t.preparar}{agente && ` · ${agente}`}</Boton>}
      <Boton onClick={() => void copiar()}>{t.copia}</Boton>
      <Boton onClick={quitar}>{t.borrar}</Boton>
    </div>
    {copia && <Aviso tono={copia}>{copia === "ok" ? t.copiado : t.error}</Aviso>}
  </section>;
}
