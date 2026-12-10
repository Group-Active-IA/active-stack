## ADDED Requirements

### Requirement: Programar una tarea autorizada de un proyecto

El planificador MUST exigir confirmación del proyecto, entorno, perfil efectivo, texto y regla de recurrencia antes de habilitar una tarea. Debe mostrar la próxima ocurrencia y los estados de ejecución.

#### Scenario: Crear, pausar y cancelar

- **WHEN** se guarda una tarea autorizada y más tarde se pausa o cancela
- **THEN** se conserva el historial y se quita la próxima ocurrencia mientras la tarea está pausada o cancelada

#### Scenario: Reiniciar con una ocurrencia en estado incierto

- **WHEN** el servicio reinicia después de reservar una ocurrencia cuyo desenlace no conoce
- **THEN** muestra el estado incierto y nunca vuelve a iniciar esa ocurrencia automáticamente

#### Scenario: El contexto autorizado cambia

- **WHEN** cambia el proyecto, el entorno efectivo o el perfil aprobado
- **THEN** la próxima ejecución se suspende y solicita revisar la nueva configuración

#### Scenario: Cambia la hora local

- **WHEN** la hora programada se omite o se repite al cambiar el huso horario
- **THEN** se omite la hora inexistente y se usa la primera ocurrencia de una hora repetida
