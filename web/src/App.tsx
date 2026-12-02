import { ProveedorIdioma } from "./i18n/idioma";
import { Distribucion } from "./shell/Distribucion";
import { Pantalla } from "./shell/Pantalla";
import { resolverRuta } from "./shell/rutas";
import { useProyectoRuta } from "./shell/useProyectoRuta";
import { useRutaHash } from "./shell/useRutaHash";

function Contenido() {
  const actual = useRutaHash();
  const { ruta, proyectoId } = resolverRuta(actual);
  const contexto = useProyectoRuta(proyectoId);
  return (
    <Distribucion actual={actual} ruta={ruta} proyecto={contexto.proyecto}>
      <Pantalla actual={actual} ruta={ruta} contexto={contexto} />
    </Distribucion>
  );
}

export function App() {
  return (
    <ProveedorIdioma>
      <Contenido />
    </ProveedorIdioma>
  );
}
