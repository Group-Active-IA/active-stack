import { useEffect, useState } from "react";
import { cargarCatalogo, entradasCatalogo, type EntradaCatalogo } from "../generic/catalogo";
import { etiquetaTipo, VistaCatalogo } from "../generic/VistaCatalogo";
import { useIdioma } from "../i18n/idioma";
import { Aviso, Boton, EstadoCarga, EstadoVacio, Segmentado } from "../ui";
import estilos from "./Catalogo.module.css";

type EstadoCatalogo =
  | { estado: "carga" | "error" }
  | { estado: "listo"; entradas: EntradaCatalogo[] };

const tiposDestacados = ["skill", "config", "external", "command", "starter"];

export function Catalogo() {
  const { t } = useIdioma();
  const [datos, setDatos] = useState<EstadoCatalogo>({ estado: "carga" });
  const [filtro, setFiltro] = useState("");
  const [intento, setIntento] = useState(0);

  useEffect(() => {
    const controlador = new AbortController();
    void cargarCatalogo(fetch, controlador.signal).then(
      catalogo => {
        if (!controlador.signal.aborted) setDatos({ estado: "listo", entradas: entradasCatalogo(catalogo) });
      },
      () => {
        if (!controlador.signal.aborted) setDatos({ estado: "error" });
      },
    );
    return () => controlador.abort();
  }, [intento]);

  const tipos = datos.estado === "listo"
    ? [...new Set([...tiposDestacados, ...datos.entradas.map(entrada => entrada.type)])]
    : tiposDestacados;
  const visibles = datos.estado === "listo"
    ? datos.entradas.filter(entrada => filtro === "" || entrada.type === filtro)
    : [];

  return (
    <div className={estilos.catalogo}>
      <p className={estilos.descripcion}>{t("catalogo.descripcion")}</p>
      {datos.estado === "carga" && <EstadoCarga etiqueta={t("catalogo.cargando")} />}
      {datos.estado === "error" && (
        <>
          <Aviso tono="error">{t("catalogo.error")}</Aviso>
          <Boton onClick={() => {
            setDatos({ estado: "carga" });
            setIntento(anterior => anterior + 1);
          }}>{t("catalogo.reintentar")}</Boton>
        </>
      )}
      {datos.estado === "listo" && (
        <>
          <Segmentado etiqueta={t("catalogo.tipo")} valor={filtro} cambiar={setFiltro}
            opciones={["", ...tipos].map(tipo => ({
              valor: tipo,
              contenido: tipo === "" ? t("catalogo.todos") : tipo === "starter" ? "Starters" : etiquetaTipo(tipo),
            }))} />
          {visibles.length === 0 ? (
            <EstadoVacio titulo={t(filtro ? "catalogo.sinTipo" : "catalogo.vacio")} />
          ) : (
            <div className={estilos.arneses}>
              {visibles.map(entrada => (
                <VistaCatalogo key={`${entrada.grupo}:${entrada.id}`} entrada={entrada} ranura="tarjeta" />
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}
