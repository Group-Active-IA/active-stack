# gui-acp-driver Specification

## Purpose

GUI sessions need a way to integrate an ACP agent with the existing driver contract and review mediated file changes with a verifiable preview.

## Requirements

### Requirement: ACP implements the existing driver contract

The common driver SHALL negotiate ACP version 1 over the official agent's stdio and adapt the conversation to the existing `AgentDriver` and `Session` contracts.

#### Scenario: Supported profile

- **WHEN** initialization and session creation return an identifiable supported current model
- **THEN** the session exposes text responses, turn completion and interruption through the shared driver events

#### Scenario: Session cannot be negotiated

- **WHEN** the process, ACP version or current model cannot establish a supported session
- **THEN** the driver reports unavailability so the GUI can offer the terminal

### Requirement: ACP permission decisions use verified previews

The ACP driver SHALL translate only a single scoped file change with a verifiable diff and one-time options into a GUI approval.

#### Scenario: Verified diff is approved or rejected

- **WHEN** a scoped diff matches the current file and a user answers its approval
- **THEN** the driver sends either the agent's one-time allowance or rejection for that exact ACP request

#### Scenario: Request is unsupported or its preview has changed

- **WHEN** a file change is missing its preview, affects multiple files, falls outside the project, becomes stale or has ambiguous permission options
- **THEN** the driver rejects or cancels the request without granting permission
