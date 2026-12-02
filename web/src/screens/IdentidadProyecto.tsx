import type { Proyecto } from "./proyectosApi";
import estilos from "./IdentidadProyecto.module.css";

export function IdentidadProyecto({ proyecto }: { proyecto: Proyecto }) {
  return <p className={estilos.identidad}>
    <strong>{proyecto.name}</strong>
    <span className={estilos.carpeta}>{proyecto.path}</span>
  </p>;
}
