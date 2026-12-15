## ADDED Requirements

### Requirement: The OpenCode chat states what it cannot do
The chat SHALL say that it does not run commands and SHALL NOT offer or announce a permission behaviour the session does not enforce.

#### Scenario: Open chat
- **WHEN** a person opens an OpenCode chat
- **THEN** the panel states that commands are only available in the terminal

#### Scenario: Read only
- **WHEN** the person selects read only and the agent tries to edit
- **THEN** the edit is refused and the file does not change

#### Scenario: Unavailable
- **WHEN** the restrictive profile cannot be applied
- **THEN** the panel explains why and offers the terminal
