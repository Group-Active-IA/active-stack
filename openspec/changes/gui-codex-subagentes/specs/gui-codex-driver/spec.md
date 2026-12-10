## ADDED Requirements

### Requirement: Inspector de subagentes de Codex

El chat SHALL mostrar en Agentes los intentos de delegación vinculados a su turno padre. SHALL distinguir intentos separados, presentar el estado y los resultados verificados que informe Codex, y limitar la vista de un hijo a la conversación observada y autorizada por ese padre.

#### Scenario: Seguir dos intentos de delegación

- **WHEN** Codex informa dos intentos de una misma tarea desde el chat
- **THEN** el inspector muestra dos filas con sus estados y las respuestas verificadas que correspondan

#### Scenario: Inspeccionar una conversación hija observada

- **WHEN** el App Server identifica el hilo como hijo directo del chat actual en su mismo directorio de trabajo
- **THEN** la persona puede abrir en el inspector los mensajes observados en ese intento y volver a Agentes

#### Scenario: Aislar otros hilos

- **WHEN** se recibe un evento de un hilo cuyo padre, directorio o turno no se puede confirmar
- **THEN** el chat no muestra contenido de ese hilo ni le envía acciones de escritura

#### Scenario: Interrumpir el turno que inició los subagentes

- **WHEN** el turno padre termina interrumpido o falla
- **THEN** el inspector cierra el seguimiento de las ejecuciones ligadas a ese turno que aún estaban en curso y los eventos tardíos no las reactivan


#### Scenario: Observar una nueva delegación después de detener o fallar el padre

- **WHEN** el siguiente turno padre identifica al receptor con un evento de colaboración v1 o v2 y el App Server emite el turno de ese hijo antes o después del vínculo
- **THEN** el inspector muestra la nueva ejecución y habilita las respuestas solo al confirmar un turno hijo sin ambigüedad, el padre directo y el directorio de trabajo
