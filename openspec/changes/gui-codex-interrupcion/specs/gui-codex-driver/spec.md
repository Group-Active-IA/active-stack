## ADDED Requirements

### Requirement: Interrupción de un turno de Codex

La GUI MUST interrumpir el turno activo mediante el App Server y permitir nuevos envíos en el mismo hilo. Solo un evento terminal del turno activo puede liberarlo.

#### Scenario: Continuar después de interrumpir

- **WHEN** la persona interrumpe un turno y el App Server informa que terminó interrumpido
- **THEN** el compositor permite el siguiente envío con el mismo identificador de hilo
- **AND** los seguimientos en cola se envían en su orden original

#### Scenario: Mensaje terminal de un turno anterior

- **WHEN** llega una finalización tardía del turno interrumpido mientras corre otro turno
- **THEN** el turno en curso conserva su estado

#### Scenario: Interrumpir sin turno activo

- **WHEN** se solicita interrumpir un hilo en reposo
- **THEN** la solicitud termina de forma idempotente y el hilo sigue disponible

#### Scenario: Solicitud pendiente al interrumpir

- **WHEN** se interrumpe un turno con una pregunta o aprobación pendiente
- **THEN** la solicitud anterior deja de admitir respuestas o aprobación
- **AND** cualquier cambio de archivo posterior sigue sujeto a su propia revisión
