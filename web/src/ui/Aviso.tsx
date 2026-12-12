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
// `accion`: un botón que va dentro de la tarjeta, al final (por ejemplo «Instalar»).
export function Aviso({ tono, titulo, accion, children }: { tono: Tono; titulo?: string; accion?: ReactNode; children: ReactNode }) {
  return (
    <div role={tono === "error" ? "alert" : "status"} className={`${estilos.aviso} ${estilos[tono]}`}>
      <Icono nombre={ICONOS[tono]} />
      <div className={estilos.texto}>
        {titulo && <Insignia tono={tono}>{titulo}</Insignia>}
        <span>{children}</span>
      </div>
      {accion && <div className={estilos.accion}>{accion}</div>}
    </div>
  );
}
