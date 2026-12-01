## Why

The panel needs a stable project registry before project summaries, documents, and sessions can address an enrolled folder.

## What Changes

- Add open, create, and clone workflows to Projects.
- Store project identifiers in an atomic local registry.
- Provide scoped project roots to downstream readers.

## Capabilities

### New Capabilities

- `gui-project-registry`: Local project enrollment and confined reads.

### Modified Capabilities

None.

## Impact

Adds a project provider, GUI routes and project screens. GUI-10 owns the shared M2/M3 session controls.
