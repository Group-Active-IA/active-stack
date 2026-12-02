# gui-opencode-chat Specification

## Purpose

OpenCode users need to choose between chat and the existing terminal while seeing which model the official CLI selected.

## Requirements

### Requirement: Sessions use the common chat for supported OpenCode

The sessions panel SHALL select integrated chat according to the discovered agent capabilities and successful ACP negotiation and SHALL retain access to terminal sessions.

#### Scenario: Supported OpenCode and configured model

- **WHEN** a user selects integrated chat and OpenCode v2 negotiates ACP v1 with a supported selected model
- **THEN** the common chat component shows text conversation and current provider and model when the agent reports them

#### Scenario: Unsupported or inaccessible profile

- **WHEN** the version, configured model or local profile cannot establish a supported chat
- **THEN** the panel gives the user a terminal path for the selected agent without requesting credentials

#### Scenario: Shared chat

- **WHEN** another driver supplies the same capabilities or optional session metadata
- **THEN** the same component renders those features independently of the name or identifier of the agent
