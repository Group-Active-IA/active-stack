# Verificación visual de Reconexión y guardado

2026-12-01. Chromium, darwin/amd64, producto `16ba70c`.

| Viewport | Mockup aprobado | Aplicación |
|---|---|---|
| 1440 × 900 | [Escritorio](../GUI-16/previews/desktop.png) | [Escritorio](desktop.png) |
| 390 × 844 | [Móvil](../GUI-16/previews/mobile.png) | [Móvil](mobile.png) |

Se interrumpió una lectura de salida del fixture. La UI mantuvo la consola y mostró el aviso y Reconectar. El guardado permanecía apagado. En escritorio el panel de guardado queda a la derecha y en móvil se apila debajo. No hubo desbordamiento horizontal.

Diferencias menores: se conserva el shell de Sesiones, el panel de modo y los controles de nueva sesión y cierre. Reconectar aparece junto al aviso y el panel de guardado incluye el límite de copia. En móvil se llega al guardado desplazando la página, porque la terminal real es más alta que la del mockup.

La prueba de navegador reanudó desde el mismo cursor tras una interrupción deliberada. La recarga mantuvo el PID y mostró una sola vez la salida previa. El fixture probó el opt-in, la salida capturada desde ese momento, el estado tras matar el proceso y el borrado confirmado. Las capturas corresponden a la vista interrumpida antes de reintentar.
