# Verificación visual de GUI-17

Comparación con el [mockup aprobado](approved/index.html) a 390 × 844 y 1440 × 900. Con una sesión activa en el repositorio de prueba, abrir Nueva sesión y luego Revisar y continuar.

| Estado | Evidencia móvil | Evidencia de escritorio |
| --- | --- | --- |
| Carpeta en uso y selección | [Captura](verify/mobile-carpeta.png) | [Captura](verify/desktop-carpeta.png) |
| Confirmación de worktree | [Captura](verify/mobile-confirmacion.png) | [Captura](verify/desktop-confirmacion.png) |

- Menor, escritorio y móvil. El mockup presenta la selección como pantalla independiente. La interfaz la ubica dentro de Nueva sesión y conserva visibles los controles de agente y modo, además de la terminal activa debajo del formulario. Presenta la ruta Git real y el número de sesiones abiertas. En ambos tamaños la página conserva el ancho de la ventana.
- Menor, consola y red. Chromium registró el bloqueo por CSP de estilos en línea de xterm, un 404 de favicon y una petición de meta cancelada al navegar durante el arranque. El texto de la PTY de prueba se muestra en la captura de escritorio y el flujo de apertura y cierre completó las respuestas HTTP 200 y 204. La comprobación visual no cubrió colores ANSI ni desplazamiento de salida larga.

Se usó el servidor real con HOME y repositorio temporal, un agente local de prueba y una terminal PTY. La prueba creó una segunda sesión aislada y confirmó que un archivo no rastreado permaneció después de cerrarla. La revisión posterior deja cada worktree y su rama al cerrar, con o sin cambios. Las capturas corresponden a la revisión anterior del texto de confirmación. Go comprueba la retención con Git real, incluidos archivos ignorados o cambios ocultos por el índice.
