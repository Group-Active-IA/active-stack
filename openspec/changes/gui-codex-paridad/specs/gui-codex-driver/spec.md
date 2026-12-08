## ADDED Requirements

### Requirement: Skills y preguntas en el chat de Codex
El driver de Codex SHALL ofrecer las skills que informa el agente, mostrar las herramientas que empieza y trasladar sus preguntas a la persona.

#### Scenario: Llamar una skill
- **WHEN** la persona envía `$nombre` de una skill informada
- **THEN** el turno incluye esa skill y la conversación lo muestra

#### Scenario: Comando inexistente
- **WHEN** el mensaje empieza con `/` y no es un comando ni una skill
- **THEN** se rechaza sin enviarlo al agente

#### Scenario: Pregunta con secreto
- **WHEN** el agente pide un dato secreto
- **THEN** el panel rechaza la pregunta
