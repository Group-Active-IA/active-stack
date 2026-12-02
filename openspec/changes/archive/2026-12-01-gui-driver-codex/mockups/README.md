# Verificación visual de GUI-22

[Mockup aprobado](approved/index.html) y producto con Codex real, autenticación ChatGPT confirmada por la CLI, proyecto descartable y los dos factores del panel.

| Estado | Móvil 390 × 844 | Escritorio 1440 × 900 |
| --- | --- | --- |
| Solicitud de creación para aprobar | [Captura](verify/mobile-approval.png) | [Captura](verify/desktop-approval.png) |
| Solicitud de creación para rechazar | [Captura](verify/mobile-deny.png) | [Captura](verify/desktop-deny.png) |
| Conversación tras decisiones | | [Captura](verify/desktop-conversation.png) |

- Menor, ambos tamaños. La pantalla usa el menú y selector de idioma instalados. El panel común muestra mensajes, compositor, sesión de ChatGPT y Abrir en terminal como la maqueta. Agrega avisos sobre el envío de mensajes y el resultado de la autorización. El pedido de permiso conserva el panel de GUI-21. No hubo desbordamiento horizontal.
- Chromium confirmó respuestas HTTP 200 para iniciar el chat y 204 para enviar mensajes y resolver permisos. Se observó un 404 de favicon y una petición de meta cancelada al navegar al iniciar el panel. No surgieron excepciones JavaScript.

## Prueba 2

Versión comprobada el 2026-12-01, `codex-cli 0.171.0-alpha.13.2` en macOS. Se ejecutó la CLI oficial con suscripción ChatGPT, sin variables API, y el producto en un HOME temporal. Las dos rutas se probaron por driver directamente y por interfaz real.

| Medio | Aprobación | Resultado en el proyecto descartable |
| --- | --- | --- |
| Driver real | Aprobar `gui22-approve.txt` | Respuesta de Codex y contenido exacto `MARCADOR_GUI22_APROBADO\n` |
| Driver real | Rechazar `gui22-reject.txt` | Respuesta de Codex y archivo ausente |
| Panel real | Aprobar `gui22-panel-approved.txt` | Respuesta de Codex y contenido exacto `MARCADOR_GUI22_BROWSER_APROBADO\n` |
| Panel real | Rechazar `gui22-panel-denied.txt` | Respuesta de Codex y archivo ausente |

Repetición directa en un equipo con la versión indicada y sesión de ChatGPT disponible.

```sh
ACTIVE_STACK_TEST_CODEX_LIVE=1 go test -count=1 -v -run '^TestLiveCodex$' ./internal/gui/drivers/codex
```

También se observó sin aplicar el formato real de una edición de un hunk. Las pruebas de Go confirman correlación, normalización de ese formato y rechazo de preimagen incorrecta, duplicada o en una ruta fuera del alcance.
