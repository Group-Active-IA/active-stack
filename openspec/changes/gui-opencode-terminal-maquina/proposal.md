# Proposal

## Why

OpenCode aparece en el panel, pero fuera del chat casi todo lo que distingue a una sesión está hecho para Claude o Codex: no se puede elegir modelo al abrir una terminal, retomar una conversación ni saber si hay un proveedor configurado. El chat ya tiene su propuesta (`gui-opencode-paridad`, PR 208) y el comando de Fundación su arreglo (PR 209). Este change cubre lo que queda para usar el panel con OpenCode.

## Estado por área

| Área de la interfaz | Situación con OpenCode | Quién lo cubre |
|---|---|---|
| Chat: modelo, modo, «/», actividad en vivo, adjuntos, permisos, chats guardados | Falta | PR 208 |
| Fundación: comando que se envía | No se envía | PR 209; «Abrir en chat» depende además del 208 |
| Terminal: elegir modelo y agente | La lista queda vacía hasta que algo la informe | **Este change** |
| Terminal: retomar una conversación y cambiar de modelo | Solo Claude | **Este change** |
| Configuración: agente y modelo predeterminados | «Sin modelo» | **Este change** |
| Esta máquina: estado de sesión | Siempre desconocido | **Este change** |
| Inspector: lista de tareas | «No informa» | **Este change**, sobre los datos del 208 |
| Entrega ODD o SDD | OpenCode no recibe la skill | PR 210 (`main`) |
| Catálogo, arneses, documentos, resumen, worktrees, backups | No distinguen agente | Sin cambios; se prueban |

## What Changes

- Selector de modelo y de agente al abrir una terminal de OpenCode, con lo que informa la CLI instalada. El mismo catálogo alimenta las preferencias.
- Elegir una conversación guardada del proyecto y continuarla en la terminal; reanudar y cambiar el modelo de una terminal terminada cuando el panel creó su conversación.
- «Esta máquina» informa «proveedor configurado» cuando la CLI reporta credenciales y «desconocido» en cualquier otro caso, sin leer ni mostrar credenciales.
- El inspector muestra las tareas que informa el chat de OpenCode.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `gui-terminal-embebida`: modelo, agente y continuación de conversaciones de OpenCode.
- `gui-configuracion-e-intencion`: preferencias con modelos de OpenCode.
- `gui-machine-read`: estado de proveedores de OpenCode.
- `gui-opencode-chat`: tareas en el inspector.

## Impact

`internal/gui/session/`, `internal/gui/providers/`, `internal/gui/preferences/`, `web/src/screens/` y `web/src/agents/`. Sin dependencias nuevas. Rama `ui53-gui-opencode-terminal-UI`, PR a `main-UI`. **Va después del 208**: usa su driver ACP y sus tareas, y su diseño de permisos todavía tiene cambios pedidos.

## Fuera de alcance

- **Cupo de cuenta:** depende del proveedor y no hay fuente.
- **Modelos por fase:** implicaría escribir en el `opencode.json` del usuario (governance ALTO).
- **Funciones propias de Codex:** objetivos, modo plan, redirigir un turno, inspecciones, dictado, calendario y traslado entre carpetas.
- Transcripción de subagentes y lectura de conversaciones viejas en el inspector.
- Antigravity.
