# phase-model-preferences Specification

## Purpose

TBD - created by archiving change motor-modelos-por-fase. Update Purpose after archive.

## Requirements

### Requirement: Preserve model choices during reinstalls

The installer SHALL apply durable, validated per-phase choices to the supported Claude orchestrator assignment table whenever model routing is active.

#### Scenario: Reinstall a supported orchestrator

- **WHEN** the user saves a model for a phase and reinstalls the orchestrator with model routing enabled
- **THEN** the regenerated assignment table uses the saved model while preserving unrelated user configuration

### Requirement: Protect preference updates

The GUI SHALL preview and confirm changes, snapshot the prior state, and persist valid choices atomically.

#### Scenario: Save revised choices

- **WHEN** the user confirms a valid new set of choices
- **THEN** the previously saved state can be recovered from a backup

#### Scenario: Unsupported agent

- **WHEN** the currently supported choices cannot be applied to a client
- **THEN** the GUI indicates the limitation, leaving native instructions and configuration unchanged
