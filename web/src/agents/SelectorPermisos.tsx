import { useState } from "react";
import { useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import { Aviso, Boton, Campo } from "../ui";
import { chatAPI, type NivelPermiso } from "./chatApi";
import estilos from "./ChatAgente.module.css";

// Estos modos dejan al agente actuar sin preguntar: piden confirmación cada vez.
const PELIGROSOS: readonly NivelPermiso[] = ["bypassPermissions", "danger-full-access"];

/** Permisos del chat. Ofrece solo lo que el agente declara: sus modos propios, o pedir permiso y solo leer. */
export function SelectorPermisos({projectId, id, niveles, actual, bloqueado, alFallar, alCambiar}: {
  projectId: string;
  id: string;
  niveles: NivelPermiso[];
  actual: NivelPermiso;
  bloqueado: boolean;
  alFallar: () => void;
  alCambiar: (nivel: NivelPermiso) => void;
}) {
  const { t } = useIdioma();
  const [pendiente, setPendiente] = useState<NivelPermiso>();

  async function aplicar(nivel: NivelPermiso, confirm: boolean) {
    try {
      await chatAPI.permisos(projectId, id, nivel, confirm);
      alCambiar(nivel);
    } catch { alFallar(); }
    setPendiente(undefined);
  }

  return <div className={estilos.permisos}>
    <Campo como="select" aria-label={t("chat.permisos")} className={estilos.selector} value={actual} disabled={bloqueado}
      onChange={e => {
        const nivel = e.target.value as NivelPermiso;
        if (PELIGROSOS.includes(nivel)) setPendiente(nivel);
        else void aplicar(nivel, false);
      }}>
      {niveles.map(valor => <option key={valor} value={valor}>{t(`chat.permisos.${valor}` as ClaveTexto)}</option>)}
    </Campo>
    {pendiente && <Aviso tono="atencion" titulo={t(`chat.permisos.${pendiente}` as ClaveTexto)}>
      <p>{t("chat.permisos.confirmar")}</p>
      <Boton variante="primario" tamano="sm" onClick={() => void aplicar(pendiente, true)}>{t("chat.permisos.activar")}</Boton>
      <Boton tamano="sm" onClick={() => setPendiente(undefined)}>{t("chat.permisos.cancelar")}</Boton>
    </Aviso>}
  </div>;
}
