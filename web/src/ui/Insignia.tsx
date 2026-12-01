import type { ReactNode } from "react";
import estilos from "./Insignia.module.css";
import type { Tono } from "./tipos";

// Informa, no se toca. Siempre lleva texto: el color nunca es lo único que dice el estado.
export function Insignia({ tono, children }: { tono: Tono; children: ReactNode }) {
  return <span className={`${estilos.insignia} ${estilos[tono]}`}>{children}</span>;
}
