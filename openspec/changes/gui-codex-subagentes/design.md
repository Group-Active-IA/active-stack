## Context

La referencia funcional es el inspector Agentes de Active Stack con Claude Code y la delegación de la auditoría A14 de Codex Desktop. App Server 0.176.0-alpha.10 usa `collabAgentToolCall` en colaboración v1 y `subAgentActivity` en v2. Los eventos del turno hijo pueden llegar antes del elemento de colaboración del turno padre. Los hilos efímeros admiten la lectura de metadatos, pero el App Server local rechaza sus consultas de historial.

## Decisions

- Correlacionar las llamadas de colaboración con el turno padre y sus identificadores nativos. Confirmar el identificador del hilo hijo, el padre directo y el directorio exacto con `thread/read`. Mostrar la ruta de tarea y el nombre nativos confirmados por esos metadatos. Una invocación sin metadatos muestra el número de ejecución y el estado normalizado. Los prompts, salidas de herramientas y errores crudos quedan fuera del frame.
- Presentar las respuestas observadas y los estados normalizados, incluidos los fallos, con límites en la memoria de la sesión. La vista hija se abre en el inspector y se cierra con «Volver a Agentes». No se agregan rutas HTTP, historial persistido, archivos locales, acceso a otros hilos ni controles de escritura. El navegador no proporciona identificadores para lecturas de App Server.
- Tras interrumpir o fallar el padre, marcar como «Seguimiento cerrado» las ejecuciones abiertas de ese turno y descartar sus eventos tardíos. El estado describe el seguimiento local. Al completar normalmente, seguir observando los hijos ya vinculados. Después de una interrupción o fallo, el inspector vincula un turno hijo al siguiente padre mediante un evento de colaboración de ese padre que identifica al receptor. Si el inicio del hijo llega primero, conservar temporalmente sus eventos en ese turno padre y verificar los metadatos solo cuando se confirme un único candidato.

## UI Mockups

Decision: no (project policy)

```mermaid
flowchart LR
  P["Turno del chat padre"] --> C["Notificación de turno hijo"]
  C --> B["Vincular al receptor del padre después de una interrupción o fallo"]
  B -->|"Vínculo faltante o ambiguo"| D
  B --> V["Confirmar padre y directorio en App Server"]
  V -->|"Coinciden"| I["Inspector Agentes y respuestas observadas"]
  V -->|"No coinciden"| D["Descartar contenido del hijo"]
  P -->|"Interrupción o fallo"| F["Cerrar el seguimiento de las ejecuciones pendientes"]
```
