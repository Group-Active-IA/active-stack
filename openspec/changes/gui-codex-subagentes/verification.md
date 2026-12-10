# Verificación GUI-38

## Revisión de la PR #179

- App Server 0.176.0-alpha.10 con colaboración v2 y Chromium contra un proveedor local sintético. Al presionar Detener, la ejecución pendiente pasó a «Seguimiento cerrado» y la completada conservó su respuesta. El siguiente mensaje delegó en un hijo nuevo. Su fila mostró «Completado» y el inspector permitió abrir y leer `RESULTADO-GUI38-DESPUES-STOP`. Sin errores de JavaScript.
- Las pruebas de protocolo cubren el siguiente turno después de Stop en v2 y de un fallo en v1. En ambos casos se verifican los dos órdenes de llegada del evento padre y los del hijo. Un vínculo tardío de un padre anterior y dos turnos candidatos del mismo receptor quedan excluidos.
- Pasaron las suites Go con detector de carreras de `drivers/codex`, `session` y `server`, TypeScript, 375 pruebas web, el build y `openspec validate gui-codex-subagentes --strict`.

## App Server y navegador en la revisión inicial

- macOS ARM64, Codex App Server 0.176.0-alpha.10, aplicación compilada y Chromium. Se usó un proveedor Responses local sintético y un `CODEX_HOME` descartable con colaboración v2. La preferencia real del usuario no se modifica.
- El turno padre inició dos hilos hijos con la misma tarea sintética. Agentes mostró dos intentos, el estado Completado y la respuesta `RESULTADO-GUI38`. Abrir el primero mostró sus respuestas observadas. Volver a Agentes conservó el chat y restituyó el foco al control de apertura.
- Al interrumpir el padre, el intento que seguía en curso pasó a Interrumpido. El intento completado conservó su resultado. En una segunda ejecución, un error sintético del proveedor dejó el otro intento en Falló sin mostrar el error crudo. Ambos recorridos terminaron sin errores de JavaScript.
- Se inspeccionaron la lista a 1440 × 900 y la vista hija a 390 × 844. Al apilar el chat y el inspector se comprobó que el compositor termina antes del borde superior del inspector.

## Pruebas

- Go con detector de carreras en `internal/gui/drivers/codex`, `internal/gui/session` e `internal/gui/server`.
- Una respuesta de metadatos con padre o directorio distinto, y una notificación en conflicto que intenta cambiar el receptor mientras se lee la metadata original, no transfieren el contenido. Tampoco se exponen prompts ni detalles de errores o resultados crudos de herramientas.
- Las pruebas de interrupción cubren eventos de un hijo previamente conocido, un hijo tardío nunca registrado y un seguimiento explícito válido que inicia un intento separado. Los turnos completados aceptan solo los eventos de hijos que ya se estaban observando.
- TypeScript, 374 pruebas web, build web y `openspec validate gui-codex-subagentes --strict`.
- La suite Go completa falla en `launchcontrol.TestAcquireSerializesProfile` con `openat instance.lock: no such file or directory` en esta máquina. El mismo caso falla por separado sobre un archivo Git limpio de la base `f41cbbc`. Los demás paquetes, incluidos los afectados, pasaron.

## Alcance observado

La vista contiene las respuestas observadas en vivo por el chat. El App Server local rechaza las consultas de historial para hilos efímeros. La sesión no pide ese historial. Tras una interrupción o fallo, versiones que omiten un vínculo explícito entre el siguiente turno padre y el hijo pueden dejar sin vista un nuevo intento ambiguo.
