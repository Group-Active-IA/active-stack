## Why

GUI-17 lets the person see whether a folder is in use before opening another terminal. A separate worktree keeps independent sessions from overwriting the same files.

## What Changes

- Show the current folder, branch and active session count before starting a terminal.
- Offer explicit sharing or a separate local Git worktree for a registered repository.
- Clean only session-owned, verified clean worktrees without Git force removal, and retain the branch.

## Capabilities

### New Capabilities

- `session-worktrees`: explicit per-session directory selection and workspace cleanup.

### Modified Capabilities

None.

## Impact

Local session manager, authenticated session API, the sessions screen and Git worktree handling. The feature does not change repository commits or delete branches.
