## 1. Protocolo

- [x] 1.1 Leer, cambiar y quitar objetivos por hilo con el App Server.
- [x] 1.2 Asociar notificaciones y turnos autónomos al hilo sin cambiar su política aplicada.

## 2. Compositor

- [x] 2.1 Abrir el editor con el comando y el control del chat.
- [x] 2.2 Mostrar límites, contadores, estados de disponibilidad y acciones.

## 3. Verificación

- [x] 3.1 Probar persistencia, cambio de estado y límite con fixtures y el App Server instalado.
- [x] 3.2 Ejecutar las suites afectadas y validar el change.

App Server 0.176.0-alpha.10 con proveedor local sintético. El objetivo de 1 token llegó a `budgetLimited` con 92 tokens informados. La reapertura conservó el objetivo y sus contadores y, al reabrirlo mientras estaba activo, el chat recibió el identificador del turno autónomo. Playwright comprobó edición, pausa y baja, además del rechazo en un hilo efímero. Se inspeccionaron las capturas de escritorio y móvil.

## Verificación sobre la base actual

Se probó sobre `main-UI` `8904bc2` con el candidato de Modo Plan del PR #187, que debe integrarse primero. Se conservó el bloqueo de cambio de modo y permisos durante un objetivo activo. En Chrome con App Server y proveedor local descartable se verificaron el hilo efímero, el límite de presupuesto, la reapertura, el turno autónomo, la pausa y la baja. También pasaron 407 pruebas web, TypeScript, build, Go con detector de carreras y OpenSpec estricto.
