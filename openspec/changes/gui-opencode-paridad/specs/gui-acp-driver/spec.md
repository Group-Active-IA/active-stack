## ADDED Requirements

### Requirement: ACP exposes live agent activity

The driver SHALL translate reported text, reasoning, tool calls, task list and usage into the common session events, with bounded sizes, and SHALL ignore unknown updates.

#### Scenario: Turn with tools

- **WHEN** the agent streams text and runs a tool
- **THEN** the chat receives the partial text and the tool with its input and result before the turn ends

#### Scenario: Oversized output

- **WHEN** a tool result exceeds the size limit
- **THEN** the event carries a truncated result marked as truncated

### Requirement: ACP session configuration follows the agent

The driver SHALL offer only the models, modes and commands the session reports and SHALL reject any other value.

#### Scenario: Change mode

- **WHEN** a person picks a reported mode between turns
- **THEN** the driver sets it and reports the mode the agent confirms

#### Scenario: Unknown command

- **WHEN** a message starts with a command that was not reported
- **THEN** the driver refuses it without sending it

### Requirement: ACP accepts images when advertised

The driver SHALL send image attachments only when the agent advertises image prompts.

#### Scenario: Agent without image support

- **WHEN** a message carries an image and the capability is absent
- **THEN** the whole message is refused

### Requirement: ACP saved conversations stay within the project

The driver SHALL list and load only conversations whose folder belongs to the registered project.

#### Scenario: Foreign conversation

- **WHEN** a requested conversation belongs to another folder
- **THEN** the driver reports it as not found

## MODIFIED Requirements

### Requirement: ACP permission decisions use verified previews

The ACP driver SHALL translate a single scoped file change with a verifiable diff into a GUI approval, and any other tool request into an approval that shows its complete input. It SHALL NOT grant a permission the person did not choose.

#### Scenario: Verified diff is approved or rejected

- **WHEN** a scoped diff matches the current file and a user answers its approval
- **THEN** the driver sends either the agent's one-time allowance or rejection for that exact ACP request

#### Scenario: Request is unsupported or its preview has changed

- **WHEN** a file change is missing its preview, affects multiple files, falls outside the project, becomes stale or has ambiguous permission options
- **THEN** the driver rejects or cancels the request without granting permission

#### Scenario: Command request

- **WHEN** the agent asks to run a command whose input can be shown complete
- **THEN** the person can allow it once, allow it for the session or reject it

#### Scenario: Input cannot be shown complete

- **WHEN** a tool request exceeds the preview limit
- **THEN** the driver rejects it
