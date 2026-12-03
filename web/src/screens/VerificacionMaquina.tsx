import { useEffect, useRef, useState } from "react";
import { fetchAPI } from "../generic/api";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Insignia } from "../ui";
import estilos from "./Actualizaciones.module.css";

const estados = ["passed", "failed", "skipped", "warning"] as const;
type EstadoChequeo = (typeof estados)[number];
type Chequeo = { id: string; status: EstadoChequeo };
type Informe = { schemaVersion: 1; checks: Chequeo[] };
type Estado =
  | { tipo: "inicial" | "carga" | "ocupado" | "noDisponible" | "error" }
  | { tipo: "listo"; informe: Informe };

function esChequeo(valor: unknown): valor is Chequeo {
  return valor !== null && typeof valor === "object"
    && "id" in valor && typeof valor.id === "string"
    && "status" in valor && estados.some(estado => estado === valor.status);
}

function esInforme(valor: unknown): valor is Informe {
  return valor !== null && typeof valor === "object"
    && "schemaVersion" in valor && valor.schemaVersion === 1
    && "checks" in valor && Array.isArray(valor.checks) && valor.checks.every(esChequeo);
}

export function VerificacionMaquina() {
  const { t } = useIdioma();
  const [estado, setEstado] = useState<Estado>({ tipo: "inicial" });
  const solicitud = useRef<AbortController | null>(null);

  useEffect(() => () => solicitud.current?.abort(), []);

  async function verificar() {
    if (solicitud.current) return;
    const controlador = new AbortController();
    solicitud.current = controlador;
    setEstado({ tipo: "carga" });
    try {
      const respuesta = await fetchAPI("/api/v1/machine/maintenance/verify", { signal: controlador.signal });
      if (controlador.signal.aborted) return;
      if (respuesta.status === 409) {
        setEstado({ tipo: "ocupado" });
        return;
      }
      if (respuesta.status === 503) {
        setEstado({ tipo: "noDisponible" });
        return;
      }
      if (!respuesta.ok) throw new Error("verification unavailable");
      const informe: unknown = await respuesta.json();
      if (!esInforme(informe)) throw new Error("invalid verification report");
      if (!controlador.signal.aborted) setEstado({ tipo: "listo", informe });
    } catch {
      if (!controlador.signal.aborted) setEstado({ tipo: "error" });
    } finally {
      solicitud.current = null;
    }
  }

  function motivo(id: string) {
    if (id === "configuration") return t("verificacion.sinRegistro");
    if (id.startsWith("selection:")) return t("verificacion.seleccion");
    return t("verificacion.omitido");
  }

  return <div className={estilos.tarjeta}>
    <p className={estilos.descripcionVerificacion}>{t("verificacion.descripcion")}</p>
    <Boton variante="primario" enCurso={estado.tipo === "carga"} onClick={() => void verificar()}>
      {t("actualizacion.verificar")}
    </Boton>
    {estado.tipo === "carga" && <EstadoCarga etiqueta={t("verificacion.carga")} />}
    {estado.tipo === "error" && <Aviso tono="error">{t("actualizacion.verificacionError")}</Aviso>}
    {estado.tipo === "ocupado" && <Aviso tono="atencion">{t("verificacion.ocupado")}</Aviso>}
    {estado.tipo === "noDisponible" && <Aviso tono="atencion">{t("verificacion.noDisponible")}</Aviso>}
    {estado.tipo === "listo" && <>
      {estado.informe.checks.length === 0 ? <EstadoVacio titulo={t("verificacion.sinChequeos")} />
        : <ul className={estilos.lista}>{estado.informe.checks.map(check => (
          <li key={check.id}>
            <strong>{check.id === "catalog" ? t("ruta.catalogo") : check.id === "configuration" ? t("ruta.configuracion") : check.id}</strong>
            <Insignia tono={check.status === "passed" ? "ok" : check.status === "failed" ? "error" : "atencion"}>
              {t(`actualizacion.check.${check.status}`)}
            </Insignia>
            {check.status === "skipped" && <small className={estilos.motivoVerificacion}>{motivo(check.id)}</small>}
          </li>
        ))}</ul>}
      <details>
        <summary>{t("actualizacion.json")}</summary>
        <pre className={estilos.json}>{JSON.stringify(estado.informe, null, 2)}</pre>
      </details>
    </>}
  </div>;
}
