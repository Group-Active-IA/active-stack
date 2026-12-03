import estilos from "./EstadoCarga.module.css";

// El texto visible es el nombre accesible; el círculo es solo decoración.
export function EstadoCarga({ etiqueta }: { etiqueta: string }) {
  return (
    <div role="status" aria-label={etiqueta} className={estilos.carga}>
      <span className="as-loading-mark" aria-hidden="true" />
      <strong>{etiqueta}</strong>
    </div>
  );
}
