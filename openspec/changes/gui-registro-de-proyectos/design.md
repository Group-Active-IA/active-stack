## Context

A registry entry identifies the canonical absolute path of a chosen project. The registry is local, independent of a project's working tree.

## Decisions

- A project provider owns the registry and confines file access using an OS-root handle tied to the registered folder. HTTP exposes only directory names, fixed inspection markers, and project metadata here.
- The UI shows a confirmation before reserving a new destination. Git creates or clones only inside the newly reserved destination, and a failed operation cleans it up.
- M2 and M3 are verified at shared authenticated routing, with their implementation owned by GUI-10. Register mutating GUI-12 endpoints only once the shared controls are available.

## UI Mockups

Design system revision: 2
Decision: yes (2026-12-01)
Mockups: `mockups/GUI-12/index.html`. Reference: Figma Fusión, Agregar proyecto (`57:907`).
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01), at 390 × 844 and 1440 × 900. The approved pack was identified by SHA-256 `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.
Visual verify: pending.
