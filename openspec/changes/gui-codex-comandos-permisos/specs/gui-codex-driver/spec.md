## ADDED Requirements

### Requirement: Mostrar el resultado de un comando nativo de Codex

El chat MUST correlacionar los resultados de los comandos de App Server con la llamada de su turno. Debe mostrar, cuando estén disponibles, el estado final y el código de salida. Los argumentos y la salida libre quedan fuera del evento del navegador.

#### Scenario: El servidor completa una ejecución

- **WHEN** App Server informa el inicio y la finalización de un comando del turno activo
- **THEN** la tarjeta muestra el estado y el código informado para el mismo comando

#### Scenario: El comando se rechaza o no tiene salida

- **WHEN** el servidor informa una ejecución rechazada o sin texto de salida
- **THEN** la tarjeta muestra el estado terminal y el código solo si el servidor lo informó

#### Scenario: Llega un resultado de otro turno

- **WHEN** un resultado pertenece a otro hilo o a un turno que terminó
- **THEN** la GUI descarta la notificación para que no reemplace resultados del turno activo

### Requirement: Diagnosticar cambios preparados con confirmación y confinamiento

La persona MUST confirmar cada diagnóstico de los cambios preparados de Git en el chat de Codex. La confirmación MUST caducar y vincularse a la sesión, el proyecto, el checkout y la identidad de sus metadatos Git. El diagnóstico MUST ejecutarse con un perfil separado de solo lectura y sin red, comprobado antes de lanzar Git. La respuesta solo debe contener conteos y el código de salida.

#### Scenario: Diagnóstico confirmado en el ámbito admitido

- **WHEN** se confirma una revisión vigente en un checkout registrado o en su worktree administrado, y se comprueba el perfil en esta plataforma
- **THEN** el diagnóstico resume los cambios preparados y devuelve los conteos sin nombres, rutas ni salida libre

#### Scenario: Alcance cambiado, confirmación vencida o perfil no comprobado

- **WHEN** la confirmación caduca, se reutiliza, cambia el checkout o los metadatos Git, o no se comprueba el aislamiento
- **THEN** Git no inicia y la GUI muestra el estado que permite revisar una operación nueva o indica que el diagnóstico no está disponible
