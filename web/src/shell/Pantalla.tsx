import { useEffect, useRef } from "react";
import { UsoAgentes } from "../screens/UsoAgentes";
import { Trabajo } from "../screens/Trabajo";
import { SesionesTerminal } from "../screens/SesionesTerminal";
import { VistaProyecto } from "../harnesses/Proyecto";
import { proyectoActivo } from "../screens/proyectosApi";
import { useIdioma } from "../i18n/idioma";
import { Actualizaciones } from "../screens/Actualizaciones";
import { OperacionesMaquina } from "../screens/OperacionesMaquina";
import { Maquina } from "../screens/Maquina";
import { Catalogo } from "../screens/Catalogo";
import { ListaProyectos, RegistroProyectos } from "../screens/RegistroProyectos";
import { ConfiguracionGUI } from "../screens/ConfiguracionGUI";
import { IntencionGUI } from "../screens/IntencionGUI";
import { ModelosFase } from "../screens/ModelosFase";
import { FundacionProyecto } from "../screens/FundacionProyecto";
import { DocumentosProyecto } from "../screens/DocumentosProyecto";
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

  if (ruta.ruta === "maquina/uso") {
    return <><h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1><UsoAgentes /></>;
  }

  if (ruta.ruta === "maquina/actualizaciones") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t("nav.grupo.maquina")}</h1>
        <Actualizaciones />
      </>
    );
  }

  if (ruta.ruta === "maquina/operaciones") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t("nav.grupo.maquina")}</h1>
        <OperacionesMaquina />
      </>
    );
  }

  if (ruta.ruta === "maquina/agentes" || ruta.ruta === "maquina/backups") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t("nav.grupo.maquina")}</h1>
        <Maquina key={ruta.ruta} mostrarBackups={ruta.ruta === "maquina/backups"} />
      </>
    );
  }

  if (ruta.ruta === "maquina/configuracion/modelos") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1>
        <ModelosFase />
      </>
    );
  }

  if (ruta.ruta === "proyectos/intencion") {
    return <><h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1><IntencionGUI /></>;
  }

  if (ruta.ruta === "proyectos" || ruta.ruta === "proyectos/nuevo") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1>
        {ruta.ruta === "proyectos" ? <ListaProyectos /> : <RegistroProyectos />}
      </>
    );
  }

  if (ruta.ruta === "resumen" || ruta.ruta === "arneses") {
    const id = proyectoActivo();
    return <VistaProyecto key={id} id={id} vista={ruta.ruta} titulo={titulo} />;
  }

  if (ruta.ruta === "trabajo") {
    const id = proyectoActivo();
    return <><h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1><Trabajo key={id} projectId={id} /></>;
  }

  if (ruta.ruta === "sesiones") {
    const id = proyectoActivo();
    return <><h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1><SesionesTerminal key={id} projectId={id} /></>;
  }

  if (ruta.ruta === "maquina/configuracion") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1>
        <ConfiguracionGUI />
      </>
    );
  }

  if (ruta.ruta === "fundacion") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1>
        <FundacionProyecto />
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

  if (ruta.ruta === "documentos") {
    return (
      <>
        <h1 ref={titulo} tabIndex={-1}>{t(ruta.texto)}</h1>
        <DocumentosProyecto />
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
    </>
  );
}
