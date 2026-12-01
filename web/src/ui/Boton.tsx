import type { ButtonHTMLAttributes } from "react";
import estilos from "./Boton.module.css";

type Props = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "className"> & {
  variante?: "primario" | "secundario";
  /** En curso: no acepta otra activación y se anuncia a los lectores de pantalla. */
  enCurso?: boolean;
};

export function Boton({ variante = "secundario", enCurso = false, onClick, type = "button", children, ...resto }: Props) {
  return (
    <button
      {...resto}
      type={type}
      className={`${estilos.boton} ${estilos[variante]}`}
      aria-busy={enCurso || undefined}
      aria-disabled={enCurso || undefined}
      onClick={(e) => {
        if (enCurso) {
          e.preventDefault();
          return;
        }
        onClick?.(e);
      }}
    >
      {enCurso && <span className={estilos.giro} aria-hidden="true" />}
      {children}
    </button>
  );
}
