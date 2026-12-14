import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso } from "../ui";
import { chatAPI, ErrorCambioChat, PREDETERMINADO, type DetallesChat, type ModeloInformado } from "./chatApi";
import { modeloEnUso, nombreDeModelo, nombreModeloEnUso } from "./modeloChat";
import { etiquetaEsfuerzo, useCatalogoCodex } from "./modelosCodex";
import { SelectorChip } from "./SelectorChip";
import estilos from "./ChatAgente.module.css";

/** `nombres`: el nombre que el agente informó para cada modelo («Opus 5.5»), el mismo que usa el formulario. */
export interface OpcionesModeloChat {modelos: string[]; esfuerzos: string[]; nombres?: Record<string, string>}

/** Modelo y esfuerzo del chat, junto al cuadro de texto: se elige y vale desde el próximo mensaje, sin botón aparte. */
export function SelectorModeloChat({projectId, id, agente, detalles, opciones, informados, bloqueado, activo = true}: {
  projectId: string;
  id: string;
  agente: string;
  detalles?: DetallesChat;
  opciones?: OpcionesModeloChat;
  /** Modelos que informó el propio agente, con el nombre que él muestra. */
  informados?: ModeloInformado[];
  bloqueado: boolean;
  /** El chat se ve y está conectado: recién entonces se pide el catálogo de Codex. */
  activo?: boolean;
}) {
  const { t, idioma } = useIdioma();
  const [aplicando, setAplicando] = useState(false);
  const [fallo, setFallo] = useState<"error" | "ocupado">();
  const codex = agente === "codex";
  // El catálogo de Codex (`model/list`) abre un proceso corto de Codex, sin pedir nada a un modelo, así que no gasta
  // tokens. Se pide una vez cuando el chat está a la vista, para que el esfuerzo se vea al abrir; si falló, al tocar un selector.
  const [consultar, setConsultar] = useState(false);
  useEffect(() => { if (codex && activo) setConsultar(true); }, [codex, activo]);
  const catalogo = useCatalogoCodex(codex && consultar ? projectId : undefined);
  const modeloCodex = catalogo.resultado?.modelos?.find(item => item.id === detalles?.model);
  const nombreLegible = (modelo: string) => nombreDeModelo(modelo, opciones?.nombres);
  const actualModelo = detalles?.model ? [{id: detalles.model, nombre: detalles.model}] : [];
  const actualEsfuerzo = detalles?.effort ? [detalles.effort] : [];
  const modelos = !codex ? (informados?.length ? informados.map(item => ({id: item.id, nombre: item.overflow ? t("chat.modeloAnterior", item.label || item.name) : item.label || item.name}))
    : (opciones?.modelos ?? []).map(item => ({id: item, nombre: nombreLegible(item)})))
    : catalogo.resultado?.modelos ? catalogo.resultado.modelos.map(item => ({id: item.id, nombre: item.name})) : actualModelo;
  // Claude declara los niveles de cada modelo: se ofrecen solo esos y, si el modelo no admite ninguno, no se muestra el selector.
  const enUso = !codex ? modeloEnUso(informados, detalles) : undefined;
  // Si el modelo no está en el catálogo del agente, el servidor informa lo que la documentación oficial dice de él (Haiku 4.5 no admite esfuerzo).
  const declarado = enUso ?? (detalles?.supportsEffort !== undefined ? {supportsEffort: detalles.supportsEffort, efforts: detalles.efforts} : undefined);
  const nivelesClaude = declarado?.supportsEffort === false ? []
    : declarado?.efforts?.length ? declarado.efforts.map(item => item.id) : (opciones?.esfuerzos ?? []);
  const esfuerzos = !codex ? nivelesClaude : modeloCodex ? modeloCodex.efforts.map(item => item.id) : actualEsfuerzo;
  if (modelos.length === 0 && esfuerzos.length === 0) return null;

  async function aplicar(cambio: {model?: string; effort?: string}) {
    setAplicando(true);
    setFallo(undefined);
    try {
      await chatAPI.configurar(projectId, id, cambio);
    } catch (error) {
      setFallo(error instanceof ErrorCambioChat && error.ocupado ? "ocupado" : "error");
    } finally { setAplicando(false); }
  }

  function elegirModelo(modelo: string) {
    if (!modelo) return;
    // Un esfuerzo de Codex pertenece a su modelo: se conserva si el nuevo lo admite y, si no, se usa el suyo por defecto.
    const nuevo = catalogo.resultado?.modelos?.find(item => item.id === modelo);
    const actual = detalles?.effort;
    const esfuerzo = !codex ? undefined : actual && nuevo?.efforts.some(item => item.id === actual) ? actual : nuevo?.defaultEffort;
    void aplicar({model: modelo, effort: esfuerzo});
  }

  const bloquear = bloqueado || aplicando;
  const modeloActual = detalles?.model ?? "";
  const pedirCatalogo = codex ? () => { if (catalogo.resultado?.modelos === null) catalogo.reintentar(); setConsultar(true); } : undefined;
  // Claude: lo que usa cuando no se elige nada, con el modelo y el esfuerzo reales, y la forma de volver a eso.
  const nombreReal = !codex ? (detalles?.model ? undefined : nombreModeloEnUso(informados, detalles)) : undefined;
  // Con otro modelo elegido, el menú igual dice a cuál vuelve «Predeterminado».
  const nombrePredeterminado = nombreReal ?? (!codex && detalles?.model && detalles.defaultModel
    ? nombreModeloEnUso(informados, {resolvedModel: detalles.defaultModel}) : undefined);
  const predeterminadoModelo = nombrePredeterminado ? t("chat.predeterminadoCon", nombrePredeterminado) : t("sesiones.predeterminado");
  const predeterminadoEsfuerzo = detalles?.defaultEffort ? t("chat.predeterminadoCon", etiquetaEsfuerzo(idioma, detalles.defaultEffort)) : t("sesiones.predeterminado");
  const opcionesModelo = modelos.map(item => ({id: item.id, nombre: item.nombre}));
  const opcionesEsfuerzo = esfuerzos.map(item => ({id: item, nombre: etiquetaEsfuerzo(idioma, item)}));
  // Volver a «Predeterminado» es un cambio en vivo que solo Claude acepta: OpenCode no lo ofrece.
  if (agente === "claude") {
    opcionesModelo.unshift({id: PREDETERMINADO, nombre: predeterminadoModelo});
    opcionesEsfuerzo.unshift({id: PREDETERMINADO, nombre: predeterminadoEsfuerzo});
  }
  const etiquetaModelo = t("chat.chipModelo");
  const etiquetaNivel = t("chat.chipEsfuerzo");
  const nombreDe = (lista: {id: string; nombre: string}[], valor: string) => lista.find(item => item.id === valor)?.nombre;
  // Claude: sin elección, la etiqueta muestra el modelo o nivel reales (o solo el nombre del selector); «Predeterminado» va en el título y el menú.
  const modeloElegido = !codex && Boolean(detalles?.model);
  const textoModelo = codex ? (nombreDe(opcionesModelo, modeloActual) ?? modeloActual ?? "")
    : modeloElegido ? (nombreDe(opcionesModelo, modeloActual) ?? nombreLegible(modeloActual)) : (nombreReal ?? etiquetaModelo);
  const nivelElegido = !codex && Boolean(detalles?.effort);
  const textoNivel = codex ? (nombreDe(opcionesEsfuerzo, detalles?.effort ?? "") ?? detalles?.effort ?? "")
    : nivelElegido ? (nombreDe(opcionesEsfuerzo, detalles!.effort!) ?? detalles!.effort!)
    : detalles?.defaultEffort ? etiquetaEsfuerzo(idioma, detalles.defaultEffort) : etiquetaNivel;
  const actualModeloTexto = codex ? (textoModelo || predeterminadoModelo) : modeloElegido ? textoModelo : predeterminadoModelo;
  const actualNivelTexto = codex ? (textoNivel || predeterminadoEsfuerzo) : nivelElegido ? textoNivel : predeterminadoEsfuerzo;
  return <div className={estilos.barra}>
    {modelos.length > 0 && <SelectorChip etiqueta={etiquetaModelo} nombreAccesible={t("chat.selectorModelo")}
      valor={codex ? modeloActual : modeloActual || PREDETERMINADO} vacio={predeterminadoModelo} opciones={opcionesModelo}
      texto={textoModelo || predeterminadoModelo}
      descripcion={`${etiquetaModelo}: ${actualModeloTexto}`} nombreBoton={t("chat.elegirModelo", actualModeloTexto)}
      bloqueado={bloquear} alAbrir={pedirCatalogo} alElegir={elegirModelo} />}
    {esfuerzos.length > 0 && <SelectorChip etiqueta={etiquetaNivel} nombreAccesible={t("chat.selectorEsfuerzo")}
      valor={codex ? (detalles?.effort ?? "") : (detalles?.effort || PREDETERMINADO)} vacio={predeterminadoEsfuerzo}
      opciones={opcionesEsfuerzo} texto={textoNivel || predeterminadoEsfuerzo}
      descripcion={`${etiquetaNivel}: ${actualNivelTexto}`} nombreBoton={t("chat.elegirEsfuerzo", actualNivelTexto)}
      bloqueado={bloquear} alAbrir={pedirCatalogo}
      alElegir={esfuerzo => void aplicar({effort: esfuerzo, model: codex ? modeloActual : undefined})} />}
    {fallo && <Aviso tono={fallo === "ocupado" ? "atencion" : "error"}>{t(fallo === "ocupado" ? "sesiones.cambio.ocupado" : "sesiones.cambio.error")}</Aviso>}
  </div>;
}
