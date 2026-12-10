## Why

La ficha GUI-33 incorpora el modo Plan del App Server al compositor de Codex. El chat muestra el progreso y el plan del turno y conserva las preguntas estructuradas durante la planificación.

## What Changes

- Descubrir los modos de colaboración y activar Plan con el control del compositor o `/plan`.
- Mostrar pasos, estado y propuesta del turno informado por Codex.
- Permitir descartar la propuesta o pasar a implementación en la misma sesión mediante una acción explícita.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver` — colaboración en modo Plan, progreso y transición explícita.

## Impact

Driver de Codex, API local de chat y compositor.
