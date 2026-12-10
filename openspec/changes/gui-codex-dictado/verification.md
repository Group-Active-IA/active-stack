# Verificación de GUI-43

## Compositor y red

- Playwright abrió el compositor real de Active Stack con un fixture de Web Speech y sin un micrófono. Verificó que se exige `processLocally: true`, que el texto final se agrega al borrador sin enviar, que se puede reemplazar antes de enviarlo, y que la única petición de envío contiene el texto corregido.
- La simulación del rechazo del micrófono conservó el borrador y detuvo el motor. Cuando faltó soporte local, el foco volvió al borrador y el aviso explicó que el dictado del teclado puede usar la nube según la configuración del sistema.
- Vitest cubrió también resultados intermedios, cancelación por Escape, ocultamiento, resoluciones tardías, motor anterior sin procesamiento local, y exceso del límite UTF-8. Pasaron las 390 pruebas web y la verificación de tipos. OpenSpec validó el change en modo estricto.

## Revisión del PR #180

- Chrome con Playwright verificó que la consulta del paquete no inicia una instalación ni enciende el micrófono. La instalación simulada recibió el idioma, el modo local y la activación del clic de consentimiento. El micrófono simulado se activó con el clic posterior en «Dictar».
- Con foco en la conversación y Codex trabajando, el primer Escape abortó solo el motor de dictado y el segundo envió la interrupción. Una falla del motor conservó el texto final en el borrador. La única petición de envío de texto fue la acción explícita de la prueba.
- Se inspeccionó el consentimiento a 1440 × 900 y 390 × 844. Chrome no registró errores de página. La prueba usó resultados de voz sintéticos y un perfil temporal, sin descargar un paquete ni usar el micrófono físico.

## Disponibilidad del navegador

Chrome 159.0.8154.59 para macOS, en perfil descartable, expuso las APIs de control local. La consulta real devolvió `downloadable` para `es-AR` y `en-US`. El caso con motor y paquete disponibles se verificó con voz sintética. Quedan pendientes la captura física con paquete instalado y la comprobación de disponibilidades en Windows, Linux y Safari. [Disponibilidad por idioma en Web Speech API](https://developer.mozilla.org/en-US/docs/Web/API/SpeechRecognition/available_static)
