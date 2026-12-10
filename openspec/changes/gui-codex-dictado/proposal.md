## Why

La entrada por voz de Codex reduce la escritura manual. Active Stack necesita pasar el resultado por el mismo borrador editable y la misma confirmación de envío que usa el teclado.

## What Changes

- Agregar a Codex controles de dictado local para iniciar, detener o cancelar.
- Insertar al final del borrador el texto reconocido y conservar las ediciones hechas durante la escucha. Recuperar resultados finales si falla el motor.
- Ofrecer la preparación del paquete de idioma local con autorización explícita. Si el navegador carece de reconocimiento local para el idioma, informar que el dictado del teclado puede usar la nube según la configuración del sistema.

## Capabilities

### Modified Capabilities

- `gui-codex-driver`: dictado local en el compositor de Codex.

## Impact

Compositor web y traducciones de la GUI. El audio queda en el reconocimiento local del navegador. El agente recibe el texto por el flujo de envío existente.
