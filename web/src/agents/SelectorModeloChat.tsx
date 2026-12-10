import { useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso } from "../ui";
import { chatAPI, ErrorCambioChat, type DetallesChat } from "./chatApi";
import { etiquetaEsfuerzo, useCatalogoCodex } from "./modelosCodex";
import { SelectorChip } from "./SelectorChip";
import estilos from "./ChatAgente.module.css";

export interface OpcionesModeloChat {modelos: string[]; esfuerzos: string[]}

/** Modelo y esfuerzo del chat, junto al cuadro de texto: se elige y vale desde el próximo mensaje, sin botón aparte. */
export function SelectorModeloChat({projectId, id, agente, detalles, opciones, informados, bloqueado}: {
  projectId: string;
  id: string;
  agente: string;
  detalles?: DetallesChat;
  opciones?: OpcionesModeloChat;
  /** Modelos que informó el propio agente, con el nombre que él muestra. */
  informados?: {id: string; name: string; overflow?: boolean}[];
  bloqueado: boolean;
}) {
  const { t, idioma } = useIdioma();
  const [aplicando, setAplicando] = useState(false);
  const [fallo, setFallo] = useState<"error" | "ocupado">();
  const codex = agente === "codex";
  // El catálogo de Codex abre un proceso: se pide recién cuando la persona toca un selector.
  const [consultar, setConsultar] = useState(false);
  const catalogo = useCatalogoCodex(codex && consultar ? projectId : undefined);
  const modeloCodex = catalogo.resultado?.modelos?.find(item => item.id === detalles?.model);
  const actualModelo = detalles?.model ? [{id: detalles.model, nombre: detalles.model}] : [];
  const actualEsfuerzo = detalles?.effort ? [detalles.effort] : [];
  const modelos = !codex ? (informados?.length ? informados.map(item => ({id: item.id, nombre: item.overflow ? t("chat.modeloAnterior", item.name) : item.name}))
    : (opciones?.modelos ?? []).map(item => ({id: item, nombre: item})))
    : catalogo.resultado?.modelos ? catalogo.resultado.modelos.map(item => ({id: item.id, nombre: item.name})) : actualModelo;
  const esfuerzos = !codex ? (opciones?.esfuerzos ?? []) : modeloCodex ? modeloCodex.efforts.map(item => item.id) : actualEsfuerzo;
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
  const pedirCatalogo = codex ? () => setConsultar(true) : undefined;
  return <div className={estilos.barra}>
    {modelos.length > 0 && <SelectorChip etiqueta={t("chat.chipModelo")} nombreAccesible={t("chat.selectorModelo")}
      valor={modeloActual} vacio={t("sesiones.predeterminado")} opciones={modelos.map(item => ({id: item.id, nombre: item.nombre}))}
      bloqueado={bloquear} alAbrir={pedirCatalogo} alElegir={elegirModelo} />}
    {esfuerzos.length > 0 && <SelectorChip etiqueta={t("chat.chipEsfuerzo")} nombreAccesible={t("chat.selectorEsfuerzo")}
      valor={detalles?.effort ?? ""} vacio={t("sesiones.predeterminado")}
      opciones={esfuerzos.map(item => ({id: item, nombre: etiquetaEsfuerzo(idioma, item)}))}
      bloqueado={bloquear} alAbrir={pedirCatalogo}
      alElegir={esfuerzo => void aplicar({effort: esfuerzo, model: codex ? modeloActual : undefined})} />}
    {fallo && <Aviso tono={fallo === "ocupado" ? "atencion" : "error"}>{t(fallo === "ocupado" ? "sesiones.cambio.ocupado" : "sesiones.cambio.error")}</Aviso>}
  </div>;
}
