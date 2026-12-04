## MODIFIED Requirements

### Requirement: Aprobación específica de archivo

El driver SHALL correlacionar cada pedido mediado con su hilo, turno e ítem y conceder únicamente la edición textual exacta, revisada y decidida explícitamente. Toda edición mediada SHALL quedar confinada a la carpeta de sesión. El driver SHALL rechazar ampliaciones, aprobaciones de sesión y cambios ambiguos.

#### Scenario: La persona autoriza el cambio exacto

- **WHEN** se aprueba un pedido vigente con cambio exacto y preimagen verificada
- **THEN** se aplica únicamente el cambio mostrado dentro de la carpeta de sesión, con autorización de una vez y sin conceder acceso adicional al shell.

#### Scenario: La persona rechaza la creación

- **WHEN** la persona rechaza un pedido revisable para crear un archivo
- **THEN** el pedido se deniega y el archivo no se crea.

#### Scenario: La edición necesita una ampliación de permisos

- **WHEN** el runtime ofrece únicamente una reejecución sin confinamiento o la preimagen cambia antes de aplicar la decisión
- **THEN** el driver rechaza el pedido y comunica el resultado.

## ADDED Requirements

### Requirement: Perfil de Active Stack por sesión de Codex

El chat SHALL resolver el perfil desde la selección guardada de Codex en Active Stack al abrir la sesión y mostrar el perfil efectivo y su directorio. El shell SHALL permanecer bajo sandbox con la red de herramientas deshabilitada durante toda la sesión.

#### Scenario: Estricto

- **WHEN** la selección guardada es Estricto
- **THEN** el shell puede leer archivos permitidos y ejecutar comandos de solo lectura bajo `read-only` y `on-request`. La escritura por shell se bloquea y las ediciones textuales elegibles pasan por el diff mediado.

#### Scenario: Balanceado

- **WHEN** la selección guardada es Balanceado
- **THEN** se usa `workspace-write` y `on-request`. Las acciones permitidas se ejecutan en el sandbox y los pedidos elegibles de aprobación se presentan a la persona.

#### Scenario: Bypass con sandbox

- **WHEN** la selección guardada es Bypass
- **THEN** el chat indica «Bypass (con sandbox)» y usa `workspace-write` y `never`. Las acciones permitidas se ejecutan sin confirmación y cualquier acción que requiera salir de la política se bloquea.

#### Scenario: Selección ausente, inválida o ilegible

- **WHEN** falta la selección de Codex, el perfil es inválido o el recibo no se puede leer
- **THEN** el chat aplica Estricto e informa el motivo.

#### Scenario: Cambio de selección

- **WHEN** la persona cambia el perfil guardado con una sesión abierta y luego abre una nueva
- **THEN** la sesión existente conserva el perfil con el que inició y la nueva refleja la selección actual.

### Requirement: Lectura y ejecución confinadas en el chat

Codex SHALL leer archivos permitidos y ejecutar comandos mediante el runtime sandboxeado del chat. El confinamiento SHALL mantenerse durante el arranque, la ejecución y cualquier reintento permitido por una decisión.

#### Scenario: Lectura real y resultado del comando

- **WHEN** la persona pide leer un archivo de prueba permitido y después ejecutar `git status`
- **THEN** el chat devuelve el contenido leído y muestra el comando, su directorio, salida acotada y código de retorno reales.

#### Scenario: Límites de escritura y red

- **WHEN** un comando intenta escribir fuera del directorio real de la sesión, seguir una redirección o un enlace que sale de él, o acceder a la red
- **THEN** el sandbox impide el efecto y el chat indica el bloqueo.

#### Scenario: Solicitud de comando elegible

- **WHEN** Codex solicita aprobación para un comando identificable y se verifica que la autorización conserva el sandbox y el alcance efectivo
- **THEN** en un perfil con aprobaciones la GUI permite decidir una vez sobre ese comando, directorio, hilo y turno.

#### Scenario: Solicitud incompatible o regla heredada

- **WHEN** un pedido o una regla heredada permitiría ejecutar un comando fuera del sandbox, cambiar el alcance, retener el permiso o habilitar red
- **THEN** se impide la ejecución y se informa el motivo sin ofrecer aprobación.

#### Scenario: Sandbox no verificable

- **WHEN** falla el aprovisionamiento o el runtime no puede confirmar y hacer cumplir la política esperada
- **THEN** el chat informa el fallo, no ejecuta herramientas y ofrece el camino explícito a la terminal.
