## Context

Claude has a phase assignment table in its managed layered module and legacy config. Native Codex omits this table. Other adapters expose guidance that does not provide the same alias control.

## Decisions

- Persist schema version 1 choices under the real home at `~/.active-stack/model-assignments.json`, outside managed instructions, so either install target can reapply them.
- Validate the phase and Claude alias against the existing supported assignment set, including an optional dedicated verify row. Reuse GUI-09 to snapshot before a confirmed atomic preference write.
- The installer changes only the table. Missing choices use the original defaults, and disabling model-routing still omits the module. The GUI shows which choices take effect on a later (re)installation and makes no promise about the executing agent's actual model.

## UI Mockups

Design system revision: 2
Decision: yes (2026-12-01).
Mockups: `mockups/GUI-26/index.html`; per-phase settings based on the approved package.
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01), at 390 × 844 and 1440 × 900. Approved package SHA-256 `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.
Visual verify: passed (2026-12-01), with minor differences recorded in [the verification](mockups/verify/README.md).
