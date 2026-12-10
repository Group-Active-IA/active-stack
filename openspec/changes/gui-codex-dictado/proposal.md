## Why

La entrada por voz de Codex reduce la escritura manual. Active Stack necesita pasar el resultado por el mismo borrador editable y la misma confirmación de envío que usa el teclado.

## What Changes

- Agregar a Codex controles de dictado local para iniciar, detener o cancelar.
- Insertar al final del borrador el texto reconocido y conservar las ediciones hechas durante la escucha.
- Indicar el estado de reconocimiento y ofrecer el borrador para el dictado del teclado si el navegador carece de reconocimiento local para el idioma.

## Capabilities

### Modified Capabilities

- `gui-codex-driver`: dictado local en el compositor de Codex.

## Impact

Compositor web y traducciones de la GUI. El audio queda en el reconocimiento local del navegador. El agente recibe el texto por el flujo de envío existente.
