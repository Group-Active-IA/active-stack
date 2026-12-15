## ADDED Requirements

### Requirement: OpenCode chat offers the controls the session reports

The chat SHALL show model, mode, effort, command, attachment and saved conversation controls for OpenCode according to the reported capabilities.

#### Scenario: Controls available

- **WHEN** an OpenCode session reports models, modes and commands
- **THEN** the common chat lets the person choose them

#### Scenario: Stored by the agent

- **WHEN** a person opens an OpenCode chat
- **THEN** the panel states that OpenCode keeps the conversation on disk

### Requirement: The restrictive level states its limits
The chat SHALL offer no other modes in a restrictive level and SHALL NOT claim that every command asks for permission.

#### Scenario: Restrictive level
- **WHEN** a restrictive level is active
- **THEN** the chat does not offer other modes and does not promise that every command asks
