## Context

Las entradas documentadas del App Server son texto, imagen, audio, skills y menciones. El compositor ya envía TXT como bloques separados dentro del texto del mensaje.

## Decisions

- Cargar PDF.js y su worker local al elegir un PDF. Usar los bytes seleccionados y extraer texto sin OCR. El worker se cierra al terminar la lectura.
- Emitir el worker como `.js` con Vite. El servidor empaquetado ya sirve JavaScript con el tipo MIME que Chromium exige para cargarlo.
- Conservar el máximo de 6 MiB por PDF. Limitar la extracción a 100 páginas y aplicarle los mismos topes de texto que a un TXT de Codex. Rechazar las entradas que superen los límites y conservar el borrador.
- Enviar el texto extraído a Codex con el aviso explícito de que solo se envía el texto seleccionable. La GUI no guarda el PDF en el proyecto.

## UI Mockups

Decision: no (project policy)

## Verificación

- Chromium con la GUI compilada y Codex App Server 0.176.0-alpha.10. Un PDF sintético y un TXT llevaron a la respuesta `ORQUIDEA-3172 AHORRO-3172`. El pedido de chat contenía ambos textos sin adjuntos binarios. La GUI conservó el borrador al rechazar un PDF corrupto y otro de más de 6 MiB.
- Inspección a 1440 × 900 y 390 × 844. Los chips de PDF y TXT, sus controles de retiro y el aviso de texto seleccionable fueron visibles. El worker se sirvió como `text/javascript`. La consola registró advertencias de PDF.js sobre el archivo corrupto y la fuente estándar del PDF sintético. El caso válido completó la extracción sin errores de carga, CSP ni excepciones de página.
- Pruebas focalizadas `src/agents/adjuntos.test.ts` y `src/agents/ChatAgente.test.tsx`, verificación de tipos y build web ejecutados.
