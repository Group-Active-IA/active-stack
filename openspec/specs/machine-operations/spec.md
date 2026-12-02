# machine-operations Specification

## Purpose

GUI-10 permite administrar la configuración de esta máquina a través de una vista previa confirmable. Antes de exponer esas mutaciones se incorporan las defensas M2 y M3 identificadas en GUI-02.

## Requirements

### Requirement: Two session factors for local API access

The GUI SHALL require a valid session cookie and an independent API token after the initial code exchange. The token SHALL only be sent to the browser upon successful exchange and retained in same-origin tab storage.

#### Scenario: Only one session factor supplied

- **WHEN** an API request provides a valid cookie without its matching token, or a token without its matching cookie
- **THEN** the server SHALL deny the request before dispatching the operation

#### Scenario: Used code is received again

- **WHEN** the server receives the spent code for an active authenticated session
- **THEN** it SHALL revoke the cookie and the API token and deny the exchange
- **AND** it SHALL alert the user in the terminal without disclosing either factor

### Requirement: Review before changing the machine

The GUI SHALL present the engine's planned operations and known local targets and require explicit confirmation before applying a machine change.

#### Scenario: Cancel or expire a preview

- **WHEN** a user cancels or allows a preview to expire
- **THEN** the GUI SHALL discard the preview without performing a write

#### Scenario: Confirm a reviewed action

- **WHEN** a user confirms a current preview
- **THEN** the GUI SHALL execute the captured operation once
- **AND** the engine SHALL create a backup before modifying the configuration

#### Scenario: Recover after application fails

- **WHEN** the engine fails during application after a configuration step has run
- **THEN** the engine SHALL invoke its rollback policy
- **AND** the GUI SHALL describe whether rollback succeeded

#### Scenario: Persist a successful installation

- **WHEN** an installation succeeds after a preview and confirmation
- **THEN** the GUI SHALL use the same installation receipt writer as the TUI
