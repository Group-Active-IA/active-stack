# OpenCode: qué permisos ofrece de verdad

Fecha: 2026-12-07. Versión probada: OpenCode 1.18.32.

## Lo verificado
- `opencode run --auto` aprueba todo lo que no esté explícitamente denegado. Es una opción de `run`, **no** del servidor ACP (`opencode acp`), que es el que usa la interfaz. No sirve para un selector de modos en el chat.
- OpenCode no tiene «modos de permisos» como Claude o Codex: tiene **agentes** propios (`opencode agent list` muestra `build` como primario) y reglas por permiso (`allow`/`ask`/`deny`) con patrones. Por defecto, `build` permite todo y pregunta solo por `doom_loop` y `external_directory`.
- El servidor ACP responde `initialize` y declara `loadSession`, `fork`, `list`, `resume` y `close`, y soporta MCP por http y sse.

## Lo que no se pudo verificar
- Si `session/new` devuelve una lista de modos (`modes`) que se pueda cambiar con `session/set_mode`: la prueba no recibió respuesta en el tiempo dado. Sin eso no se muestra ningún selector de modos para OpenCode.

## Decisión provisional
- OpenCode conserva los dos niveles del manager: «Pedir permiso para editar» y «Solo leer». No se inventan modos que el agente no informa.
- Próximo paso para quien siga: repetir la prueba de `session/new` con más tiempo y con el modelo configurado; si aparecen `modes`, exponerlos igual que Claude (los nombra el propio agente).
