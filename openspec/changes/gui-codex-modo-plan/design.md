## Context

App Server expone `collaborationMode/list`, `turn/start.collaborationMode`, `turn/plan/updated` y los ítems de plan. La versión 0.176.0-alpha.10 devuelve `plan` y `default` al descubrir capacidades. [Documentación del App Server](https://learn.chatgpt.com/docs/app-server)

## Decisions

- Activar Plan desde el compositor o con `/plan` sin argumentos. La operación ajusta el próximo turno y no envía un mensaje al modelo.
- Aplicar los modos nativos de colaboración con el modelo y esfuerzo efectivos. Plan usa el límite de solo lectura y el driver rechaza cualquier solicitud de aprobación de escritura durante ese turno. La transición explícita a modo normal vuelve a usar el perfil de permisos elegido.
- La proyección del plan se mantiene en la sesión y se vincula al turno activo. Los pasos, la propuesta y su estado se leen en el sondeo del chat. Las preguntas se resuelven con la tarjeta y política de seguridad existentes.
- Descartar la propuesta conserva el modo Plan. Pasar a implementación cambia el modo del siguiente mensaje y no inicia un turno automáticamente.
- Decision: no (project policy).

## Risks / Trade-offs

- Si el servidor no anuncia ambos modos, el chat regular sigue disponible y el control indica que Plan no está disponible.
- La propuesta se conserva en memoria con límites de tamaño. Su recuperación a través de un reinicio no forma parte de este cambio.
