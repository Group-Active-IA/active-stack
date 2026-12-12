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

### Requirement: Confinar ejecuciones sin supervisión

El planificador MUST exigir un perfil desatendido previamente aprobado, con raíces de lectura y escritura explícitas y red deshabilitada. MUST verificar el confinamiento en cada inicio y rechazar `danger-full-access`, `bypassPermissions` y sus equivalentes. MUST suspender la tarea si el perfil falta o pierde su confinamiento, sin sustituirlo por otro.

#### Scenario: Perfil sin confinamiento comprobado

- **WHEN** el perfil es irrestricto, usa bypass o el servicio no puede comprobar su aplicación
- **THEN** el planificador no inicia el turno y muestra que la tarea requiere revisión

#### Scenario: El transporte prepara un turno

- **WHEN** el ejecutor abre una sesión para una ocurrencia autorizada
- **THEN** el transporte usa un perfil dedicado sin MCP, hooks ni permisos recordados heredados
- **AND** solo recibe la consigna después de comprobar el perfil efectivo, las raíces del proyecto y el bloqueo de red para ese turno

### Requirement: Revalidar la autorización antes de cada ejecución

Antes de reservar cada ejecución, el planificador MUST revalidar el prompt, agente, proyecto, directorio canónico, perfil, hooks, ajustes locales, reglas locales y permisos recordados, incluidos «Permitir siempre». La ejecución desatendida MUST excluir hooks y permisos recordados y MUST suspenderse si esa exclusión no se puede verificar.

#### Scenario: Cambia el contexto de ejecución

- **WHEN** cambia el prompt, agente, proyecto, directorio, perfil, hooks, reglas locales o permisos recordados respecto de lo confirmado
- **THEN** la tarea queda suspendida hasta una nueva confirmación y se vuelve a verificar el confinamiento

### Requirement: Acotar los turnos sin supervisión

El planificador MUST limitar la duración de cada turno a 15 minutos y MUST interrumpirlo si requiere intervención humana.

#### Scenario: Aprobación o pregunta durante un turno

- **WHEN** el agente pide aprobación o una respuesta humana
- **THEN** la aplicación interrumpe el turno, conserva un estado que remite a revisión manual y nunca concede permisos ni responde automáticamente

#### Scenario: Se agota el tiempo de ejecución

- **WHEN** una ocurrencia alcanza 15 minutos desde el arranque de su turno
- **THEN** la aplicación solicita su interrupción y cierra la sesión de esa ocurrencia, registra el límite alcanzado y no reintenta el turno automáticamente

### Requirement: Registrar cada ocurrencia con inicio único

El planificador MUST reservar de forma duradera la clave compuesta por ID de tarea e instante UTC antes de iniciar el turno. MUST impedir un segundo arranque para la misma clave y nuevos arranques de la tarea mientras una ocurrencia previa no tenga finalización confirmada o resolución manual.

#### Scenario: Se repite o se solapa un disparo

- **WHEN** se recibe una clave ya reservada o llega otra ocurrencia mientras una ejecución de la tarea sigue activa
- **THEN** la clave repetida no vuelve a arrancar y el solapamiento se registra como omitido

#### Scenario: El servicio estaba apagado

- **WHEN** se reinicia el servicio después de que venció una ocurrencia sin reserva
- **THEN** la aplicación registra la ocurrencia como vencida sin ejecutar una recuperación retroactiva

#### Scenario: Pausa o cancelación de una tarea con turno activo

- **WHEN** se pausa o cancela una tarea mientras se ejecuta una ocurrencia
- **THEN** se deshabilitan sus disparos futuros y el turno en curso conserva un control independiente de interrupción


### Requirement: Conservar borradores e historial con la ejecución desactivada

La GUI MUST permitir crear y editar borradores de tareas de un proyecto registrado, pausarlos, cancelarlos y consultar el historial local. Las lecturas y mutaciones MUST limitarse al proyecto consultado. Cada mutación MUST comprobar la revisión vigente. La GUI MUST indicar que la ejecución desatendida está deshabilitada hasta verificar el aislamiento.

#### Scenario: Se crea un borrador mientras falta validar el aislamiento

- **WHEN** la persona guarda una definición con consigna y regla civil válidas
- **THEN** la definición queda como borrador y se puede consultar después de reiniciar
- **AND** la GUI no agenda, reserva ni inicia ningún turno por guardar el borrador

#### Scenario: Una edición se presenta con una revisión que ya cambió

- **WHEN** otra solicitud modificó la definición desde que el cliente la leyó
- **THEN** la solicitud del cliente anterior se rechaza sin reemplazar la definición guardada

#### Scenario: Se consulta el historial de una tarea cancelada

- **WHEN** la persona cancela una definición y más tarde abre su historial
- **THEN** se conserva el estado cancelado y se muestran solo ocurrencias registradas para esa tarea en ese proyecto
