import type { ReactNode } from "react";
import { Boton } from "./Boton";
import estilos from "./Segmentado.module.css";

export function Segmentado<T extends string>({ etiqueta, opciones, valor, cambiar, disabled, disposicion = "compacta", className }: {
  etiqueta: string;
  opciones: ReadonlyArray<{ valor: T; contenido: ReactNode }>;
  valor: T;
  cambiar: (valor: T) => void;
  disabled?: boolean;
  disposicion?: "compacta" | "tarjetas";
  className?: string;
}) {
  return (
    <div role="group" aria-label={etiqueta} className={disposicion === "compacta" ? estilos.grupo : className}>
      {opciones.map(opcion => (
        <Boton key={opcion.valor} variante={disposicion === "compacta" ? "fantasma" : "secundario"} tamano="sm"
          aria-pressed={opcion.valor === valor} disabled={disabled} onClick={() => cambiar(opcion.valor)}>
          {opcion.contenido}
        </Boton>
      ))}
    </div>
  );
}
