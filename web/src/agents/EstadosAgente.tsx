import { useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import { Insignia } from "../ui";

export type Sesion = "started" | "not_started" | "not_applicable" | "unknown" | "configured";
export type Configuracion = "managed" | "unmanaged" | "unknown";

const sesiones = new Map<Sesion, ClaveTexto>([
  ["started", "agente.sesionIniciada"],
  ["not_started", "agente.sesionNoIniciada"],
  ["not_applicable", "agente.noAplica"],
  ["unknown", "agente.noDisponible"],
  ["configured", "agente.proveedorConfigurado"],
]);

const configuraciones = new Map<Configuracion, ClaveTexto>([
  ["managed", "agente.configurado"],
  ["unmanaged", "agente.sinConfigurar"],
  ["unknown", "agente.noDisponible"],
]);

export function EstadoPrograma({ instalado }: { instalado: boolean }) {
  const { t } = useIdioma();
  return <Insignia tono={instalado ? "ok" : "neutro"}>{t(instalado ? "maquina.instalado" : "agente.noInstalado")}</Insignia>;
}

export function EstadoSesion({ estado }: { estado: Sesion }) {
  const { t } = useIdioma();
  return <Insignia tono={estado === "started" || estado === "configured" ? "ok" : "neutro"}>{t(sesiones.get(estado) ?? "agente.noDisponible")}</Insignia>;
}

export function EstadoConfiguracion({ estado }: { estado: Configuracion }) {
  const { t } = useIdioma();
  return <Insignia tono={estado === "managed" ? "ok" : "neutro"}>{t(configuraciones.get(estado) ?? "agente.noDisponible")}</Insignia>;
}
