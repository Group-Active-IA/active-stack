## ADDED Requirements

### Requirement: Collaboration planning in Codex chats

The Codex chat SHALL expose Plan only after the App Server advertises its collaboration preset. Planning and implementing SHALL remain in the same chat with the selected permission policy as the upper limit.

#### Scenario: Activate Plan without starting a turn

- **WHEN** the person selects Plan or submits `/plan` in an idle chat with Plan capability
- **THEN** the next prompt uses Codex's native Plan preset
- **AND** the Plan turn is constrained to read-only access

#### Scenario: Progress and questions reflect the active turn

- **WHEN** Codex publishes planning steps, a proposal, or a supported question for the active turn
- **THEN** the chat shows the matching progress or proposal and uses the regular question card for the question
- **AND** notifications from other turns do not replace that progress

#### Scenario: Explicit transition, rejection, and interruption

- **WHEN** the person explicitly switches to implementation, discards a completed proposal or interrupts planning
- **THEN** the chat reports the resulting mode or plan status and keeps the session available for the person's next action
- **AND** the chat does not exceed the permission policy previously selected by the person
