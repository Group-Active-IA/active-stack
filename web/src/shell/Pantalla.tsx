import { useEffect, useRef, useState } from "react";
import { VistaProyecto } from "../harnesses/Proyecto";
import { useIdioma } from "../i18n/idioma";
import { Actualizaciones } from "../screens/Actualizaciones";
import { Catalogo } from "../screens/Catalogo";
import { ConfiguracionGUI } from "../screens/ConfiguracionGUI";
import { DocumentosProyecto } from "../screens/DocumentosProyecto";
import { FundacionProyecto } from "../screens/FundacionProyecto";
import identidad from "../screens/IdentidadProyecto.module.css";
import { IntencionGUI } from "../screens/IntencionGUI";
import { Maquina } from "../screens/Maquina";
import { ModelosFase } from "../screens/ModelosFase";
import { OperacionesMaquina } from "../screens/OperacionesMaquina";
import { ListaProyectos, RegistroProyectos } from "../screens/RegistroProyectos";
import { SesionesTerminal } from "../screens/SesionesTerminal";
import { RielFases } from "../screens/RielFases";
import { useAvisos, useVigiaChats } from "./avisos";
import { useActividadProyecto } from "../screens/useActividadProyecto";
import { FundacionResumen } from "../screens/FundacionResumen";
import { Trabajo } from "../screens/Trabajo";
import { UsoAgentes } from "../screens/UsoAgentes";
import { VerificacionMaquina } from "../screens/VerificacionMaquina";
import type { Proyecto } from "../screens/proyectosApi";
import { Aviso, Boton, EstadoCarga, Insignia } from "../ui";
import { NOMBRE_MARCA } from "./marca";
import { NavegacionMaquina } from "./NavegacionMaquina";
import estilos from "./Pantalla.module.css";
import { RUTA_INICIAL, rutaProyecto, type Ruta } from "./rutas";
import type { useProyectoRuta } from "./useProyectoRuta";

type Contexto = ReturnType<typeof useProyectoRuta>;

function ProyectoPendiente({ estado, reintentar }: Contexto) {
  const { t } = useIdioma();
  if (estado === "cargando") return <EstadoCarga etiqueta={t("proyecto.cargando")} />;
  return <>
    {estado === "ausente" && <Aviso tono="atencion">{t("proyecto.ausente")}</Aviso>}
    {estado === "error" && <Aviso tono="error">{t("proyecto.error")} <Boton onClick={reintentar}>{t("proyecto.reintentar")}</Boton></Aviso>}
    <p>{t("proyecto.elegir")} <a href="#/proyectos">{t("proyecto.verLista")}</a></p>
  </>;
}

function pantallaProyecto(ruta: string, proyecto: Proyecto, actual: string, alSesion?: (abierta: boolean) => void) {
  const id = proyecto.id;
  switch (ruta) {
    case "resumen":
    case "arneses":
      return <VistaProyecto key={id} id={id} vista={ruta} />;
    case "trabajo":
      return <Trabajo key={id} projectId={id} />;
    case "sesiones": {
      const inicio = actual.indexOf("?");
      const params = new URLSearchParams(inicio < 0 ? "" : actual.slice(inicio + 1));
      const destino = (clave: string) => {
        const valor = params.get(clave);
        return valor && /^[\w.-]{1,128}$/.test(valor) ? valor : undefined;
      };
      const chat = destino("chat");
      const ficha = destino("ficha");
      return <SesionesTerminal key={`${id}:${chat ?? ""}:${ficha ?? ""}`} projectId={id} chatId={chat} fichaId={ficha} contexto={<FundacionResumen projectId={id} />} alSesion={alSesion} />;
    }
    case "fundacion":
      return <FundacionProyecto key={id} proyecto={proyecto} />;
    case "documentos":
      return <DocumentosProyecto key={id} project={id} />;
  }
}

