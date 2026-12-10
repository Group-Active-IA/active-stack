## ADDED Requirements

### Requirement: Mostrar el resultado de un comando nativo de Codex

El chat MUST correlacionar los resultados de los comandos de App Server con la llamada de su turno. Debe mostrar, cuando estén disponibles, el estado final y el código de salida. Los argumentos y la salida libre quedan fuera del evento del navegador.

#### Scenario: El servidor completa una ejecución

- **WHEN** App Server informa el inicio y la finalización de un comando del turno activo
- **THEN** la tarjeta muestra el estado y el código informado para el mismo comando

#### Scenario: El comando se rechaza o no tiene salida

- **WHEN** el servidor informa una ejecución rechazada o sin texto de salida
- **THEN** la tarjeta muestra el estado terminal y el código solo si el servidor lo informó

#### Scenario: Llega un resultado de otro turno

- **WHEN** un resultado pertenece a otro hilo o a un turno que terminó
- **THEN** la GUI descarta la notificación para que no reemplace resultados del turno activo
