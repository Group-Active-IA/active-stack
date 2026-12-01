## Context

A registry entry identifies the canonical absolute path of a chosen project. The registry is local, independent of a project's working tree.

## Decisions

- A project provider owns the registry and confines file access using an OS-root handle tied to the registered folder. HTTP exposes only directory names, fixed inspection markers, and project metadata here.
- The UI shows a confirmation before reserving a new destination. Git creates or clones only inside the newly reserved destination, and a failed operation removes an empty reservation. A non-empty destination is preserved for the user to inspect and is not registered as a completed project.
- M2 and M3 are implemented in GUI-10's shared checkpoint `c9d6dfa`, which is an ancestor of the GUI-12 route activation. The project-specific integration test checks that every project endpoint requires the second factor and that a fully authorized directory registration preserves the project's contents. GUI-10 owns the access-redeemed notice and spent-code revocation checks.

## UI Mockups

Design system revision: 2
Decision: yes (2026-12-01)
Mockups: `mockups/GUI-12/index.html`. Reference: Figma Fusión, Agregar proyecto (`57:907`).
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01), at 390 × 844 and 1440 × 900. The approved pack was identified by SHA-256 `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.
Visual verify: passed (2026-12-01) with minor differences documented in [the visual evidence](mockups/verify/README.md).
