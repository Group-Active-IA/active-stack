## Why

Una conversación de Codex deja de estar disponible cuando se detiene el chat o se reinicia la GUI. GUI-29 permite recuperarla si la persona eligió guardarla.

## What Changes

- Guardado voluntario en el historial nativo de Codex.
- Reanudación del mismo hilo desde su carpeta original, incluidos los worktrees administrados por Active Stack.
- Recuperación del texto reciente y avisos para hilos o carpetas que ya no están disponibles.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver`: reanudación de hilos guardados expresamente por la GUI.

## Impact

App Server de Codex, gestor de sesiones y selector de sesiones de la GUI.
