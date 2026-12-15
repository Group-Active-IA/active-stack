import { useEffect, useState } from "react";
import { terminalAPI, type CatalogoTerminal, type ConversacionGuardada } from "./terminalApi";

export interface OpcionesTerminal {
  catalogo?: CatalogoTerminal;
  conversaciones: ConversacionGuardada[];
  recortada: boolean;
  fallo: boolean;
}

const sinDatos: OpcionesTerminal = {conversaciones: [], recortada: false, fallo: false};

/** Lo que informa el programa elegido; sin programa no se pide nada. */
export function useCatalogoTerminal(projectId: string, agente: string | undefined): OpcionesTerminal {
  const [estado, setEstado] = useState<{clave: string; datos: OpcionesTerminal}>();
  const clave = agente ? `${projectId}/${agente}` : "";

  useEffect(() => {
    if (!agente) return;
    const control = new AbortController();
    const actualizar = (cambio: Partial<OpcionesTerminal>) => {
      if (control.signal.aborted) return;
      setEstado(previo => ({clave, datos: {...(previo?.clave === clave ? previo.datos : sinDatos), ...cambio}}));
    };
    void terminalAPI.catalogo(projectId, agente, control.signal).then(
      catalogo => actualizar(catalogo.models.length ? {catalogo} : {catalogo, fallo: true}),
      () => actualizar({fallo: true}));
    void terminalAPI.conversaciones(projectId, agente, control.signal).then(
      lista => actualizar({conversaciones: lista.conversations, recortada: lista.truncated}),
      () => actualizar({fallo: true}));
    return () => control.abort();
  }, [projectId, agente, clave]);

  return estado?.clave === clave ? estado.datos : sinDatos;
}
