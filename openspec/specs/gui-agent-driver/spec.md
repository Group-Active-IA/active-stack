# gui-agent-driver Specification

## Purpose

La GUI necesita conversar con Claude Code desde un proyecto local y ofrecer una terminal si el proceso o protocolo falla. Los drivers posteriores necesitan un contrato común con capacidades declaradas.

## Requirements

### Requirement: Agente opcional con capacidades declaradas

La aplicación SHALL usar el contrato de driver para resolver capacidades y ejecutar un chat de un proyecto registrado. La aplicación SHALL conservar un camino explícito a la terminal cuando el driver no esté disponible o falle.

#### Scenario: El proceso termina

- **WHEN** Claude Code termina o produce un evento ilegible
- **THEN** la sesión informa el fallo y permite abrir terminal sin repetir un mensaje.

### Requirement: Permiso de una sola vez

El sistema SHALL enviar una autorización de escritura exclusivamente para un pedido reconocido, vigente y decidido explícitamente. En producción, la aplicación SHALL mantener deshabilitada la edición dirigida hasta verificar que la CLI obliga a pedir autorización para todas las escrituras habilitadas.

#### Scenario: Rechazo del pedido

- **WHEN** la persona rechaza un pedido válido de un runtime mediado
- **THEN** el driver devuelve denegación y el runtime de prueba conserva el archivo.

#### Scenario: El pedido vence o se repite

- **WHEN** llega una aprobación con un ID vencido, resuelto o desconocido
- **THEN** el driver rechaza la decisión y no concede un permiso adicional.
