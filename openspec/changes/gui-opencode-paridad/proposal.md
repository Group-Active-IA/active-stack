# Proposal

## Why

En el chat del panel, OpenCode solo manda texto, muestra la respuesta al terminar el turno y aprueba ediciones. Claude y Codex ya tienen modelo y modo elegibles, actividad en vivo, adjuntos y conversaciones retomables. OpenCode 1.18.32 informa por ACP los datos necesarios y el driver hoy los descarta.

## What Changes

- Selector de modelo y de agente de OpenCode (build, plan y los que informe) y menú «/» con sus comandos y skills.
- Texto y razonamiento en streaming, herramientas con entrada, salida y código de salida, lista de tareas, tokens, contexto y costo.
- Imágenes adjuntas y texto extraído de PDF.
- Retomar conversaciones guardadas del proyecto.
- Aprobar comandos y otras herramientas, con «permitir en esta sesión». Hoy todo pedido que no sea de edición se rechaza solo.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `gui-acp-driver`: eventos en vivo, configuración de sesión, adjuntos, historial y permisos de herramientas.
- `gui-opencode-chat`: qué controles ofrece el chat de OpenCode.

## Impact

`internal/gui/drivers/acp/`, `internal/gui/session/` (historial y modelos hoy atados a Codex), `web/src/agents/` y `web/src/screens/SesionesTerminal.tsx`. Sin dependencias nuevas. Rama `ui51-gui-opencode-paridad-UI`, PR a `main-UI`.
