## 1. Driver and API

- [x] 1.1 Verify installed protocol and discover the available collaboration presets.
- [x] 1.2 Apply native mode and bounded plan state to the active turn. Verify permissions are preserved and writes are refused in Plan.
- [x] 1.3 Wire explicit mode change and rejection through the authenticated chat API.

## 2. Composer and verification

- [x] 2.1 Show mode and progress, route `/plan`, and preserve the existing question card.
- [x] 2.2 Verify changes with focused Go and web tests and strict OpenSpec validation.

## Verificación

- Go con detector de carreras en los paquetes de Codex, sesiones y servidor. Las pruebas de protocolo cubren Plan nativo, restauración de permisos, rechazo, cancelación, notificaciones de otro turno y disponibilidad degradada.
- Prueba en vivo `ACTIVE_STACK_TEST_CODEX_LIVE=1 go test ./internal/gui/drivers/codex -run '^TestLiveCodexPlanning$' -count=1 -v`. Codex App Server 0.176.0-alpha.10 envió una pregunta estructurada y una propuesta nativa de 1058 bytes tras recibir la respuesta.
- Prueba de interacción del compositor `npm --prefix web test -- src/agents/ChatAgente.plan.test.tsx`. Verifica el comando local, la propuesta visible y el paso explícito a implementación.
- Validación estricta `openspec validate gui-codex-modo-plan --strict`.
