import { useEffect, useRef } from "react";
import estilos from "./ChatAgente.module.css";

const LADO = 40;

/**
 * Vista previa de una imagen adjunta. Se dibuja en un canvas para no abrir la
 * política de contenido del panel a imágenes «data:» o «blob:».
 */
export function Miniatura({archivo}: {archivo: File}) {
  const lienzo = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    if (typeof createImageBitmap !== "function") return;
    let vigente = true;
    void createImageBitmap(archivo).then(imagen => {
      const contexto = vigente ? lienzo.current?.getContext("2d") : undefined;
      if (contexto) {
        // Recorte centrado: la miniatura es cuadrada y no deforma la imagen.
        const corte = Math.min(imagen.width, imagen.height);
        contexto.drawImage(imagen, (imagen.width - corte) / 2, (imagen.height - corte) / 2, corte, corte, 0, 0, LADO, LADO);
      }
      imagen.close();
    }).catch(() => { /* sin vista previa: queda el nombre */ });
    return () => { vigente = false; };
  }, [archivo]);
  return <canvas ref={lienzo} className={estilos.miniatura} width={LADO} height={LADO} aria-hidden="true" />;
}
