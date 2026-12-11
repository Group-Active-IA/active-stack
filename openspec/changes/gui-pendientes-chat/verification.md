# Verificación de gui-pendientes-chat

Base: `main-UI` `8904bc2`, Claude Code 2.1.319, Windows 11. Las pruebas sin tokens usan Claude Code con la API desconectada (`ANTHROPIC_BASE_URL` a un puerto cerrado): lo que Claude Code rechaza localmente aparece como error antes del primer `api_retry`.

## Antes de implementar

- **Bloque PDF por stream-json:** un PDF de 120 páginas y otro de 25 MB enviados como bloque `document` pasaron a la API sin rechazo local. El aviso «PDF too large (max 100 pages, 20MB)» de Claude Code corresponde a la lectura de archivos de la carpeta.
- **Documento de texto plano:** un bloque `document` con `source.type: "text"` de 400 KB pasó a la API sin rechazo local. La API lo documenta en [Citations](https://platform.claude.com/docs/en/build-with-claude/citations).
- **Tamaño de pedido:** la Messages API de primera parte admite 128 MB; 32 MB aplica a Sessions, Agents y plataformas de terceros ([Request size limits](https://platform.claude.com/docs/en/api/overview)).
- **Costo de un PDF:** el PDF de 45 páginas y 5,7 MB de V31 consumió 122.955 tokens en un turno del chat (Haiku 4.5) y 91.429 tokens solo para el PDF en Claude Code normal.
- **Historial:** la línea del mensaje con ese PDF ocupa 8 MB en el historial de Claude; el panel descarta líneas de más de 4 MiB.
- **Modelo y esfuerzo:** el evento `init` informa el modelo efectivo; `initialize` informa `supportsEffort` y `supportedEffortLevels` (Haiku 4.5 sin niveles); ningún evento informa el esfuerzo por defecto.
- **Modelo al retomar (2.2):** `--resume` sin `--model` arrancó con `claude-haiku-4-5-20251001`, el modelo usado en esa conversación. Claude Code ya lo recupera; el panel solo debe mostrarlo (desde `init`).
- **Volver a «Predeterminado» (3.3):** con Sonnet 5.5 y la configuración en `medium`, `apply_flag_settings` con `effortLevel: null` respondió `success` y el pedido siguiente salió con `effort: medium`; solo `low` salió con `low`; sin tocar, `medium`.
- **Compactar (4.3):** `/compact` enviado como mensaje por stream-json se trata como comando: emite `system/status` con `compacting` y `compact_result`, sin llamar a la API cuando no hay mensajes («Not enough messages to compact»). `compact` figura en `slash_commands` de `init`.
- **Resultado de un turno fallido (4.1):** con la API simulada, ante cualquier error Claude Code emite un `assistant` sintético (`model: "<synthetic>"`, `is_api_error_message: true`) con el mismo texto que `result.result`, y después `result` con `subtype: "success"`, `is_error: true`, `api_error_status`, `terminal_reason` y, a veces, `api_error`. Contexto excedido: `terminal_reason: "prompt_too_long"`. PDF rechazado: `api_error: "pdf_too_large"`. Tope del plan: 429 con `api_error: "usage_limit_reached"`, precedido por `rate_limit_event` con `resetsAt`. Saturación: 529. Los reintentos llegan como `system/api_retry` y pueden durar minutos.

## Después de implementar

- **Topes de PDF (1.2 y 1.3):** pruebas Go (`./internal/gui/...`, 11 paquetes) y web (53 archivos, 415 pruebas) en verde; typecheck sin errores. El tope de imágenes de Codex sigue en 8 MiB y su PDF convertido a texto en 6 MiB.
- **PDF quitado por Claude Code:** si el modelo rechaza un documento, Claude Code no falla el turno: reintenta sin el documento, emite un `assistant` sintético con `api_error: "media_removed"` y termina con éxito. El PDF llega entero al pedido (6, 12 y 25 MB, SHA-256 igual al original, con un servidor local de prueba).
- **Esfuerzo por defecto:** con Claude Code 2.1.319, `modelSettings[<modelo>].effortLevel` se aplica (por id o alias; `max` se ignora). El `effortLevel` de primer nivel se aplica a `claude-opus-4-8` y no a los modelos 5.x (Opus, Sonnet y Haiku 5.5 enviaron `medium`); `init` informa `per_turn_effort_active: true` en 5.x. `set_model` con `default` responde con el modelo resuelto.
- **Retomar:** líneas del historial de 10 y 40 MB se leen sin acumular el contenido del adjunto (pruebas Go).
- **Selector y aviso de PDF en vivo (sin enviar mensajes):** el selector muestra «Predeterminado (Sonnet 5.5)» con la configuración real; el PDF de 25 MB muestra «80 páginas · unos 160.000 tokens». Las capturas a 1440 y 390 px mostraron recortes en los botones del selector, «Enviar» en dos líneas y el aviso del PDF cortado: en corrección.
- **Destino de los adjuntos:** el chat de Claude arranca solo tras confirmar un inicio de sesión de claude.ai con Anthropic como proveedor (`auth status`: `claude.ai`, `firstParty`); el aviso de adjuntos ahora dice «Anthropic» en vez de «No informado por el agente». Verificado en el panel sin enviar mensajes.
