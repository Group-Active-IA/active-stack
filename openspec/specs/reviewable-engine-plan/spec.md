# reviewable-engine-plan Specification

## Purpose

GUI-08 necesita mostrar los pasos del motor antes de tocar la configuración. La confirmación debe ejecutar el plan que se mostró para que un nuevo cálculo no cambie el alcance aprobado.

## Requirements

### Requirement: Read-only structured preview

The engine SHALL expose the identities and stages of the ordered installation and uninstallation steps and the known local destinations without running a step while generating the preview.

#### Scenario: Cancel without writes

- **WHEN** a caller prepares an operation and cancels before applying it
- **THEN** the orchestrator SHALL run neither preparation nor apply steps
- **AND** a later attempt to apply that operation SHALL be rejected

### Requirement: Apply the reviewed plan once

The engine SHALL carry the prepared executable steps into confirmation and SHALL execute those steps in the order captured by the preview. The caller SHALL receive a detached preview.

#### Scenario: Approve an existing preview

- **WHEN** a caller confirms a prepared operation
- **THEN** the engine SHALL run the regular preflight and, if it passes, execute the captured plan with the regular rollback policy
- **AND** the engine SHALL reject a second apply for the same operation

#### Scenario: Reject drift in the captured step identities

- **WHEN** a captured step no longer has its original identity at execution time
- **THEN** the engine SHALL reject the operation before executing any preparation or apply step

#### Scenario: Reject changed destinations

- **WHEN** a known local destination is created, replaced or edited so its observed metadata changes after preview
- **THEN** the engine SHALL reject the operation before executing any preparation or apply step
