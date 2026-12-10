# Evidencia inicial

La enumeración JSON del App Server 0.176.0-alpha.10 no contiene endpoints de automatizaciones, scheduling o cron. El gestor de sesiones de Active Stack expone el ciclo de cada chat y el perfil nativo seleccionado, sin registro de ocurrencias. La parte publicada de GUI-36 en el PR #177 presenta resultados de comandos. El perfil apto para ejecutar una tarea desatendida sigue pendiente de revisión e implementación.

Queda especificado un scheduler local con reloj inyectable. El resultado de esta ronda es el diseño revisable. La persistencia de tareas y la ejecución del producto siguen pendientes.

## Cobertura requerida antes de implementar

La especificación incluye casos verificables para selección y pérdida de confinamiento, hooks y permisos recordados, preguntas y aprobaciones, límite de 15 minutos, inicio único, solapamiento y recuperación tras reinicio. El reloj inyectable permite verificar vencimientos y el cambio de hora sin lanzar una ejecución de usuario. La implementación del planificador y la aprobación del perfil confinado siguen pendientes.
