import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { en } from "./en";
import { es, type ClaveMensaje, type ClaveTexto, type Diccionario } from "./es";

export type Idioma = "es" | "en";

const DICCIONARIOS: Record<Idioma, Diccionario> = { es, en };

export interface Traducir {
  (clave: ClaveTexto): string;
  <K extends ClaveMensaje>(clave: K, ...datos: Parameters<Diccionario[K]>): string;
}

export function esClaveTexto(clave: string): clave is ClaveTexto {
  return Object.hasOwn(es, clave) && typeof es[clave as keyof Diccionario] === "string";
}

function traductor(idioma: Idioma): Traducir {
  return (clave: keyof Diccionario, ...datos: unknown[]) => {
    const mensaje = DICCIONARIOS[idioma][clave];
    return typeof mensaje === "string" ? mensaje : (mensaje as (...datos: unknown[]) => string)(...datos);
  };
}

// El idioma inicial sale del navegador: inglés si lo pide, español en cualquier otro caso.
// No se guarda nada en el navegador; el cambio dura la sesión (D5).
export function idiomaInicial(lenguaje: string | null | undefined): Idioma {
  return (lenguaje ?? "").toLowerCase().startsWith("en") ? "en" : "es";
}

interface ContextoIdioma {
  idioma: Idioma;
  cambiar: (idioma: Idioma) => void;
  t: Traducir;
}

const Contexto = createContext<ContextoIdioma | null>(null);

export function ProveedorIdioma({ inicial, children }: { inicial?: Idioma; children: ReactNode }) {
  const [idioma, setIdioma] = useState<Idioma>(inicial ?? idiomaInicial(typeof navigator === "undefined" ? undefined : navigator.language));
  useEffect(() => {
    document.documentElement.lang = idioma;
  }, [idioma]);
  const valor = useMemo<ContextoIdioma>(
    () => ({ idioma, cambiar: setIdioma, t: traductor(idioma) }),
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
