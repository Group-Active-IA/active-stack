import estilos from "./EstadoVacio.module.css";

export function EstadoVacio({ titulo, descripcion }: { titulo: string; descripcion?: string }) {
  return (
    <div className={estilos.vacio}>
      <strong>{titulo}</strong>
      {descripcion}
    </div>
  );
}
