# Proposal

## Why

El chat de OpenCode ofrece «Pedir permiso para editar» y «Solo leer», pero con la configuración por defecto OpenCode edita y ejecuta comandos sin consultar. Además, un pedido de un subagente deja el turno colgado y crear un archivo nuevo se rechaza. Son fallas presentes en `main-UI`, en un dominio crítico.

## What Changes

- El panel arranca `opencode acp` con un agente propio que niega todo salvo leer, listar, anotar tareas y editar con aprobación, sin escribir archivos de la persona.
- **BREAKING:** el chat de OpenCode deja de ejecutar comandos, subagentes, herramientas MCP, skills y accesos web. Para eso queda la terminal.
- Las reglas `deny` de la persona y del proyecto se conservan en ese agente.
- Si el perfil no se puede aplicar o comprobar, el chat no arranca y se ofrece la terminal.
- Crear un archivo nuevo muestra su diff y se puede aprobar.
- La pantalla dice qué no hace el chat de OpenCode y deja de mostrar «permisos amplios».

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `gui-acp-driver`: perfil de permisos al arrancar y creación de archivos.
- `gui-opencode-chat`: qué se le informa a la persona y cuándo se ofrece el chat.

## Impact

`internal/gui/drivers/acp/`, `internal/gui/drivers/driver.go` (una capacidad), `web/src/screens/SesionesTerminal.tsx`, `web/src/i18n/`. Sin dependencias nuevas. Gobierno **crítico**: sin código hasta aprobar este change. Rama `ui54-gui-opencode-permisos-UI`, PR a `main-UI`. La PR 208 parte de este perfil.