export function Pantalla({ actual, ruta, contexto }: { actual: string; ruta?: Ruta; contexto: Contexto }) {
  const { t } = useIdioma();
  const titulo = useRef<HTMLHeadingElement>(null);
  // Lugar en la cabecera donde el recorrido plegado deja su botón, así no ocupa una columna.
  const [lugarRiel, setLugarRiel] = useState<HTMLElement | null>(null);
  // La cabecera de Sesiones se compacta solo con una sesión a la vista; sin sesión es como las demás páginas.
  const [sesionVista, setSesionVista] = useState(false);
  const anterior = useRef(actual);
  const proyecto = contexto.proyecto;
  const actividad = useActividadProyecto(proyecto?.id);
  useVigiaChats(proyecto?.id);
  const marcados = useAvisos().sinLeer;
  const sinLeer = marcados.size;
  // La insignia habla de este proyecto; la marca del título, de cualquiera.
  const sinLeerAqui = [...marcados.values()].filter(id => id === proyecto?.id).length;
  const nombrePantalla = ruta ? t(ruta.texto) : t("pantalla.noEncontrada.titulo");

  // El foco cambia con la ruta, salvo en la primera carga para conservar el primer Tab.
  useEffect(() => {
    if (anterior.current === actual) return;
    anterior.current = actual;
    titulo.current?.focus();
  }, [actual]);

  useEffect(() => {
    const nombre = [nombrePantalla, proyecto?.name, NOMBRE_MARCA].filter(Boolean).join(" · ");
    // La marca en el título se ve aunque el panel esté en otra pestaña.
    document.title = sinLeer ? `● ${nombre}` : nombre;
  }, [nombrePantalla, proyecto?.name, sinLeer]);

  if (!ruta) return <>
    <h1 ref={titulo} tabIndex={-1}>{nombrePantalla}</h1>
    <Aviso tono="error" titulo="404">{t("pantalla.noEncontrada.cuerpo")}</Aviso>
    <p><a href={"#/" + RUTA_INICIAL}>{t("pantalla.volver")}</a></p>
  </>;

  if (ruta.grupo === "proyecto") return <>
    <header className={estilos.encabezado + (ruta.ruta === "sesiones" && sesionVista ? " " + estilos.compacto : "")}>
      {proyecto && <nav aria-label={t("proyecto.migas")}>
        <ol className={estilos.migas}>
          <li><a href="#/proyectos">{t("ruta.proyectos")}</a></li>
          <li>{ruta.ruta === "resumen" ? proyecto.name : <a href={"#/" + rutaProyecto(proyecto.id, "resumen")}>{proyecto.name}</a>}</li>
        </ol>
      </nav>}
      <div className={estilos.fila1}>
        <h1 ref={titulo} tabIndex={-1}>{nombrePantalla}</h1>
        {proyecto && <span ref={setLugarRiel} className={estilos.lugarRiel} />}
        {proyecto && actividad.trabajando > 0 && <Insignia tono="ok">{t("proyecto.trabajando")}</Insignia>}
        {sinLeerAqui > 0 && <Insignia tono="info">{t("proyecto.sinLeer", String(sinLeerAqui))}</Insignia>}
        {proyecto && actividad.esperando > 0 && <Insignia tono="atencion">{t("proyecto.atencion", String(actividad.esperando))}</Insignia>}
      </div>
      {proyecto && <p className={estilos.carpeta + " " + identidad.carpeta} title={proyecto.path}>{proyecto.path}</p>}
    </header>
    <div className={estilos.cuerpo}>
      {proyecto && (ruta.ruta === "resumen" || ruta.ruta === "sesiones") && <RielFases key={proyecto.id} projectId={proyecto.id} lugarPlegado={lugarRiel} />}
      <div className={estilos.contenido}>
        {proyecto ? pantallaProyecto(ruta.ruta, proyecto, actual, setSesionVista) : <ProyectoPendiente {...contexto} />}
      </div>
    </div>
  </>;

  let contenido;
  switch (ruta.ruta) {
    case "maquina/uso": contenido = <UsoAgentes />; break;
    case "maquina/actualizaciones": contenido = <Actualizaciones />; break;
    case "maquina/operaciones": contenido = <OperacionesMaquina />; break;
    case "maquina/agentes":
    case "maquina/backups":
      contenido = <Maquina key={ruta.ruta} mostrarBackups={ruta.ruta === "maquina/backups"} />;
      break;
    case "maquina/verificacion": contenido = <VerificacionMaquina />; break;
    case "maquina/configuracion/modelos": contenido = <ModelosFase />; break;
    case "maquina/configuracion": contenido = <ConfiguracionGUI />; break;
    case "proyectos/intencion": contenido = <IntencionGUI />; break;
    case "proyectos/nuevo": contenido = <RegistroProyectos />; break;
    case "proyectos": contenido = <ListaProyectos />; break;
    case "catalogo": contenido = <Catalogo />; break;
  }
  return <>
    <h1 ref={titulo} tabIndex={-1}>{nombrePantalla}</h1>
    {ruta.grupo === "maquina" && <NavegacionMaquina actual={ruta} />}
    {contenido}
  </>;
}
