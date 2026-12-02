# gui-codex-driver Specification

## Purpose

Codex debe poder conversar y mostrar cambios autorizables desde el panel común de sesiones usando su CLI oficial.

## Requirements

### Requirement: Chat Codex por CLI oficial

La GUI SHALL usar el contrato AgentDriver y la versión verificada de Codex app-server por stdio. La CLI SHALL conservar la autenticación de ChatGPT y la GUI SHALL ofrecer la apertura de terminal si falla el driver.

#### Scenario: Sesión de chat con Codex

- **WHEN** la persona selecciona un proyecto y el chat de un agente con capacidades registradas
- **THEN** se abre la vista compartida de conversación y se muestran los mensajes del agente.

### Requirement: Aprobación específica de archivo

El driver SHALL correlacionar un pedido de archivo con su hilo, turno e ítem y SHALL responder con autorización puntual solo después de mostrar el cambio revisable y recibir una decisión explícita. El driver SHALL denegar comandos, ampliaciones, aprobaciones de sesión y cambios ambiguos.

#### Scenario: La persona autoriza el cambio exacto

- **WHEN** se aprueba un pedido vigente con cambio exacto y preimagen verificada
- **THEN** Codex recibe un permiso de una vez para ese pedido.

#### Scenario: La persona rechaza la creación

- **WHEN** la persona rechaza un pedido revisable para crear un archivo
- **THEN** Codex recibe la denegación y el archivo no se crea.
