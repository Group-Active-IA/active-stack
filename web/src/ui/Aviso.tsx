import type { ReactNode } from "react";
import estilos from "./Aviso.module.css";
import { Insignia } from "./Insignia";
import type { Tono } from "./tipos";

// El error interrumpe (alert); lo demás se anuncia sin interrumpir (status).
export function Aviso({ tono, titulo, children }: { tono: Tono; titulo?: string; children: ReactNode }) {
  return (
    <div role={tono === "error" ? "alert" : "status"} className={`${estilos.aviso} ${estilos[tono]}`}>
      {titulo && <Insignia tono={tono}>{titulo}</Insignia>}
      <span>{children}</span>
    </div>
  );
}
