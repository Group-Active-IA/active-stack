## Context

La ficha GUI-29 introduce guardado explícito y reanudación de hilos. El esquema de Codex 0.176.0-alpha.10 incluye `thread/goal/get`, `thread/goal/set` y `thread/goal/clear`.

## Decisions

- El hilo guardado de Codex es la fuente del objetivo. La GUI conserva un estado en memoria con la última respuesta o notificación nativa. Las mutaciones tienen `origin: user` y se activan desde controles explícitos.
- Los hilos efímeros muestran por qué la función está deshabilitada. Una respuesta de método ausente o función deshabilitada se distingue de un error transitorio.
- Un objetivo activo puede iniciar un turno sin `turn/start` del cliente al crearlo, reanudarlo o reabrir el hilo. El driver reconoce el turno nativo y emite el mismo estado del chat que usa para turnos manuales. La activación requiere que el permiso elegido coincida con el aplicado en Codex y que el turno use la colaboración predeterminada. Ambos selectores vuelven a habilitarse al pausar o quitar el objetivo.
- El editor se abre desde el control del chat o desde `/goal`. Se probó el ciclo nativo con el App Server instalado y se contrastó la interacción con [los comandos de Codex](https://developers.openai.com/codex/app-server). El estado se presenta como texto junto al consumo del servidor.
- Diseño de Active Stack revisión 4. Decision: no (project policy).

## Riesgos

- Cambiar el texto del objetivo puede reiniciar sus contadores según el contrato de Codex. El editor lo informa antes de aplicar.
- Crear o reanudar un objetivo puede iniciar un turno automáticamente. El editor informa el comportamiento y el chat permite interrumpir el turno.
