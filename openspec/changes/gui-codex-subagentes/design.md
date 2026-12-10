## Context

La referencia funcional es el inspector Agentes de Active Stack con Claude Code y la delegación de la auditoría A14 de Codex Desktop. App Server 0.176.0-alpha.10 emite `collabAgentToolCall` para operaciones de colaboración y también puede enviar los eventos de turno y respuestas del hijo. En la prueba sintética, colaboración v2 entregó la invocación de espera al padre y el turno del hijo sin un elemento de invocación de creación. Los hilos efímeros admiten la lectura de metadatos, pero el App Server local rechaza sus consultas de historial.

## Decisions

- Correlacionar las llamadas de colaboración con el turno padre y sus identificadores nativos. Identificar el turno hijo por los metadatos que el mismo App Server emite en `thread/read`, con el padre y directorio exactos. Mostrar la ruta de tarea y el nombre nativos confirmados por esos metadatos. Una invocación sin metadatos muestra el número de intento y el estado normalizado. Los prompts, salidas de herramientas y errores crudos quedan fuera del frame.
- Presentar las respuestas observadas y los estados normalizados, incluidos los fallos, con límites en la memoria de la sesión. La vista hija se abre en el inspector y se cierra con «Volver a Agentes». No se agregan rutas HTTP, historial persistido, archivos locales, acceso a otros hilos ni controles de escritura. El navegador no proporciona identificadores para lecturas de App Server.
- Tras interrumpir o fallar el padre, cerrar los intentos que seguían abiertos y desestimar sus eventos tardíos. Al completar normalmente, dejar que terminen los hijos observados que Codex siga ejecutando. Después de una interrupción o fallo se requiere un vínculo explícito del siguiente turno para distinguir un nuevo inicio de un aviso tardío. Si la versión solo envía un turno hijo sin vincularlo al nuevo turno padre, el inspector omite ese intento ambiguo.

## UI Mockups

Decision: no (project policy)

```mermaid
flowchart LR
  P["Turno del chat padre"] --> C["Notificación de turno hijo"]
  C --> V["Confirmar padre y directorio en App Server"]
  V -->|"Coinciden"| I["Inspector Agentes y respuestas observadas"]
  V -->|"No coinciden"| D["Descartar contenido del hijo"]
  P -->|"Interrupción o fallo"| F["Finalizar los intentos pendientes de ese turno"]
```
