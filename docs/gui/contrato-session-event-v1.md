# Contrato `SessionEvent v1`

Qué recibe la interfaz del agente, sin importar cuál sea (Claude, Codex, OpenCode, Antigravity).
Cadena: protocolo nativo → driver → `drivers.Event` → manager (sesión, secuencia, hora) → API con cursor → React.
Código: `internal/gui/drivers/driver.go`.

## Reglas

1. **Solo se agrega.** Un campo o tipo nuevo no rompe a quien ya lee. Quitar o cambiar el sentido exige `v2`.
2. **El lector ignora lo que no conoce.** Un tipo desconocido se muestra como paso genérico, nunca rompe la pantalla.
3. **Una línea mala no mata la sesión.** El driver la descarta y emite `protocol.warning`.
4. **Todo campo es opcional salvo `type`.** Si un agente no da un dato, el campo falta; la interfaz muestra «no informado» con motivo.
5. **`protocol.warning` no lleva contenido** del agente, solo un código.

## Tipos de evento (v1)

| Tipo | Campos | Cuándo |
|---|---|---|
| `user.message` | `text` | El usuario envía un mensaje |
| `turn.started` / `turn.completed` / `turn.failed` / `turn.cancelled` | — | Ciclo del turno |
| `assistant.completed` | `text` (tope 32 KiB) | Respuesta del agente |
| `approval.requested` | `approval` | El agente pide editar o crear un archivo |
| `approval.decision` / `approval.resolved` | `requestId`, `decision`, `reason` | Se resolvió el pedido |
| `usage.reported` | `usage` | Tokens (Claude y Codex) |
| `tool.used` | `text` = nombre de la herramienta, `reason` = archivo (≤512) | El agente usó una herramienta; sin su contenido (solo Claude por ahora) |
| `thinking` | — | El agente estuvo razonando; sin contenido (solo Claude por ahora) |
| `protocol.warning` | `text` = `invalid_json` \| `missing_type` \| `line_too_large` | Línea del agente que no se pudo usar |

## Pendiente en las próximas fichas

`plan`, resultado de herramientas, estado de actividad (`working`/`blocked`/`idle`), `unknown` con tipo y tamaño.
Cada uno se agrega con grabaciones reales por agente y versión.
