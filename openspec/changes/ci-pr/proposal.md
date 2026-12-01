## Why

GUI-01 establishes automated checks before the team integrates interface work. Today reviewers have to collect test and validation evidence manually, and GitHub cannot require the CI result on main-UI.

## What Changes

- Run Go tests and vet on Windows and Linux for PRs targeting main and main-UI.
- Run strict OpenSpec validation for every active change touched by the PR.
- Require one aggregate CI check on main-UI after the workflow arrives through the scheduled synchronization from main.
- Include the interface build once the interface provides a build entry point, as required by the UI integration rules.

## Capabilities

### New Capabilities

- `pull-request-ci`: Cross-platform Go checks, strict validation of changed OpenSpec proposals, and a required integration check.

### Modified Capabilities

## Impact

GitHub Actions, GitHub branch protection for main-UI, and the GUI-01 delivery record. The workflow PR targets main and is reviewed by Gianfranco Canciani.
