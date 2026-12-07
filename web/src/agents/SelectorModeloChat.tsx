import { useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Campo } from "../ui";
import { chatAPI, ErrorCambioChat, type DetallesChat } from "./chatApi";
import { etiquetaEsfuerzo, useCatalogoCodex } from "./modelosCodex";
import estilos from "./ChatAgente.module.css";

export interface OpcionesModeloChat {modelos: string[]; esfuerzos: string[]}

/** Modelo y esfuerzo del chat, junto al cuadro de texto: se elige y vale desde el próximo mensaje, sin botón aparte. */
export function SelectorModeloChat({projectId, id, agente, detalles, opciones, bloqueado}: {
  projectId: string;
  id: string;
  agente: string;
  detalles?: DetallesChat;
  opciones?: OpcionesModeloChat;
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
  const modelos = !codex ? (opciones?.modelos ?? []).map(item => ({id: item, nombre: item}))
    : catalogo.resultado?.modelos ? catalogo.resultado.modelos.map(item => ({id: item.id, nombre: item.name})) : actualModelo;
  const esfuerzos = !codex ? (opciones?.esfuerzos ?? []) : modeloCodex ? modeloCodex.efforts.map(item => item.id) : actualEsfuerzo;
  const pedirCatalogo = codex ? {onFocus: () => setConsultar(true), onPointerDown: () => setConsultar(true)} : {};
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
  const hayActual = modelos.some(item => item.id === modeloActual);
  return <div className={estilos.barra}>
    {modelos.length > 0 && <span className={estilos.chip}>
      <span aria-hidden="true">{t("chat.chipModelo")}:</span>
      <Campo como="select" aria-label={t("chat.selectorModelo")} className={estilos.selector}
        value={modeloActual} disabled={bloquear} {...pedirCatalogo} onChange={e => elegirModelo(e.target.value)}>
        {!hayActual && <option value="" disabled>{modeloActual || t("sesiones.predeterminado")}</option>}
        {modelos.map(item => <option key={item.id} value={item.id}>{item.nombre}</option>)}
      </Campo>
    </span>}
    {esfuerzos.length > 0 && <span className={estilos.chip}>
      <span aria-hidden="true">{t("chat.chipEsfuerzo")}:</span>
      <Campo como="select" aria-label={t("chat.selectorEsfuerzo")} className={estilos.selector}
        value={detalles?.effort ?? ""} disabled={bloquear} {...pedirCatalogo} onChange={e => e.target.value && void aplicar({effort: e.target.value, model: codex ? modeloActual : undefined})}>
        {!detalles?.effort && <option value="" disabled>{t("sesiones.predeterminado")}</option>}
        {esfuerzos.map(item => <option key={item} value={item}>{etiquetaEsfuerzo(idioma, item)}</option>)}
      </Campo>
    </span>}
    {fallo && <Aviso tono={fallo === "ocupado" ? "atencion" : "error"}>{t(fallo === "ocupado" ? "sesiones.cambio.ocupado" : "sesiones.cambio.error")}</Aviso>}
  </div>;
}
