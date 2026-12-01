## ADDED Requirements

### Requirement: Cross-platform Go checks
Pull requests targeting main or main-UI SHALL run `go test ./...` and `go vet ./...` on Windows and Linux. The interface build SHALL run when its build entry point is present.

#### Scenario: Pull request targets a supported branch
- **WHEN** a pull request targets main or main-UI
- **THEN** its checks report results for both Go commands on both operating systems and report the interface build result when applicable

### Requirement: Strict validation of affected OpenSpec changes
CI SHALL strictly validate each active OpenSpec change affected by the pull request, including changes affected solely through deletion of one of their files. An archived change SHALL be validated as an archive when the pull request adds or edits its contents.

#### Scenario: A pull request modifies multiple changes
- **WHEN** the pull request affects two OpenSpec changes and one is invalid
- **THEN** the invalid change causes the OpenSpec check to fail

### Requirement: Required CI on the integration branch
GitHub SHALL require the aggregate CI result for pull requests targeting main-UI.

#### Scenario: A check fails or is cancelled
- **WHEN** any required CI job fails or is cancelled
- **THEN** the aggregate CI result cannot pass and the pull request cannot satisfy the required check
