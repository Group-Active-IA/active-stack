## ADDED Requirements

### Requirement: Aviso de chats que no se están mirando
El panel SHALL marcar como sin leer, y avisar con sonido si está activado, el chat que termina un turno o queda esperando una decisión sin estar en pantalla.

#### Scenario: Termina otro chat
- **WHEN** un chat que no está en pantalla termina su turno
- **THEN** su pestaña muestra «Sin leer» y suena la campana

#### Scenario: Chat a la vista
- **WHEN** termina el chat que la persona está mirando
- **THEN** no hay aviso
