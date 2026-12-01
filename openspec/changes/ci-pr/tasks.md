## 1. Pull request workflow

- [x] 1.1 Add the Windows and Linux Go test and vet jobs for PRs to main and main-UI, with the interface build when its entry point exists.
- [x] 1.2 Write regression fixtures for affected OpenSpec changes, including a rename, a deletion, an archive and a failing proposal. Implement and verify strict validation.
- [x] 1.3 Add the stable aggregate check and verify its behavior when a prerequisite fails, is skipped or is cancelled.

## 2. Review and rollout

- [ ] 2.1 Open the PR from feat/ci-pr to main. Record the runner results and obtain Gianfranco's review before merge.
  - [x] Opened [PR #108](https://github.com/Group-Active-IA/active-stack/pull/108) against `main`. [Run 46635220739](https://github.com/Group-Active-IA/active-stack/actions/runs/46635220739) passed Go tests and vet on both runners, strict OpenSpec validation and `Required PR CI`. The frontend build step was skipped on both runners because `web/package.json` was absent. Local checks covered the OpenSpec diff fixtures, valid and invalid archives, and 64 aggregate-check outcome combinations. The rollback regression failed with the directory-type guard removed and passed with the guard restored, without relying on inode reuse.
  - [ ] Obtain Gianfranco’s approval after addressing his review.
- [ ] 2.2 Verify the workflow reaches main-UI and produces the aggregate check on a PR targeting that branch.
- [ ] 2.3 Require the aggregate check on main-UI and verify that existing branch protection settings are preserved.
- [ ] 2.4 Record the evidence in GUI-01 and validate the time, token and cost evidence before archiving.
