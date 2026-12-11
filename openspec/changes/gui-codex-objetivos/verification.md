# Verificación de GUI-34

App Server 0.176.0-alpha.10 con proveedor local sintético. El objetivo de 1 token llegó a `budgetLimited` con 92 tokens informados. La reapertura conservó el objetivo y sus contadores y, al reabrirlo mientras estaba activo, el chat recibió el identificador del turno autónomo. Playwright comprobó edición, pausa y baja, además del rechazo en un hilo efímero. Se inspeccionaron las capturas de escritorio y móvil.

## Verificación sobre la base actual

Se probó sobre `main-UI` `8904bc2` con el candidato de Modo Plan del PR #187, integrado en main-UI. Se conservó el bloqueo de cambio de modo y permisos durante un objetivo activo. En Chrome con App Server y proveedor local descartable se verificaron el hilo efímero, el límite de presupuesto, la reapertura, el turno autónomo, la pausa y la baja. También pasaron 407 pruebas web, TypeScript, build, Go con detector de carreras y OpenSpec estricto.

## Segunda revisión

Si falla la consulta del objetivo, el driver sigue reconociendo inicios autónomos del mismo hilo. Conserva el bloqueo de permisos y de Modo Plan hasta recibir un estado conocido. La baja y su confirmación se deshabilitan mientras haya un turno en curso. Go verifica el fallo de lectura, la notificación autónoma y el rechazo antes de enviar una baja. La prueba del editor verifica también que un turno iniciado después de abrir la confirmación deshabilita el botón.
