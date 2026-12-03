import { useEffect, useState } from "react";
import { DICCIONARIOS, esClaveTexto, useIdioma, type Idioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { chatAPI, type ModeloCodex } from "./chatApi";

type ResultadoCatalogo = {modelos: ModeloCodex[]} | {modelos: null};

export function etiquetaEsfuerzo(idioma: Idioma, id: string) {
  const clave = `codexModelos.niveles.${id}`;
  return esClaveTexto(clave) ? DICCIONARIOS[idioma][clave] : id;
}

export function useCatalogoCodex(projectId?: string) {
  const [carga, setCarga] = useState<{projectId: string; resultado: ResultadoCatalogo}>();
  const [intento, setIntento] = useState(0);

  useEffect(() => {
    if (!projectId) return;
    const control = new AbortController();
    setCarga(undefined);
    const guardar = (resultado: ResultadoCatalogo) => {
      if (!control.signal.aborted) setCarga({projectId, resultado});
    };
    void chatAPI.modelosCodex(projectId,control.signal).then(
      modelos => guardar({modelos}),
      () => guardar({modelos:null}),
    );
    return () => control.abort();
  }, [projectId,intento]);

  return {
    resultado: carga?.projectId === projectId ? carga?.resultado : undefined,
    reintentar: () => setIntento(n => n+1),
  };
}

export function OpcionesChatCodex({resultado, reintentar, opcionRetirada, modelo, esfuerzo, cambiarModelo, cambiarEsfuerzo}: {
  resultado?: ResultadoCatalogo;
  reintentar: () => void;
  opcionRetirada: boolean;
  modelo?: ModeloCodex;
  esfuerzo: string;
  cambiarModelo: (id: string) => void;
  cambiarEsfuerzo: (id: string) => void;
}) {
  const { t, idioma } = useIdioma();

  if (!resultado) return <EstadoCarga etiqueta={t("codexModelos.cargando")} />;
  if (!resultado.modelos?.length) return <>
    <Aviso tono={resultado.modelos ? "info" : "error"}>{resultado.modelos ? t("codexModelos.vacio") : t("codexModelos.error")}</Aviso>
    <Boton onClick={reintentar}>{t("codexModelos.reintentar")}</Boton>
  </>;

  return <>
    {opcionRetirada && <Aviso tono="atencion">{t("codexModelos.retirado")}</Aviso>}
    <Campo como="select" etiqueta={t("codexModelos.modelo")} value={modelo?.id ?? ""} onChange={e => cambiarModelo(e.target.value)}>
      <option value="">{t("codexModelos.predeterminado")}</option>
      {resultado.modelos.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
    </Campo>
    {Boolean(modelo?.efforts.length) && <Campo como="select" etiqueta={t("codexModelos.esfuerzo")} value={esfuerzo} onChange={e => cambiarEsfuerzo(e.target.value)}>
      <option value="">{t("codexModelos.predeterminado")}</option>
      {modelo?.efforts.map(item => <option key={item.id} value={item.id}>{etiquetaEsfuerzo(idioma,item.id)}</option>)}
    </Campo>}
  </>;
}
