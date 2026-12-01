import type { ClaveTexto } from "../i18n/es";
import type { NombreIcono } from "../ui/Icono";

export type GrupoNav = "interfaz" | "proyecto" | "maquina";

export interface Ruta {
  /** Camino después de "#/". */
  ruta: string;
  texto: ClaveTexto;
  /** Grupo de la barra lateral; null si no tiene entrada propia (se llega con un enlace). */
  grupo: GrupoNav | null;
  icono: NombreIcono;
}

export const RUTA_INICIAL = "proyectos";

// Tabla de rutas de la propuesta (sección 4, «Navegación propuesta»). Cada pantalla
// futura reemplaza el marcador provisorio de su línea; no se agrega código de registro.
export const RUTAS: readonly Ruta[] = [
  { ruta: "proyectos", texto: "ruta.proyectos", grupo: "interfaz", icono: "carpeta" },
  { ruta: "proyectos/nuevo", texto: "ruta.proyectosNuevo", grupo: null, icono: "carpeta" },
  { ruta: "proyectos/intencion", texto: "ruta.proyectosIntencion", grupo: null, icono: "carpeta" },
  { ruta: "catalogo", texto: "ruta.catalogo", grupo: "interfaz", icono: "cuadricula" },
  { ruta: "resumen", texto: "ruta.resumen", grupo: "proyecto", icono: "casa" },
  { ruta: "trabajo", texto: "ruta.trabajo", grupo: "proyecto", icono: "lista" },
  { ruta: "sesiones", texto: "ruta.sesiones", grupo: "proyecto", icono: "chat" },
  { ruta: "fundacion", texto: "ruta.fundacion", grupo: "proyecto", icono: "capas" },
  { ruta: "arneses", texto: "ruta.arneses", grupo: "proyecto", icono: "enchufe" },
  { ruta: "documentos", texto: "ruta.documentos", grupo: "proyecto", icono: "documento" },
  { ruta: "maquina/agentes", texto: "ruta.agentes", grupo: "maquina", icono: "robot" },
  { ruta: "maquina/actualizaciones", texto: "ruta.actualizaciones", grupo: "maquina", icono: "actualizar" },
  { ruta: "maquina/operaciones", texto: "operacion.titulo", grupo: "maquina", icono: "engranaje" },
  { ruta: "maquina/backups", texto: "ruta.backups", grupo: "maquina", icono: "guardar" },
  { ruta: "maquina/configuracion", texto: "ruta.configuracion", grupo: "maquina", icono: "engranaje" },
  { ruta: "maquina/configuracion/modelos", texto: "ruta.modelosFase", grupo: null, icono: "engranaje" },
  { ruta: "maquina/uso", texto: "ruta.uso", grupo: "maquina", icono: "medidor" },
];

export const GRUPOS: readonly { grupo: GrupoNav; texto: ClaveTexto }[] = [
  { grupo: "interfaz", texto: "nav.grupo.interfaz" },
  { grupo: "proyecto", texto: "nav.grupo.proyecto" },
  { grupo: "maquina", texto: "nav.grupo.maquina" },
];

export function buscarRuta(ruta: string): Ruta | undefined {
  return RUTAS.find((r) => r.ruta === ruta);
}
