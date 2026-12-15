# Spec Delta

## ADDED Requirements

### Requirement: Modelo y agente de una terminal de OpenCode
La pantalla SHALL ofrecer los modelos y los agentes principales no ocultos que informa el OpenCode instalado, y el servidor MUST rechazar un valor que no esté en esa lista.

#### Scenario: Abrir con una elección
- **WHEN** la persona elige modelo y agente y abre la terminal
- **THEN** OpenCode arranca con esos dos valores

#### Scenario: La CLI no informa la lista
- **WHEN** la consulta falla o excede el tiempo
- **THEN** la terminal se puede abrir con los valores predeterminados de OpenCode y la pantalla lo dice

### Requirement: Continuar una conversación guardada de OpenCode
El panel SHALL listar solo las conversaciones de OpenCode cuya carpeta pertenece al proyecto, continuar la elegida y avisar cuando la lista llega a su tope.

#### Scenario: Lista recortada
- **WHEN** la consulta devuelve tantas conversaciones como el máximo pedido
- **THEN** la pantalla avisa que puede haber conversaciones que no se muestran

#### Scenario: Conversación de otra carpeta
- **WHEN** se pide continuar una conversación que no es del proyecto
- **THEN** el servidor la rechaza como inexistente

### Requirement: Reanudar solo con identidad comprobada
El panel SHALL ofrecer reanudar o cambiar el modelo de una terminal de OpenCode terminada solo cuando él mismo creó la conversación con la que la abrió. MUST NOT atribuirle una conversación por descarte.

#### Scenario: Identidad fijada al abrir
- **WHEN** el panel crea la conversación y abre la terminal con su identificador
- **THEN** al terminar se ofrece reanudar esa conversación

#### Scenario: No se pudo crear la conversación
- **WHEN** la creación falla o la CLI no la abre
- **THEN** la terminal se abre sin identificador, no se ofrece reanudar y la conversación se elige de la lista
