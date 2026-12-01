## Decisions

- Register OpenCode when its executable is discovered. A chat start requires the official process to announce OpenCode v2, ACP v1 and a recognized current model. The authenticated API continues to select drivers according to their capabilities and enforces registered project and workspace rules.
- OpenCode provides the current provider and model from `configOptions`. These fields are optional session details, not credentials or login assertions. The shared chat renders details when a session supplies them. Configuration is done in the official terminal, since the common driver does not offer model configuration.
- The alternate terminal uses the selected agent and project. A profile that cannot negotiate, or whose selected model is Claude Agent, remains terminal-only pending the real subscription result documented in GUI-23.
- The same component renders conversations, approval and fallback for all agents.

## UI Mockups

- Design system revision: 2
- Decision: yes (2026-12-01).
- Mockups: `mockups/GUI-24/index.html`, Figma Fusión reference.
- Approval: approved (2026-12-01, by Matías Torres).
- Preview: rendered (2026-12-01), 390 × 844 and 1440 × 900. Approved package SHA-256 `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.
- Visual verify: differences (2026-12-01). [Four Chrome captures and recorded differences](mockups/verify/README.md).
