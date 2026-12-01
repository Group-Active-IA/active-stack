import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { en } from "./en";
import { es, type ClaveTexto } from "./es";

export type Idioma = "es" | "en";

const DICCIONARIOS: Record<Idioma, Record<ClaveTexto, string>> = { es, en };

// El idioma inicial sale del navegador: inglés si lo pide, español en cualquier otro caso.
// No se guarda nada en el navegador; el cambio dura la sesión (D5).
export function idiomaInicial(lenguaje: string | null | undefined): Idioma {
  return (lenguaje ?? "").toLowerCase().startsWith("en") ? "en" : "es";
}

interface ContextoIdioma {
  idioma: Idioma;
  cambiar: (idioma: Idioma) => void;
  t: (clave: ClaveTexto) => string;
}

const Contexto = createContext<ContextoIdioma | null>(null);

export function ProveedorIdioma({ inicial, children }: { inicial?: Idioma; children: ReactNode }) {
  const [idioma, setIdioma] = useState<Idioma>(inicial ?? idiomaInicial(typeof navigator === "undefined" ? undefined : navigator.language));
  useEffect(() => {
    document.documentElement.lang = idioma;
  }, [idioma]);
  const valor = useMemo<ContextoIdioma>(
    () => ({ idioma, cambiar: setIdioma, t: (clave) => DICCIONARIOS[idioma][clave] }),
    [idioma],
  );
  return <Contexto.Provider value={valor}>{children}</Contexto.Provider>;
}

export function useIdioma(): ContextoIdioma {
  const valor = useContext(Contexto);
  if (!valor) throw new Error("useIdioma se usa dentro de ProveedorIdioma");
  return valor;
}

export { DICCIONARIOS };
