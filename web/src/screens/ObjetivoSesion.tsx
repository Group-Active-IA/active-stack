import { useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton } from "../ui";
import styles from "./IntencionGUI.module.css";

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
  const { t } = useIdioma();
  const [copia, setCopia] = useState<"ok" | "error">();
  async function copiar() {
    try {
      await navigator.clipboard.writeText(problema);
      setCopia("ok");
    } catch { setCopia("error"); }
  }
  return <section className={styles.panel}>
    <h2>{ficha ? t("objetivoSesion.ficha") : t("objetivoSesion.objetivo")}{ficha?.mode && ` · ${ficha.mode}`}</h2>
    <p className={styles.draft}>{problema}</p>
    {!ir && <p>{vinculada ? t("objetivoSesion.terminal") : traspaso ? t("objetivoSesion.traspaso") : t("objetivoSesion.sinTraspaso")}</p>}
    <div className={styles.acciones}>
      {ir && <Boton variante="primario" onClick={ir}>{t("objetivoSesion.ir")}</Boton>}
      {preparar && <Boton variante="primario" onClick={preparar}>{t("objetivoSesion.preparar")}{agente && ` · ${agente}`}</Boton>}
      <Boton onClick={() => void copiar()}>{t("objetivoSesion.copia")}</Boton>
      <Boton onClick={quitar}>{t("objetivoSesion.borrar")}</Boton>
    </div>
    {copia && <Aviso tono={copia}>{copia === "ok" ? t("objetivoSesion.copiado") : t("objetivoSesion.error")}</Aviso>}
  </section>;
}
