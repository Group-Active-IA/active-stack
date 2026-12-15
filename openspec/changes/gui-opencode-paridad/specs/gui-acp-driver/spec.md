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

The driver SHALL offer only the models and commands it can verify and SHALL reject any other value and any change of agent.

#### Scenario: Unknown command

- **WHEN** a message starts with a command that was not offered
- **THEN** the driver refuses it without sending it

#### Scenario: Command that leaves the profile

- **WHEN** a command declares its own agent or a subtask, uses embedded shell or references a file
- **THEN** it is not offered

#### Scenario: Definitions unavailable

- **WHEN** the command definitions cannot be obtained
- **THEN** no command is offered, including the built-in ones

#### Scenario: Embedded shell or file reference in arguments

- **WHEN** a command argument contains an embedded shell expression or a file reference
- **THEN** the driver refuses the message without sending it

### Requirement: Reading command definitions exposes no credentials

The driver SHALL read the definitions from a local server that listens on loopback, requires a random password and is closed as soon as they are read.

#### Scenario: Another local process

- **WHEN** a request reaches that server without the password
- **THEN** it is refused

### Requirement: ACP accepts images when advertised

The driver SHALL send image attachments only when the agent advertises image prompts.

#### Scenario: Agent without image support

- **WHEN** a message carries an image and the capability is absent
- **THEN** the whole message is refused

### Requirement: ACP saved conversations stay within the project

The driver SHALL list and load only conversations whose folder belongs to the registered project, and SHALL keep the panel's profile on a loaded conversation.

#### Scenario: Foreign conversation

- **WHEN** a requested conversation belongs to another folder
- **THEN** the driver reports it as not found

#### Scenario: Conversation created with another agent

- **WHEN** a loaded conversation reports another agent
- **THEN** the driver sets the panel's agent and confirms it before sending anything, or closes the session

## MODIFIED Requirements

### Requirement: OpenCode chat runs under a restrictive profile

The driver SHALL start OpenCode with its own agent that denies every tool except reading and listing project files, keeping a task list, editing with an approval and, in the asking level, running commands, web access and skills with an approval. Commands MUST stay denied on a system where they can write without asking. It MUST NOT write any configuration file of the person or the project.

#### Scenario: Permissive configuration

- **WHEN** the global or project configuration allows commands, subagents or external tools
- **THEN** subagents and external tools cannot run and nothing else runs without an approval the panel shows

#### Scenario: Windows

- **WHEN** the chat runs on Windows
- **THEN** commands are denied

#### Scenario: Read only

- **WHEN** the read only level is selected
- **THEN** commands, web access and skills are denied

#### Scenario: Secret or outside file

- **WHEN** the agent tries to read a secret file or a file outside the project with a file tool
- **THEN** the read is refused without asking

### Requirement: Personal deny rules are preserved

The driver SHALL carry the person's and the project's deny rules for reading, editing, commands, web access and skills into its profile.

#### Scenario: Denied command

- **WHEN** a rule denies a command
- **THEN** the chat session cannot run it

#### Scenario: Rules cannot be determined

- **WHEN** the resolved rules cannot be obtained or understood
- **THEN** the chat does not start

### Requirement: ACP permission decisions use verified previews

The ACP driver SHALL translate a single scoped file change with a verifiable diff, or another allowed tool request whose complete input can be shown, into a GUI approval. It SHALL only answer the agent with one-time options.

#### Scenario: Verified diff is approved or rejected

- **WHEN** a scoped diff matches the current file and a user answers its approval
- **THEN** the driver sends either the agent's one-time allowance or rejection for that exact ACP request

#### Scenario: New file

- **WHEN** a change has no previous content, or empty previous content, and the file does not exist
- **THEN** the driver offers it as a file creation

#### Scenario: Request is unsupported or its preview has changed

- **WHEN** a file change is missing its preview, affects multiple files, falls outside the project, becomes stale or has ambiguous permission options
- **THEN** the driver rejects or cancels the request without granting permission

#### Scenario: Command request

- **WHEN** the agent asks to run a command whose input can be shown complete
- **THEN** the person can allow it once, allow that exact command for the session or reject it

#### Scenario: Input cannot be shown complete

- **WHEN** a tool request exceeds the preview limit
- **THEN** the driver rejects it
