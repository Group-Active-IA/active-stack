## ADDED Requirements

### Requirement: Gestionar un objetivo nativo en un hilo de Codex guardado

La GUI SHALL abrir el editor con `/goal` y permitir crear, editar, pausar, reanudar y quitar el objetivo con acciones explícitas. La GUI SHALL mostrar el estado, los tokens y el tiempo reportados por Codex, incluido el límite cuando esté presente.

#### Scenario: Crear o editar

- **WHEN** la persona confirma el texto y un presupuesto opcional
- **THEN** Codex recibe la acción para el hilo activo
- **AND** la GUI refleja el objetivo y el progreso que devuelve el App Server.

#### Scenario: Objetivo tras reabrir el hilo

- **WHEN** la persona reanuda el mismo hilo guardado
- **THEN** la GUI muestra el objetivo existente con sus contadores.

#### Scenario: Límite alcanzado y acciones de ciclo de vida

- **WHEN** Codex notifica que alcanzó el presupuesto o que el objetivo cambió de estado
- **THEN** la GUI presenta el nuevo estado y los contadores
- **AND** la persona puede editar, pausar, reanudar o quitar el objetivo según su estado.

#### Scenario: Hilo efímero o función no disponible

- **WHEN** la persona abre el control en un hilo efímero o con una versión de Codex sin soporte
- **THEN** la GUI explica la condición y no solicita una mutación.

#### Scenario: Turno iniciado por el objetivo

- **WHEN** la activación o continuación de un objetivo inicia un turno nativo
- **THEN** la GUI asocia ese turno al hilo activo para mostrar el progreso e interrumpirlo
- **AND** mantiene el perfil de permisos ya aplicado en Codex.
