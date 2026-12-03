import type { ComponentPropsWithRef, ReactNode } from "react";
import estilos from "./Boton.module.css";

type Props = ComponentPropsWithRef<"button"> & {
  variante?: "primario" | "secundario" | "peligro" | "fantasma" | "lateral" | "enlace";
  tamano?: "sm" | "md";
  icono?: ReactNode;
  /** En curso: no acepta otra activación y se anuncia a los lectores de pantalla. */
  enCurso?: boolean;
};

export function Boton({
  variante = "secundario", tamano = "md", icono, enCurso = false, onClick, type = "button",
  children, className, "aria-disabled": ariaDisabled, "aria-busy": ariaBusy, ...resto
}: Props) {
  return (
    <button
      {...resto}
      type={type}
      className={[estilos.boton, estilos[variante], estilos[tamano], className].filter(Boolean).join(" ")}
      aria-busy={enCurso || ariaBusy}
      aria-disabled={enCurso || ariaDisabled}
      onClick={(e) => {
        if (enCurso || ariaDisabled === true || ariaDisabled === "true") {
          e.preventDefault();
          return;
        }
        onClick?.(e);
      }}
    >
      {enCurso ? <span className="as-loading-mark" aria-hidden="true" /> : icono && <span className={estilos.icono} aria-hidden="true">{icono}</span>}
      {children}
    </button>
  );
}

export function EnlaceAccion({ variante = "secundario", children, ...resto }: ComponentPropsWithRef<"a"> & {
  variante?: "primario" | "secundario" | "fantasma";
}) {
  return <a {...resto} className={`${estilos.boton} ${estilos[variante]} ${estilos.md} ${estilos.accion}`}>{children}</a>;
}
