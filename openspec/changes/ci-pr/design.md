## Context

GUI-01 targets main and reaches main-UI through Juan Cruz's regular synchronization. Both branches currently carry the release workflow. GitHub reports that required status checks are disabled on main-UI.

## Decisions

- Use the PR event for both target branches with read-only repository access. The Go matrix uses the version declared in go.mod. Both Go commands produce results even when one fails.
- Determine affected proposal IDs from a NUL-delimited Git diff using the PR base and head and account for both paths of a rename. Validate the resulting proposals with a pinned OpenSpec version. Check archive handling with fixtures against that version before choosing the exact invocation; preserve strict validation for active changes. Read PR metadata via environment variables and pass path data as arguments.
- Expose a stable aggregate check that runs after all jobs and succeeds only if every prerequisite succeeds. Require it after the workflow is present on main-UI and has produced a check run there.
- The interface build will use the repository's interface build entry point when present. Its absence on main should be visible in the job output.

## Rollout

Land the workflow on main after Gianfranco's review and a passing PR run. Verify a run targeting main-UI after synchronization. Add the aggregate status check to existing protection and verify the reported requirement without replacing other protection settings.

## UI Mockups

Decision: no (no UI)
