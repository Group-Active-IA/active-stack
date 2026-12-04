import type { ComponentPropsWithRef } from "react";
import { Boton } from "./Boton";
import { Icono, type NombreIcono } from "./Icono";
import { Tooltip } from "./Tooltip";

type Props = Omit<ComponentPropsWithRef<typeof Boton>, "icono" | "children" | "aria-label"> & {
  icono: NombreIcono;
  /** Nombre accesible y texto del tooltip: el mismo, siempre. */
  etiqueta: string;
};

export function BotonIcono({ icono, etiqueta, variante = "fantasma", tamano = "sm", ...resto }: Props) {
  return <Tooltip texto={etiqueta}>
    <Boton {...resto} variante={variante} tamano={tamano} icono={<Icono nombre={icono} />} aria-label={etiqueta} />
  </Tooltip>;
}
