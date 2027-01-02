## ADDED Requirements

### Requirement: OpenCode chat offers the controls the session reports

The chat SHALL show model, effort, command, attachment and saved conversation controls for OpenCode according to the reported capabilities, and SHALL NOT offer an agent selector.

#### Scenario: Controls available

- **WHEN** an OpenCode session reports models and verifiable commands
- **THEN** the common chat lets the person choose them

#### Scenario: Stored by the agent

- **WHEN** a person opens an OpenCode chat
- **THEN** the panel states that OpenCode keeps the conversation on disk

## MODIFIED Requirements

### Requirement: The OpenCode chat states what it cannot do

The chat SHALL say that it does not run subagents or external tools, and that commands are unavailable in read only and on systems where an approval cannot cover them. It SHALL NOT offer or announce a permission behaviour the session does not enforce.

#### Scenario: Open chat

- **WHEN** a person opens an OpenCode chat
- **THEN** the panel states what is only available in the terminal

#### Scenario: Read only

- **WHEN** the person selects read only and the agent tries to edit or run a command
- **THEN** it is refused and nothing changes

#### Scenario: Unavailable

- **WHEN** the restrictive profile cannot be applied
- **THEN** the panel explains why and offers the terminal
