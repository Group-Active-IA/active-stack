import { useSyncExternalStore } from "react";
import { RUTA_INICIAL } from "./rutas";

// "#/maquina/backups" -> "maquina/backups". Sin hash, vale la ruta inicial.
// Rutas con hash: recargar o abrir un enlace directo no necesita que el servidor
// conozca las rutas de la aplicación (D4).
export function rutaDeHash(hash: string): string {
  const limpia = hash.replace(/^#\/?/, "").replace(/\/+$/, "");
  return limpia === "" ? RUTA_INICIAL : limpia;
}

function suscribir(avisar: () => void): () => void {
  window.addEventListener("hashchange", avisar);
  return () => window.removeEventListener("hashchange", avisar);
}

export function useRutaHash(): string {
  return useSyncExternalStore(
    suscribir,
    () => rutaDeHash(window.location.hash),
    () => RUTA_INICIAL,
  );
}
