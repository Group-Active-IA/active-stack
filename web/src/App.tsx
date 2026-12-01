import { ProveedorIdioma } from "./i18n/idioma";
import { Distribucion } from "./shell/Distribucion";
import { Pantalla } from "./shell/Pantalla";
import { useRutaHash } from "./shell/useRutaHash";

function Contenido() {
  const actual = useRutaHash();
  return (
    <Distribucion actual={actual}>
      <Pantalla actual={actual} />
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
