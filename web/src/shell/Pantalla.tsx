import { useEffect, useRef } from "react";
import { useIdioma } from "../i18n/idioma";
import { Catalogo } from "../screens/Catalogo";
import { Aviso } from "../ui/Aviso";
import { RUTA_INICIAL, buscarRuta } from "./rutas";

// Pantalla provisoria de toda ruta sin pantalla propia, y pantalla de ruta inexistente.
// Al cambiar de ruta el foco pasa al título, para teclado y lectores de pantalla.
export function Pantalla({ actual }: { actual: string }) {
  const { t } = useIdioma();
  const titulo = useRef<HTMLHeadingElement>(null);
  const ruta = buscarRuta(actual);

  // El foco pasa al título solo cuando cambia la ruta. Al cargar la página no se mueve:
  // si no, quien usa teclado se saltearía la navegación con el primer Tab.
  const anterior = useRef(actual);
  useEffect(() => {
    if (anterior.current === actual) return;
    anterior.current = actual;
    titulo.current?.focus();
  }, [actual]);

  if (!ruta) {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>
          {t("pantalla.noEncontrada.titulo")}
        </h1>
        <Aviso tono="error" titulo="404">
          {t("pantalla.noEncontrada.cuerpo")}
        </Aviso>
        <p>
          <a href={`#/${RUTA_INICIAL}`}>{t("pantalla.volver")}</a>
        </p>
      </>
    );
  }

  if (ruta.ruta === "catalogo") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1>
        <Catalogo />
      </>
    );
  }

  return (
    <>
      <h1 ref={titulo} tabIndex={-1}>
        {t(ruta.texto)}
      </h1>
      <Aviso tono="info" titulo={t("pantalla.pendiente.titulo")}>
        {t("pantalla.pendiente.cuerpo")}
      </Aviso>
      {ruta.ruta === "proyectos" && (
        <p>
          <a href="#/proyectos/nuevo">{t("ruta.proyectosNuevo")}</a>
        </p>
      )}
    </>
  );
}
