# gui-foundation Specification

## Purpose

The panel needs to show project foundation decisions and let a person ask their agent for a supported phase.

## Requirements

### Requirement: Show recorded foundation phases

The panel SHALL project available project foundation state without writing it and SHALL include the supported catalog phases.

#### Scenario: Team and memory phases are present

- **WHEN** a supported project state contains team-mode and memory-policy phase records
- **THEN** their statuses appear as recorded in the project

### Requirement: Preview and request a supported phase

The panel SHALL build the phase request from the pinned catalog and the selected compatible client, showing the request before handing it to a terminal.

#### Scenario: Confirm a phase request

- **WHEN** the user confirms a supported phase for a terminal-compatible client
- **THEN** the built-in client is started in the registered project with the documented initial request syntax

#### Scenario: Phase lacks a standalone entrypoint

- **WHEN** the phase catalog declares no standalone action
- **THEN** the panel shows the phase but offers no standalone launch
