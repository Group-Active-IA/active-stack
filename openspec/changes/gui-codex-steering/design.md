## Context

El compositor conserva una cola de seguimientos y obtiene el estado del turno mediante el sondeo del chat.

## Decisions

- Exponer el ID autorizado del turno activo en la respuesta del sondeo y reenviarlo desde la acción Redirigir. El driver exige el mismo ID en la solicitud nativa `turn/steer`.
- Conservar borrador y adjuntos hasta confirmar la redirección. Los errores tienen una salida visible. La cola sigue un recorrido explícito.
- Usar las mismas entradas de texto y adjuntos que el inicio de turno. Los permisos y el modo vigentes se heredan del turno que recibe el mensaje.
- Decision: no (project policy). Se aplica el sistema de diseño vigente.
