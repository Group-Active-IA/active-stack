## ADDED Requirements

### Requirement: Warn before sharing a session directory

The GUI SHALL show existing active sessions in the selected registered folder and require explicit acknowledgment before sharing it.

#### Scenario: A second session would share a folder

- **WHEN** a session is already running in the same directory and sharing has not been acknowledged
- **THEN** the session manager SHALL refuse to create another terminal in that directory
- **AND** the GUI SHALL show the sharing warning and available directory choices

#### Scenario: Confirm an isolated working directory

- **WHEN** the person selects and confirms an isolated worktree for a registered Git project with a valid HEAD
- **THEN** the session SHALL start in a separate local worktree on a new local branch

### Requirement: Preserve worktree changes

The session manager SHALL only remove its own demonstrably clean worktree after the session ends and SHALL never use force removal.

#### Scenario: Closing would lose changes

- **WHEN** the worktree has tracked, untracked, ignored or potentially index-hidden changes, or is still used by another active session
- **THEN** the session manager SHALL keep the worktree

#### Scenario: Owned worktree is clean

- **WHEN** the session ends and its worktree passes safety and clean checks
- **THEN** Git MAY remove the clean worktree without forcing and without removing its branch
