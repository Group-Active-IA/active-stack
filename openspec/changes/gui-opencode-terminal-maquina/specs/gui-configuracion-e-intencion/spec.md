# Spec Delta

## ADDED Requirements

### Requirement: Modelo predeterminado de OpenCode
La configuración SHALL ofrecer como modelo predeterminado de OpenCode los que informa la CLI y MUST conservar el guardado mientras la lista no esté disponible.

#### Scenario: Guardar un predeterminado
- **WHEN** la persona guarda un modelo de OpenCode
- **THEN** las sesiones nuevas lo usan y el panel no escribe en la configuración de OpenCode
