## ADDED Requirements

### Requirement: Inspección del catálogo y las capacidades de una sesión de Codex

La GUI MUST ofrecer comandos locales para inspeccionar el estado de la sesión, la revisión de cambios y las capacidades MCP observadas. Los comandos locales se resuelven sin enviar un turno al agente.

#### Scenario: Mostrar el estado de servidores en el hilo

- **WHEN** la persona ejecuta `/mcp` durante un chat de Codex
- **THEN** la GUI muestra el estado que App Server notificó para ese hilo y nombres de herramientas de llamadas ya observadas
- **AND** la consulta no ejecuta herramientas, inicia conexiones, refresca MCP ni abre un flujo de autenticación

#### Scenario: Consultar una sesión sin observaciones

- **WHEN** el runtime aún no informó servidores para el hilo
- **THEN** el chat indica que no hay observaciones y no afirma que no exista configuración MCP

#### Scenario: Diferenciar memoria nativa y memorias de Engram

- **WHEN** la persona ejecuta `/memories`
- **THEN** la GUI identifica la preparación de los datos de memoria v2 por separado de Engram, aclara que la activación se configura aparte y distingue una operación no soportada de otros fallos

#### Scenario: Invocar una skill o compactar

- **WHEN** el App Server informa una skill habilitada o la persona elige `/compact`
- **THEN** la interfaz muestra la descripción disponible de la skill, conserva su invocación y envía la compactación por el protocolo existente
