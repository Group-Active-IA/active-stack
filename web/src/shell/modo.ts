import { useSyncExternalStore } from "react";

/** "calmo" es el modo por defecto, en lenguaje llano. "detallado" suma rama, modelo, costo y herramientas. */
export type Modo = "calmo" | "detallado";

const CLAVE = "active-stack.modo";
const oyentes = new Set<() => void>();

function leer(): Modo {
  try {
    return localStorage.getItem(CLAVE) === "detallado" ? "detallado" : "calmo";
  } catch {
    return "calmo";
  }
}

let actual: Modo = leer();

export function cambiarModo(modo: Modo) {
  actual = modo;
  try { localStorage.setItem(CLAVE, modo); } catch { /* sin almacenamiento: vale solo en esta pestaña */ }
  document.documentElement.dataset.modo = modo;
  oyentes.forEach(oyente => oyente());
}

export function useModo(): Modo {
  return useSyncExternalStore(oyente => { oyentes.add(oyente); return () => oyentes.delete(oyente); }, () => actual, () => "calmo");
}
