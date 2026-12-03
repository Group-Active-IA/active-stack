import type { ReactNode } from "react";
import estilos from "./Aviso.module.css";
import { Insignia } from "./Insignia";
import { Icono, type NombreIcono } from "./Icono";
import type { Tono } from "./tipos";

const ICONOS: Record<Tono, NombreIcono> = {
  ok: "correcto",
  atencion: "atencion",
  error: "error",
  info: "informacion",
  neutro: "ausente",
};

// El error interrumpe (alert); lo demás se anuncia sin interrumpir (status).
export function Aviso({ tono, titulo, children }: { tono: Tono; titulo?: string; children: ReactNode }) {
  return (
    <div role={tono === "error" ? "alert" : "status"} className={`${estilos.aviso} ${estilos[tono]}`}>
      <Icono nombre={ICONOS[tono]} />
      <div className={estilos.texto}>
        {titulo && <Insignia tono={tono}>{titulo}</Insignia>}
        <span>{children}</span>
      </div>
    </div>
  );
}
