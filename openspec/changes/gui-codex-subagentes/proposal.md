## Why

El chat de Codex registra una llamada genérica de delegación. El inspector Agentes necesita mostrar qué trabajo se delegó, qué resultado devolvió y cómo terminó cada intento.

## What Changes

- Proyectar las delegaciones y los turnos hijos confirmados por el App Server en el inspector Agentes.
- Mostrar estado, resultado o error y permitir abrir la conversación hija observada desde la sesión padre.
- Conservar los límites de sesión y mantener los estados coherentes al interrumpir el turno padre.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver`: seguimiento de delegaciones nativas y conversación hija en memoria.

## Impact

Driver Codex, eventos en memoria del chat, inspector compartido y sus textos.
