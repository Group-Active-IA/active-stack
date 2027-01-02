## ADDED Requirements

### Requirement: OpenCode chat runs under a restrictive profile
The driver SHALL start OpenCode with its own agent that denies every tool except reading and listing project files, keeping a task list, and editing with an approval, and MUST NOT write any configuration file of the person or the project.

#### Scenario: Permissive configuration
- **WHEN** the global or project configuration allows commands, subagents or external tools
- **THEN** the chat session cannot run them and no turn waits for an approval the panel cannot show

#### Scenario: Secret or outside file
- **WHEN** the agent tries to read a secret file or a file outside the project
- **THEN** the read is refused without asking

### Requirement: Personal deny rules are preserved
The driver SHALL carry the person's and the project's deny rules for reading and editing into its profile.

#### Scenario: Denied file
- **WHEN** a rule denies reading a project file
- **THEN** the chat session cannot read it

#### Scenario: Rules cannot be determined
- **WHEN** the resolved rules cannot be obtained or understood
- **THEN** the chat does not start

### Requirement: The profile is verified before use
The driver SHALL accept only a verified OpenCode version and a session that reports the panel's agent as current.

#### Scenario: Profile not applied
- **WHEN** the version is not verified or the session reports another agent
- **THEN** the driver closes it and reports unavailability

## MODIFIED Requirements

### Requirement: ACP permission decisions use verified previews

The ACP driver SHALL translate only a single scoped file change with a verifiable diff and one-time options into a GUI approval.

#### Scenario: Verified diff is approved or rejected

- **WHEN** a scoped diff matches the current file and a user answers its approval
- **THEN** the driver sends either the agent's one-time allowance or rejection for that exact ACP request

#### Scenario: New file

- **WHEN** a change has no previous content, or empty previous content, and the file does not exist
- **THEN** the driver offers it as a file creation

#### Scenario: Request is unsupported or its preview has changed

- **WHEN** a file change is missing its preview, affects multiple files, falls outside the project, becomes stale or has ambiguous permission options
- **THEN** the driver rejects or cancels the request without granting permission
