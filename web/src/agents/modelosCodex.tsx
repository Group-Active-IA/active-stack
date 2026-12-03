import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, Campo, EstadoCarga } from "../ui";
import { chatAPI, type ModeloCodex } from "./chatApi";

type ResultadoCatalogo = {modelos: ModeloCodex[]} | {modelos: null};

const textos = {
  es: {
    modelo:"Modelo", esfuerzo:"Esfuerzo de razonamiento", predeterminado:"Predeterminado de Codex",
    cargando:"Cargando modelos de Codex", reintentar:"Volver a consultar modelos",
    error:"No se pudieron consultar los modelos de Codex. Podés abrir el chat con sus valores predeterminados.",
    vacio:"Codex no informó modelos para elegir. Podés abrir el chat con sus valores predeterminados.",
    retirado:"La opción que habías elegido ya no está disponible. Revisá la selección antes de abrir el chat.",
    niveles:{none:"Sin esfuerzo", minimal:"Mínimo", low:"Bajo", medium:"Medio", high:"Alto", xhigh:"Muy alto", max:"Máximo"},
  },
  en: {
    modelo:"Model", esfuerzo:"Reasoning effort", predeterminado:"Codex default",
    cargando:"Loading Codex models", reintentar:"Check for models again",
    error:"The Codex models could not be loaded. You can start the chat with its defaults.",
    vacio:"Codex did not list any selectable models. You can start the chat with its defaults.",
    retirado:"Your previous choice is no longer available. Check the selection before opening the chat.",
    niveles:{none:"None", minimal:"Minimal", low:"Low", medium:"Medium", high:"High", xhigh:"Extra high", max:"Maximum"},
  },
} as const;

export function etiquetaEsfuerzo(idioma: keyof typeof textos, id: string) {
  const niveles = textos[idioma].niveles;
  return Object.hasOwn(niveles,id) ? niveles[id as keyof typeof niveles] : id;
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
  const {idioma} = useIdioma();
  const t = textos[idioma];

  if (!resultado) return <EstadoCarga etiqueta={t.cargando} />;
  if (!resultado.modelos?.length) return <>
    <Aviso tono={resultado.modelos ? "info" : "error"}>{resultado.modelos ? t.vacio : t.error}</Aviso>
    <Boton onClick={reintentar}>{t.reintentar}</Boton>
  </>;

  return <>
    {opcionRetirada && <Aviso tono="atencion">{t.retirado}</Aviso>}
    <Campo como="select" etiqueta={t.modelo} value={modelo?.id ?? ""} onChange={e => cambiarModelo(e.target.value)}>
      <option value="">{t.predeterminado}</option>
      {resultado.modelos.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
    </Campo>
    {Boolean(modelo?.efforts.length) && <Campo como="select" etiqueta={t.esfuerzo} value={esfuerzo} onChange={e => cambiarEsfuerzo(e.target.value)}>
      <option value="">{t.predeterminado}</option>
      {modelo?.efforts.map(item => <option key={item.id} value={item.id}>{etiquetaEsfuerzo(idioma,item.id)}</option>)}
    </Campo>}
  </>;
}
