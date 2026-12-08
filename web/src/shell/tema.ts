import { useSyncExternalStore } from "react";

export type Tema = "claro" | "oscuro";

const CLAVE = "active-stack.tema";
const oyentes = new Set<() => void>();

function leer(): Tema {
  try {
    return localStorage.getItem(CLAVE) === "oscuro" ? "oscuro" : "claro";
  } catch {
    return "claro";
  }
}

let actual: Tema = leer();

function aplicar(tema: Tema) {
  if (tema === "oscuro") document.documentElement.dataset.tema = "oscuro";
  else delete document.documentElement.dataset.tema;
}

/** Se llama al arrancar para que no haya un destello claro antes de pintar. */
export function aplicarTemaGuardado() { aplicar(actual); }

export function cambiarTema(tema: Tema) {
  actual = tema;
  try { localStorage.setItem(CLAVE, tema); } catch { /* sin almacenamiento: vale solo en esta pestaña */ }
  aplicar(tema);
  oyentes.forEach(oyente => oyente());
}

export function useTema(): Tema {
  return useSyncExternalStore(oyente => { oyentes.add(oyente); return () => oyentes.delete(oyente); }, () => actual, () => "claro");
}
