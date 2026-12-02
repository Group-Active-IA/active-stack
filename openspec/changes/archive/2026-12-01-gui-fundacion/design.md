## Context

The upstream active-orchestrator catalog is descriptive. Progress belongs to the registered project's foundation state. GUI-16 supplies the terminal and restores the selected session after navigation.

## Decisions

- Embed the exact phase catalog from upstream commit `e8a150f504444a01b8f63c6b9d284c1729e73efc` ([upstream PR #11](https://github.com/Group-Active-IA/active-orchestrator/pull/11)). Validate data and use the same pin in the harness catalog.
- Preserve recorded order and statuses and distinguish phases absent from state. Surface only bounded phase metadata from the confined project.
- Build requests from the catalog's narrowly validated standalone action. Claude receives the slash skill with a space, Codex receives the explicit dollar skill, OpenCode receives the documented colon syntax through its initial prompt. Antigravity receives a copyable request, as its desktop launcher is not a supported terminal process.
- Preview has no side effect. Confirmed launch uses preset argv with no shell evaluation and navigates to the existing terminal in the dedicated foundation mode. Agent approvals still apply inside the resulting session.

## UI Mockups

Design system revision: 2
Decision: yes (2026-12-01).
Mockups: `mockups/GUI-19/index.html`; Figma Fusión project foundation reference.
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01), at 390 × 844 and 1440 × 900. Approved package SHA-256 `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.
Visual verify: differences (2026-12-01), four Chrome captures with minor differences documented in [visual verification](mockups/verify/README.md).
