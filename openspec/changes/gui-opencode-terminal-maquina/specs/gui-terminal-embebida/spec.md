# Spec Delta

## ADDED Requirements

### Requirement: Modelo y agente de una terminal de OpenCode
La pantalla SHALL ofrecer los modelos y agentes principales que informa el OpenCode instalado, y el servidor MUST rechazar un valor que no esté en esa lista.

#### Scenario: Abrir con una elección
- **WHEN** la persona elige modelo y agente y abre la terminal
- **THEN** OpenCode arranca con esos dos valores

#### Scenario: La CLI no informa la lista
- **WHEN** la consulta falla o excede el tiempo
- **THEN** la terminal se puede abrir con los valores predeterminados de OpenCode y la pantalla lo dice

### Requirement: Continuar una conversación guardada de OpenCode
El panel SHALL listar solo las conversaciones de OpenCode cuya carpeta pertenece al proyecto y continuar la elegida.

#### Scenario: Conversación de otra carpeta
- **WHEN** se pide continuar una conversación que no es del proyecto
- **THEN** el servidor la rechaza como inexistente

### Requirement: Reanudar solo con identidad comprobada
El panel SHALL ofrecer reanudar o cambiar el modelo de una terminal de OpenCode terminada solo cuando puede atribuirle una única conversación. MUST NOT adivinar.

#### Scenario: Dos conversaciones nuevas en la misma carpeta
- **WHEN** al terminar la terminal hay más de una conversación que podría ser la suya
- **THEN** no se ofrece reanudar y la conversación se elige de la lista
