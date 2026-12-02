# gui-machine-maintenance Specification

## Purpose

GUI-11 gives the person an independent verification report and a controlled path to update the panel from an official release. Updating a running Windows binary requires releasing the old listener and recovering when the new panel cannot start.

## Requirements

### Requirement: Verify the configured machine with a JSON report

The authenticated GUI SHALL return a versioned JSON report of locally verifiable installed harnesses without editing configuration or launching an agent process for a check.

#### Scenario: Display a verification result

- **WHEN** the person requests verification
- **THEN** the GUI SHALL run the local-read checks of the verification engine for the recorded selection
- **AND** it SHALL display the durable check IDs and outcomes without divulging file contents or paths

### Requirement: Apply only a reviewed official update

The GUI SHALL verify the published SHA-256 and back up the active executable before applying the explicitly selected official release.

#### Scenario: The latest release changed after preview

- **WHEN** confirmation refers to an expired preview or the official release tag differs from the preview
- **THEN** the GUI SHALL reject the operation without replacing the executable

#### Scenario: A replacement is ready to serve the panel

- **WHEN** application succeeds
- **THEN** the command SHALL stop its old listener before starting the replacement on the same port
- **AND** the command SHALL wait for the replacement to serve the GUI before exiting

#### Scenario: The replacement fails to start

- **WHEN** the replacement exits early or cannot serve the GUI on the original port
- **THEN** the command SHALL stop and reap the unsuccessful process if needed
- **AND** it SHALL restore the previous executable and attempt to reopen its panel
