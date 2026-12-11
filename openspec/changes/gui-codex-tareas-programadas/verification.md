# Evidencia inicial

La enumeración JSON del App Server 0.176.0-alpha.10 no contiene endpoints de automatizaciones, scheduling o cron. El gestor de sesiones de Active Stack expone el ciclo de cada chat y el perfil nativo seleccionado, sin registro de ocurrencias. La parte publicada de GUI-36 en el PR #177 presenta resultados de comandos. El perfil apto para ejecutar una tarea desatendida sigue pendiente de revisión e implementación.

Queda especificado un scheduler local con reloj inyectable. El resultado de esta ronda es el diseño revisable. La persistencia de tareas y la ejecución del producto siguen pendientes.

## Cobertura requerida antes de implementar

La especificación incluye casos verificables para selección y pérdida de confinamiento, hooks y permisos recordados, preguntas y aprobaciones, límite de 15 minutos, inicio único, solapamiento y recuperación tras reinicio. El reloj inyectable permite verificar vencimientos y el cambio de hora sin lanzar una ejecución de usuario. La implementación del planificador y la aprobación del perfil confinado siguen pendientes.


## Línea base del seguimiento tras #192

En `main-UI` `932ff7a` se regeneró el esquema experimental de Codex App Server 0.176.0-alpha.10. No enumera métodos de programación, automatización ni cron.

Se ejercitó un prototipo temporal de resolución civil en Go con `time.ZoneBounds` y datos IANA. Pasaron cuatro casos:

| Zona | Fecha y hora civil | Resultado |
|---|---|---|
| America/New_York | 2026-03-08 02:30 | Hora inexistente. Se omite. |
| America/New_York | 2026-11-01 01:30 | Dos instantes. Se acepta primero 05:30 UTC. |
| Australia/Lord_Howe | 2026-04-05 01:45 | Transición de 30 minutos. Se acepta primero 14:45 UTC del día anterior. |
| America/Argentina/Mendoza | 2026-12-11 09:30 | Un instante, 12:30 UTC. |

El prototipo verifica la política de calendario. Quedan pendientes la integración con el servidor, las pruebas de reserva persistente y la aprobación del perfil para las ejecuciones.

### Reserva de ocurrencias

En una base SQLite descartable se probó el contrato transaccional con dos conexiones que intentaron reservar la misma clave al mismo tiempo. Solo una reservó. Una ocurrencia distinta quedó bloqueada mientras la primera estuvo reservada. Tras reabrir la base, la primera pasó a incierta y ambas claves siguieron bloqueadas. Luego de resolver manualmente la primera, solo la nueva clave se pudo reservar. Este experimento verifica los estados y restricciones propuestos. La elección del almacenamiento de producto sigue abierta.
