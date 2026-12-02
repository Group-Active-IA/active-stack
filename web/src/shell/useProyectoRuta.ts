import { useEffect, useState } from "react";
import { crearApiProyectos, ProyectoError, type Proyecto } from "../screens/proyectosApi";

type Resultado =
  | { tipo: "listo"; proyecto: Proyecto }
  | { tipo: "ausente" | "error" };

export function useProyectoRuta(id: string | null) {
  const [respuesta, guardar] = useState<{ id: string; resultado: Resultado }>();
  const [intento, setIntento] = useState(0);

  useEffect(() => {
    if (!id) {
      guardar(undefined);
      return;
    }
    const control = new AbortController();

    const mostrar = (resultado: Resultado) => {
      if (!control.signal.aborted) guardar({ id, resultado });
    };

    void crearApiProyectos().obtener(id, control.signal).then(
      proyecto => mostrar({ tipo: "listo", proyecto }),
      error => mostrar({
        tipo: error instanceof ProyectoError && (error.status === 404 || error.status === 400)
          ? "ausente" : "error",
      }),
    );
    return () => control.abort();
  }, [id, intento]);

  const resultado = id && respuesta?.id === id ? respuesta.resultado : undefined;
  return {
    estado: resultado?.tipo ?? (id ? "cargando" : "sin-proyecto"),
    proyecto: resultado?.tipo === "listo" ? resultado.proyecto : null,
    reintentar() {
      guardar(undefined);
      setIntento(n => n + 1);
    },
  };
}
