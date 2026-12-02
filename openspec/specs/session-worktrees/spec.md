# session-worktrees Specification

## Purpose

GUI-17 lets the person see whether a folder is in use before opening another terminal. A separate worktree keeps independent sessions from overwriting the same files.

## Requirements

### Requirement: Warn before sharing a session directory

The GUI SHALL show existing active sessions in the selected registered folder and require explicit acknowledgment before sharing it.

#### Scenario: A second session would share a folder

- **WHEN** a session is already running in the same directory and sharing has not been acknowledged
- **THEN** the session manager SHALL refuse to create another terminal in that directory
- **AND** the GUI SHALL show the sharing warning and available directory choices

#### Scenario: Confirm an isolated working directory

- **WHEN** the person selects and confirms an isolated worktree for a registered Git project with a valid HEAD
- **THEN** the session SHALL start in a separate local worktree on a new local branch

### Requirement: Preserve worktrees and branches

The session manager SHALL retain Git worktrees and branches created for isolated sessions.

#### Scenario: An isolated session closes

- **WHEN** an isolated session closes or its process ends
- **THEN** the manager SHALL retain the worktree and branch with their existing contents

#### Scenario: An isolated session fails to start

- **WHEN** Git created the isolation worktree and the agent fails to start
- **THEN** the manager SHALL retain the worktree and branch
