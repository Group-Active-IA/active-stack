## Context

GUI-12 supplies confined project roots. The browser receives Markdown only from documentation locations. No remote assets load during reading.

## Decisions

- Serve regular Markdown files from a short list of root documents and the docs, knowledge base, OpenSpec, and design directories. Exclude hidden paths and symlinks; bound traversal, file size, and the number of results.
- Render CommonMark and GFM as React elements with raw HTML omitted. Replace inline images with their alternative text. Show a modal for web links and browsable relative Markdown destinations.
- Render Mermaid flowcharts, sequence diagrams, state diagrams and Git graphs locally with @dskripchenko/diagrams 1.4.0. Other diagram types display their source. Render only sanitized, generated SVG. Unsupported diagrams preserve their editable source. Extract progress from Markdown task-list nodes when rendering.

## UI Mockups

Design system revision: 2
Decision: yes (2026-12-01).
Mockups: `mockups/GUI-14/index.html`; Figma Fusión, project documentation reference.
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01), at 390 × 844 and 1440 × 900. Approved package SHA-256 `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.
Visual verify: passed (2026-12-01), with minor differences in [the visual evidence](mockups/verify/README.md).
