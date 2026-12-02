# gui-project-registry Specification

## Purpose

The panel needs a stable project registry before project summaries, documents, and sessions can address an enrolled folder.

## Requirements

### Requirement: Register an existing project without modifying it

The GUI SHALL register an existing folder by its stable identifier without writing inside it.

#### Scenario: Open an existing folder

- **WHEN** the user registers a selected folder
- **THEN** the registry under `~/.active-stack/gui/` is updated and the contents of the selected folder are unchanged

### Requirement: Confine project reads

Project readers SHALL resolve contents through a registered project root and reject reads outside that root.

#### Scenario: Read a project document

- **WHEN** a project reader requests a regular file through a registered project ID
- **THEN** the request succeeds only if that file resolves inside the registered folder

### Requirement: Confirm creation and cloning

The panel SHALL require confirmation before creating or cloning a project and SHALL preserve any preexisting destination.

#### Scenario: Clone fails

- **WHEN** Git fails while cloning into a newly reserved destination
- **THEN** the operation reports the failure and removes its incomplete destination
