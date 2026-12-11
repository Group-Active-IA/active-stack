# Evidencia inicial

La enumeración JSON del App Server 0.176.0-alpha.10 no contiene endpoints de automatizaciones, scheduling o cron. El gestor de sesiones de Active Stack expone el ciclo de cada chat y el perfil nativo seleccionado, sin registro de ocurrencias. La parte publicada de GUI-36 en el PR #177 presenta resultados de comandos. El perfil apto para ejecutar una tarea desatendida sigue pendiente de revisión e implementación.

Queda especificado un scheduler local con reloj inyectable. El resultado inicial fue el diseño revisable. La persistencia de tareas y la ejecución del producto siguen pendientes.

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

El prototipo verificó la política de calendario. La integración de la vista previa se comprobó luego sobre el código de producto. Las pruebas de reserva persistente y la aprobación del perfil siguen pendientes.

### Reserva de ocurrencias

En una base SQLite descartable se probó el contrato transaccional con dos conexiones que intentaron reservar la misma clave al mismo tiempo. Solo una reservó. Una ocurrencia distinta quedó bloqueada mientras la primera estuvo reservada. Tras reabrir la base, la primera pasó a incierta y ambas claves siguieron bloqueadas. Luego de resolver manualmente la primera, solo la nueva clave se pudo reservar. Este experimento verifica los estados y restricciones propuestos. La elección del almacenamiento de producto sigue abierta.

## Vista previa en la aplicación

Se verificó el flujo sobre `origin/main-UI` `93fdc87` con la vista previa aplicada. En un proyecto registrado, abrir **Sesiones → Calendario de Codex** y elegir `Diaria`, `2027-03-14`, `02:30` y `America/New_York`. Antes de esa fecha el resultado salta el hueco de cambio de hora y muestra `2027-03-15 02:30` local, equivalente a `2027-03-15T06:30:00Z`. Con `Una vez` la regla queda sin próxima ocurrencia.

- El cálculo puro se comprobó con reloj fijo para las tres frecuencias, primera fecha elegible, día semanal, hora pasada, hueco de una hora, salto de un día civil, hora duplicada, transición de media hora de Lord Howe y desplazamiento histórico con segundos. Si ya pasó el primer instante de una hora duplicada, la segunda aparición no se usa.
- El manejador valida la regla y exige el ID de un proyecto registrado. En el aplicativo compilado se observó HTTP 401 sin sesión, 404 con un proyecto desconocido y 400 con zona inválida. El directorio de prueba se mantuvo vacío luego de calcular la vista previa.
- Se probó el formulario de Sesiones con el proyecto activo y su reinicio al cambiar de proyecto. Un cambio de campo descarta el resultado anterior. Chrome a 1440 × 900 y 390 × 844 reprodujo los escenarios de resultado, sin ocurrencia y zona inválida, con capturas del resultado en ambos tamaños.
- Persistencia, reserva, historial operativo y ejecución de turnos quedan pendientes. El experimento SQLite previo mantiene su alcance de prototipo.
