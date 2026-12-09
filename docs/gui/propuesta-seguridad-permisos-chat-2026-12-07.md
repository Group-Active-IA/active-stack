# Propuesta de seguridad: cambiar los permisos desde el chat (F6) `[revisar]` ALTO

Estado: **niveles 1 y 2 aprobados por Juan Cruz (2026-12-07) e implementados. El nivel 3 NO está aprobado y no existe: el servidor rechaza cualquier valor distinto de `ask` y `read`.**

Los niveles dependen del agente: el servidor informa `permissionLevels` por chat y la interfaz muestra solo esos. Un agente que no puede mostrar diff no ofrece selector. «Solo leer» se aplica en el manager (rechaza cada pedido de edición sin mostrarlo), sin reiniciar el agente y sin perder el historial; solo vuelve el chat más estricto, nunca más permisivo que el perfil con el que arrancó.

## Qué se pide
Un selector junto al cuadro de texto, como el de Claude, con tres niveles:
1. **Pedir permiso para editar** (por defecto): hoy es el perfil mediado (Edit/Write con aprobación por diff).
2. **Solo leer**: sin herramientas de escritura.
3. **Permitir ediciones**: el agente edita sin preguntar.

## Riesgos
- El nivel 3 elimina la aprobación por diff, que es la protección actual (decisión C: se conserva).
- Cambiar de nivel hoy exige reiniciar el proceso del agente (los permisos se fijan al arrancar con `--permission-mode` y `--tools`). Cambiar «en vivo» puede perder el turno en curso.
- Claude y Codex/OpenCode manejan permisos distinto; no es seguro asumir que los tres niveles existen en todos.

## Propuesta
- Niveles 1 y 2 primero; reinicio de la sesión con confirmación visible, conservando el historial.
- Nivel 3 **no se implementa** salvo aprobación explícita; si se aprueba: confirmación escrita cada vez, solo dentro de la carpeta del proyecto, aviso permanente en el encabezado y vuelta automática al nivel 1 al cerrar la sesión.
- El nivel actual siempre visible en el selector. Se ofrece solo lo que el agente declare en `Capabilities`.

## A decidir
- ¿Se aprueban los niveles 1 y 2?
- ¿Se descarta o se aprueba el nivel 3, con esas condiciones?

## Actualización: modos propios de cada agente (decisión de Juan Cruz, 2026-12-07)
Se muestran los modos reales de cada agente, sin inventar ninguno. Fuente: `claude --help` (2.1.335), documentación de Claude Code y una prueba en vivo con el CLI instalado.

| Agente | Modos que ofrece el chat | Cómo se aplica | Estado |
|---|---|---|---|
| Claude | Manual, Planificación, Aceptar ediciones, Automático, Omitir permisos | `set_permission_mode` en vivo (verificado con el CLI real: acepta los cinco y rechaza los inexistentes) | Implementado. Cambiar a «Omitir permisos» a mano pide confirmación cada vez (ver actualización del 08/12 abajo). |
| Codex | Pedir permiso, Solo leer | Manager | Sus modos reales (`approvalPolicy`: untrusted, on-request, never; `sandbox`: read-only, workspace-write, danger-full-access) cambian el sandbox y el driver hoy fija `on-request` + `read-only`. **Pendiente**: se verifica con el Codex instalado antes de exponerlos. |
| OpenCode | Pedir permiso, Solo leer | Manager | Pendiente: su `--auto` no se expone. |

`dontAsk` existe en Claude pero no se ofrece (no estaba en la lista de Juan Cruz).
El arranque de Claude suma `--allow-dangerously-skip-permissions`: habilita la opción.

**Actualización del 08/12/2026 (decisión de la persona responsable, `[revisar]`):** el chat arranca en el `defaultMode` de la configuración de usuario o administrada. Si es «Omitir permisos», arranca así sin pedir confirmación y muestra un aviso permanente. Los archivos del proyecto solo pueden restringir. Ningún modo aprueba solo los cambios a credenciales, a la configuración de Git y de los agentes, ni a archivos que ejecutan código (`.github`, `.vscode`, `.husky`, `.githooks`, `.devcontainer`, `.agents`, `.envrc`, `.mcp.json`). En ese modo `Bash` ejecuta sin preguntar y sin límite de carpeta; solo lo frenan las reglas de bloqueo. Reemplaza lo anterior de «Manual hasta que la persona lo cambie». Change: `openspec/changes/gui-permisos-chat-perfil`.
