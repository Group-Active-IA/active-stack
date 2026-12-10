# Verificación de GUI-43

## Compositor y red

- Playwright abrió el compositor real de Active Stack con un fixture de Web Speech y sin un micrófono. Verificó que se exige `processLocally: true`, que el texto final se agrega al borrador sin enviar, que se puede reemplazar antes de enviarlo, y que la única petición de envío contiene el texto corregido.
- La simulación del rechazo del micrófono conservó el borrador y detuvo el motor. El estado de paquete descargable devolvió el foco al borrador y conservó la alternativa del dictado del teclado. Se inspeccionaron capturas a 1440 × 900 y 390 × 844. Chrome no registró errores de página.
- Vitest cubrió también resultados intermedios, cancelación por Escape, ocultamiento, resoluciones tardías, motor anterior sin procesamiento local, y exceso del límite UTF-8. Pasaron las 382 pruebas web y la verificación de tipos.

## Disponibilidad instalada

Chrome 159.0.8154.59 para macOS, en perfil descartable, expuso las APIs de control local. La consulta real devolvió `downloadable` para `es-AR` y `en-US`. El caso con motor y paquete disponibles se verificó con voz sintética. Quedan pendientes la captura física con paquete instalado y la comprobación de disponibilidades en Windows, Linux y Safari. [Disponibilidad por idioma en Web Speech API](https://developer.mozilla.org/en-US/docs/Web/API/SpeechRecognition/available_static)
