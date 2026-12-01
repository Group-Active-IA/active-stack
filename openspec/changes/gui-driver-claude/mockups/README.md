# Comparación con GUI-20 aprobada

Chromium comprobó el panel de [Conversación y sesión](approved/index.html) con una CLI de prueba, el servidor local real, HOME temporal y dos factores de acceso.

| Estado | Capturas |
| --- | --- |
| Conversación | [390 × 844](verify/mobile-chat.png), [1440 × 900](verify/desktop-chat.png) |
| Driver caído | [1440 × 900](verify/desktop-fallback.png) |

- Menor, ambos tamaños. El panel usa el menú y el selector de idioma de la GUI real. El panel de sesión presenta el estado de herramientas y el destino de los mensajes. La maqueta mostraba un estado de suscripción de ejemplo. El producto no deduce el estado de suscripción de un proceso en ejecución.
- En ambos tamaños, el compositor y la conversación quedaron dentro del ancho disponible. El browser recibió 200 al iniciar el chat y 204 al enviar. Al simular una salida fallida, el botón Abrir en terminal llevó al formulario visible. La confirmación abrió el proceso PTY de prueba en la carpeta del proyecto, con salida visible.
- No hubo excepciones JavaScript ni fallos de red en chat. Durante el arranque se canceló una petición meta y faltó el favicon. Al abrir terminal, Chromium registró el bloqueo heredado de estilos dinámicos de xterm por CSP.
- La edición dirigida se verificó con fixtures, incluidos eventos repetidos, rechazo, expiración y escritura posterior a la autorización dada. Permanece deshabilitada en producción mientras esté pendiente la prueba 1 con suscripción real.
