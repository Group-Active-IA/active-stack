# GUI-FALLOS-DEMO · Fallos de las fundaciones de demostración

- Referencia: reporte del 2026-12-12 sobre dos fundaciones hechas desde el panel en `main-UI` (`a0a75cbf`).
- Modo: ODD con esta ficha, confirmado el 2026-12-14.
- Rama: `ui50-fallos-reporte-UI` desde `main-UI` (`ea280990`).
- Estado: fallos 1 y 3 corregidos en el PR [#206](https://github.com/Group-Active-IA/active-stack/pull/206) a `main-UI`. Fallo 2 pendiente de reproducir.

| # | Fallo | Resultado |
|---|---|---|
| 1 | «Abrir en chat» desde Fundación falla | Corregido: el diálogo pide confirmar los hooks (o abrir sin ellos). Visto en el panel. |
| 2 | El chat no arranca con el panel abierto desde Claude Code | No se reproduce. El 2026-12-14, con sesión iniciada en la CLI y el entorno de Claude Code heredado (`CLAUDECODE`, `ANTHROPIC_BASE_URL`, `CLAUDE_AGENT_SDK_*`), el driver de Claude del panel arrancó y respondió, con y sin hooks. Sin cambios de código. |
| 3 | «6 de 7» con la fundación completa | Corregido: `memory-policy` local hecha no exige `.engram/active-stack.json`. Visto en el panel. |
| 4 | Selector de preguntas y lectura en discovery | Sin confirmar: el chat no guardó la conversación y no hay registro. |
| 5 | El modelo cambia tras el primer mensaje | No se reproduce: con Claude real, el driver informó `claude-sonnet-5-5` antes y después del primer mensaje. |
| 6 | «Calendario de Codex» en chats de Claude | Ya corregido en `main-UI`: solo aparece sin sesión a la vista (revisado en el código). |

## Verificación (2026-12-14, Windows 11)

`go vet` y `go test` de `internal/gui/...` y `cmd/active-stack`; 549 pruebas web, `typecheck` y `build`. Después del último ajuste en `FundacionProyecto.tsx` se repitieron sus 7 pruebas, `typecheck` y `build`.

## Si el fallo 2 vuelve

Anotar qué devuelve `claude auth status` en la misma consola desde la que se abre el panel: el chat exige una sesión propia de la CLI, y el login de la app de Claude no la reemplaza. Se probó el driver, no el panel completo.

## Medición

Primer intervalo de trabajo: desde 2026-12-14 10:46 (-03:00). Tokens: (TBD).
