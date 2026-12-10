## Context

El driver tiene un proceso App Server por chat. Antes de este cambio, `Interrupt` cancelaba ese proceso mediante el mismo mecanismo que usa el cierre de sesión.

## Decisions

- Identificar el turno incompleto desde que se reserva el envío hasta su evento terminal. Usar `turn/interrupt` con los identificadores del hilo y turno confirmados por Codex.
- Cuando la interrupción coincide con el arranque de un turno, esperar su identificador. Una notificación final de otro turno se descarta antes de modificar solicitudes o estado del compositor.
- Denegar solicitudes interactivas del turno que se cancela. Las solicitudes de un turno nuevo siguen el flujo de validación de cambios existente.
- Mantener la cola del compositor hasta observar que terminó el envío anterior. Cubrir el desfase entre la respuesta HTTP y el sondeo de la vista.
- Retirar cada seguimiento tras una respuesta de envío exitosa. Si falla, conservarlo primero y pausar hasta que la persona lo reintente o lo quite.
- Decision: no (project policy). Se usa el sistema de diseño aprobado en modo `system-only`.

## Risks / Trade-offs

- Si el App Server no concluye la interrupción dentro del plazo, la GUI muestra el fallo y permite reintentar. El cierre explícito del chat es una operación aparte.
- El flujo debe tolerar que el App Server envíe la notificación terminal antes del acuse RPC.
