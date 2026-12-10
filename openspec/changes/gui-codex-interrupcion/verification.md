# Verificación de GUI-28

## Recorrido en Active Stack

2026-12-10, macOS ARM64, Go 1.27.5, Node 26.15.0, Chrome con Playwright y Codex CLI 0.176.0-alpha.10 autenticado. Proyecto y perfil del panel descartables, modelo GPT-6.2 Sol con esfuerzo Medio y el perfil Solo lectura.

1. Se abrió un chat y se pidió crear un archivo sintético. La GUI mostró el diff con una aprobación pendiente.
2. Se encolaron dos seguimientos y se interrumpió el turno. La aprobación desapareció tras el cierre del turno y el archivo no se creó.
3. Los dos seguimientos completaron en el orden ingresado y con el mismo identificador de chat. Se observó `approval.decision`, `turn.cancelled` y luego dos pares `turn.started` / `turn.completed`.
4. En una segunda prueba se simuló un HTTP 503 para el primer seguimiento. Los dos mensajes quedaron en cola con el borrador intacto. Al pulsar «Reintentar envío», se completó primero ese seguimiento y después el siguiente.
5. Una interrupción en reposo devolvió HTTP 204 y el chat siguió disponible.

Se inspeccionó el estado posterior a la interrupción y el reintento a 1440×900 y 390×844. La consola y las solicitudes no reportaron errores inesperados. Se cerró el servidor de prueba. El descarte de una pregunta estructurada y la finalización tardía se verificaron con fixtures del App Server. La comparación manual con la interfaz de Codex Desktop sigue pendiente.

## Comprobaciones automatizadas

- Pasaron las pruebas del driver y del gestor con `-race`, las suites `internal/gui/...` e `internal/app/...` y `go vet ./...`.
- Pasaron 373 pruebas web, typecheck y build. Vite mantuvo el aviso de tamaño del bundle.
- Fallos reproducidos también desde un export Git de `origin/main-UI` en `ec7c0d5`: `TestDownloadBinary_APIError` en la suite global local y `TestFrontendEmbebido` al activar `ACTIVE_STACK_REQUIRE_WEB=1` por el literal `data:image/` en el bundle. La suite global completa volvió a ejecutarse omitiendo únicamente `TestDownloadBinary_APIError` y pasó.
- Pasó `openspec validate gui-codex-interrupcion --strict`.

## Entrega

- La ficha todavía carece de vínculo a ClickUp en el registro local.
- La sesión de implementación comenzó a las 19:08:09 UTC. La revisión humana, el merge y la evidencia validada de uso se registran en el cierre.
