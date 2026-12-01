## Why

La GUI necesita conversar con Claude Code desde un proyecto local y ofrecer una terminal si el proceso o protocolo falla. Los drivers posteriores necesitan un contrato común con capacidades declaradas.

## What Changes

- Define `AgentDriver`, el ciclo de vida de `Session` y los eventos normalizados.
- Agrega chat de Claude Code por CLI estructurada con herramientas deshabilitadas y fallback explícito a la terminal.
- Implementa y prueba el diálogo de autorización medido por fixtures. La disponibilidad de edición real queda condicionada a verificar la mediación de todas las escrituras en una CLI soportada.

## Capabilities

### New Capabilities

- `gui-agent-driver`: contrato entre la GUI y un agente externo, con chat, eventos y aprobación explícita.

### Modified Capabilities

Ninguna.

## Impact

`internal/gui/drivers`, gestor de sesiones, router autenticado y componente local de Claude Code. El proveedor de autenticación sigue siendo la CLI oficial.
