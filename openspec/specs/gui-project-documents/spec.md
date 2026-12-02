# gui-project-documents Specification

## Purpose

Project members need to read their handoff, task list and diagrams from the local GUI.

## Requirements

### Requirement: Confined Markdown reader

The GUI SHALL list and read Markdown documents from the selected registered project without interpreting raw HTML or accessing files outside permitted documentation paths.

#### Scenario: Open a listed document

- **WHEN** a user opens a Markdown document in a registered project
- **THEN** its contents are shown as read-only Markdown and raw HTML is omitted

### Requirement: Show progress and diagrams

The GUI SHALL present progress for task lists and render supported Mermaid diagrams locally, preserving the original source when it cannot render a diagram.

#### Scenario: View a task list

- **WHEN** a document includes checked and unchecked tasks
- **THEN** the reader displays the completed and total counts

### Requirement: Preview destinations

The GUI SHALL show a link's destination before opening it and SHALL reject unsafe schemes.

#### Scenario: Confirm an external link

- **WHEN** a user selects a valid web link in the reader
- **THEN** the destination is displayed and the link opens only after the user confirms
