## Why

Codex debe poder conversar y mostrar cambios autorizables desde el panel común de sesiones usando su CLI oficial.

## What Changes

- Agrega un `AgentDriver` para Codex app-server por stdio, con versión verificada y sesión efímera.
- Normaliza un cambio de archivo exacto para el diálogo de GUI-21. Deniega cambios ambiguos y ampliaciones de permisos.
- Selecciona las pantallas por capacidades declaradas y conserva el flujo de terminal.

## Capabilities

### New Capabilities

- `gui-codex-driver`: integración Codex por app-server con permisos de cambios de archivo acotados.

### Modified Capabilities

Ninguna.

## Impact

`internal/gui/drivers/codex`, registro de sesiones y presentación del chat común.
