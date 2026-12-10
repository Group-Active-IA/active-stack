## ADDED Requirements

### Requirement: Redirigir un turno de Codex

La GUI MUST permitir enviar un mensaje al turno de Codex que la persona está viendo, y ofrecer la cola como una segunda acción.

#### Scenario: Redirección aceptada

- **WHEN** la persona redirige un turno activo
- **THEN** el App Server acepta el mensaje para ese turno y la GUI lo muestra en el chat

#### Scenario: Turno reemplazado o terminado

- **WHEN** el turno observado termina antes de que el servidor acepte el mensaje
- **THEN** la GUI informa el fallo y conserva el borrador para que la persona decida cómo enviarlo
