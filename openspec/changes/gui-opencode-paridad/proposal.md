# Proposal

## Why

En el chat del panel, OpenCode solo manda texto, muestra la respuesta al terminar el turno y aprueba ediciones. Claude y Codex ya tienen modelo elegible, actividad en vivo, adjuntos y conversaciones retomables. OpenCode 1.18.32 informa por ACP los datos necesarios y el driver hoy los descarta.

**Depende de `gui-opencode-permisos` (PR 212)**, que corrige las fallas de permisos presentes en `main-UI` y define el perfil con el que arranca el chat. Este change parte de ese perfil y se implementa y archiva después.

## What Changes

- Selector de modelo y menú «/» con los comandos y skills que se puedan verificar.
- Texto y razonamiento en streaming, herramientas con entrada, salida y código de salida, lista de tareas, tokens, contexto y costo.
- Imágenes adjuntas y texto extraído de PDF.
- Retomar conversaciones guardadas del proyecto, sin salir del perfil.
- En «pedir permiso», suma al perfil comandos (no en Windows), accesos web y skills, siempre con aprobación; «en esta sesión» lo recuerda el panel para el comando exacto.

No hay selector de agente: el chat usa siempre el agente del panel.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `gui-acp-driver`: eventos en vivo, configuración de sesión, adjuntos, historial y ampliación del perfil.
- `gui-opencode-chat`: qué controles ofrece el chat de OpenCode y qué dice que no hace.

## Impact

`internal/gui/drivers/acp/`, `internal/gui/session/` (historial y modelos hoy atados a Codex), `web/src/agents/` y `web/src/screens/SesionesTerminal.tsx`. Sin dependencias nuevas. Rama `ui51-gui-opencode-paridad-UI`, PR a `main-UI`. Permisos y ejecución de comandos son dominio crítico: sin código hasta que se apruebe el diseño.
