# gui-machine-read Specification

## Purpose

GUI-06 incorpora datos comprobables sobre los agentes, las dependencias y los respaldos de esta máquina. El panel debe poder consultarlos sin cambiar la instalación.

## Requirements

### Requirement: Read local machine status

An authenticated GUI session SHALL read the machine overview for catalog agents, relevant dependency programs and existing engine backup slots.

#### Scenario: Read detected programs

- **WHEN** a user opens the machine overview
- **THEN** it SHALL show whether the program for each listed catalog agent and dependency can be resolved on PATH
- **AND** it SHALL make no claim about a login or configuration based on program detection

#### Scenario: Read existing backups

- **WHEN** a user opens the backup panel
- **THEN** it SHALL show existing backup slots with their IDs and timestamps
- **AND** it SHALL distinguish an empty store from a failed read

#### Scenario: Consult without writing or accessing credentials

- **WHEN** the server projects a machine overview
- **THEN** it SHALL use lookups and backup metadata reads without launching external programs or modifying user or project files
- **AND** it SHALL neither read agent credentials nor expose paths or backup contents

#### Scenario: Reject an unauthorized request

- **WHEN** a request has no valid GUI session or uses a mutation method
- **THEN** the server SHALL deny access and SHALL NOT invoke the machine provider
