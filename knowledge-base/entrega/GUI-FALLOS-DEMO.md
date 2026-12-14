# GUI-FALLOS-DEMO · Fallos de las fundaciones de demostración

- Referencia: reporte del 2026-12-12 sobre dos fundaciones hechas desde el panel en `main-UI` (`a0a75cbf`).
- Modo: ODD con esta ficha, confirmado el 2026-12-14.
- Rama: `ui50-fallos-reporte-UI` desde `main-UI` (`ea280990`).
- Estado: fallos 1 y 3 corregidos en el PR [#206](https://github.com/Group-Active-IA/active-stack/pull/206) a `main-UI`. Fallo 2 pendiente de reproducir.

| # | Fallo | Resultado |
|---|---|---|
| 1 | «Abrir en chat» desde Fundación falla | Corregido: el diálogo pide confirmar los hooks (o abrir sin ellos). Visto en el panel. |
| 2 | El chat no arranca con el panel abierto desde Claude Code | Sin causa confirmada. El chat ya filtra `ANTHROPIC_BASE_URL`, `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN` y `CLAUDE_CODE_*`. No se pudo reproducir: `claude auth status` da sin sesión iniciada en esta máquina, con y sin el entorno de la sesión anfitriona. |
| 3 | «6 de 7» con la fundación completa | Corregido: `memory-policy` local hecha no exige `.engram/active-stack.json`. Visto en el panel. |
| 4 | Selector de preguntas y lectura en discovery | Sin confirmar: el chat no guardó la conversación y no hay registro. |
| 5 | El modelo cambia tras el primer mensaje | Cubierto por GUI-28 según su ficha; no se volvió a probar con Claude real. |
| 6 | «Calendario de Codex» en chats de Claude | Ya corregido en `main-UI`: solo aparece sin sesión a la vista (revisado en el código). |

## Verificación (2026-12-14, Windows 11)

`go vet` y `go test` de `internal/gui/...` y `cmd/active-stack`; 549 pruebas web, `typecheck` y `build`. Después del último ajuste en `FundacionProyecto.tsx` se repitieron sus 7 pruebas, `typecheck` y `build`.

## Para retomar el fallo 2

1. Iniciar sesión en la CLI (`claude auth login`).
2. Levantar el panel desde una sesión de Claude Code y abrir un chat de Claude.
3. Si falla, quitar de a una las variables `CLAUDE_AGENT_SDK_*`, `CLAUDE_EFFORT`, `CLAUDE_PID` y `CLAUDE_PREVIEW_CLASSIFIER_FLOOR`, que hoy pasan al proceso del chat.

## Medición

Primer intervalo de trabajo: desde 2026-12-14 10:46 (-03:00). Tokens: (TBD).
