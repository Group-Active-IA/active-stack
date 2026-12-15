# Proposal

## Why

En el chat del panel, OpenCode solo manda texto, muestra la respuesta al terminar el turno y aprueba ediciones. Claude y Codex ya tienen modelo y modo elegibles, actividad en vivo, adjuntos y conversaciones retomables. OpenCode 1.18.32 informa por ACP los datos necesarios y el driver hoy los descarta.

Además, hoy en `main-UI` los niveles restrictivos no protegen: con su configuración por defecto OpenCode edita y ejecuta sin consultar. Esas fallas se corrigen antes de sumar funciones.

## What Changes

- **Primero, seguridad:** en los niveles restrictivos el panel abre OpenCode con un agente propio que pregunta o niega, conservando las prohibiciones de la persona; se rechaza el shell embebido en comandos; se acepta crear archivos nuevos y los pedidos de subagentes dejan de colgar el turno.

- Selector de modelo y de agente de OpenCode (build, plan y los que informe) y menú «/» con sus comandos y skills.
- Texto y razonamiento en streaming, herramientas con entrada, salida y código de salida, lista de tareas, tokens, contexto y costo.
- Imágenes adjuntas y texto extraído de PDF.
- Retomar conversaciones guardadas del proyecto.
- Aprobar comandos y otras herramientas; «permitir en esta sesión» lo recuerda el panel para el comando exacto. Hoy todo pedido que no sea de edición se rechaza solo.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `gui-acp-driver`: eventos en vivo, configuración de sesión, adjuntos, historial y permisos de herramientas.
- `gui-opencode-chat`: qué controles ofrece el chat de OpenCode.

## Impact

`internal/gui/drivers/acp/`, `internal/gui/session/` (historial y modelos hoy atados a Codex), `web/src/agents/` y `web/src/screens/SesionesTerminal.tsx`. Sin dependencias nuevas. Permisos y ejecución de comandos son dominio crítico: sin código hasta que se apruebe el diseño. Rama `ui51-gui-opencode-paridad-UI`, PR a `main-UI`.
