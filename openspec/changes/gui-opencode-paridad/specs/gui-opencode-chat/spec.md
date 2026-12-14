## ADDED Requirements

### Requirement: OpenCode chat offers the controls the session reports

The chat SHALL show model, mode, command, attachment and saved conversation controls for OpenCode according to the reported capabilities.

#### Scenario: Controls available

- **WHEN** an OpenCode session reports models, modes and commands
- **THEN** the common chat lets the person choose them

#### Scenario: Stored by the agent

- **WHEN** a person opens an OpenCode chat
- **THEN** the panel states that OpenCode keeps the conversation on disk
