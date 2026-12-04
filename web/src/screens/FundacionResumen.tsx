import { useEffect, useState } from "react";
import { fetchAPI } from "../generic/api";
import { esClaveTexto, useIdioma } from "../i18n/idioma";

interface Vista { status: string; step?: string }

// Una sola fila de la franja de contexto: dónde está la fundación del proyecto.
// Lee el mismo estado que la pestaña Fundación; si no puede, dice «Sin dato».
export function FundacionResumen({ projectId, enviar = fetch }: { projectId: string; enviar?: typeof fetch }) {
  const { t } = useIdioma();
  const [vista, guardar] = useState<Vista | null | undefined>(undefined);

  useEffect(() => {
    const control = new AbortController();
    void (async () => {
      try {
        const r = await fetchAPI(`/api/v1/projects/${encodeURIComponent(projectId)}/foundation`, { signal: control.signal }, enviar);
        if (!r.ok) throw Error("foundation unavailable");
        const cuerpo = await r.json() as Vista;
        if (!control.signal.aborted) guardar(cuerpo);
      } catch {
        if (!control.signal.aborted) guardar(null);
      }
    })();
    return () => control.abort();
  }, [projectId, enviar]);

  const clave = vista?.step ? `fundacion.phases.${vista.step}` : "";
  const fase = vista?.step && esClaveTexto(clave) ? t(clave) : vista?.step;
  let texto = t("contexto.sinDato");
  if (vista === undefined) texto = t("contexto.cargando");
  else if (vista?.status === "missing") texto = t("contexto.fundacionSinIniciar");
  else if (vista?.status === "available") {
    texto = vista.step === "done" ? t("contexto.fundacionCompleta")
      : fase ? t("contexto.fundacionEnCurso", fase) : t("contexto.fundacionEnCursoSinFase");
  }
  return <div><dt>{t("contexto.fundacion")}</dt><dd>{texto}</dd></div>;
}
