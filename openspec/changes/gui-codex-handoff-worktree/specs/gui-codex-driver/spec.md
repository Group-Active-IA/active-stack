## ADDED Requirements

### Requirement: Trasladar un hilo guardado entre carpetas del mismo proyecto

La GUI MUST limitar el destino del handoff al checkout registrado o a un worktree administrado del mismo repositorio. Debe mostrar la carpeta efectiva y los cambios locales seleccionados antes de autorizar un traslado.

#### Scenario: Traslado válido

- **WHEN** la persona confirma la vista previa y el árbol de origen y destino sigue correspondiendo a la revisión presentada
- **THEN** el hilo se reabre con el mismo ID, en el destino comprobado, y conserva el contexto de sus turnos anteriores

#### Scenario: Archivos en conflicto o cancelación

- **WHEN** el destino cambió, hay conflictos o la persona cancela
- **THEN** el sistema conserva el origen y explica qué impidió completar el traslado

#### Scenario: Destino ajeno al proyecto

- **WHEN** el destino no figura entre las carpetas autorizadas del proyecto
- **THEN** el sistema rechaza la solicitud antes de copiar archivos o reabrir el hilo
