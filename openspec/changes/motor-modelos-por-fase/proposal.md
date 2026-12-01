## Why

Selecting delegation models must survive reinstalling the managed orchestrator.

## What Changes

- Save validated per-phase choices in a separate machine-level preference file.
- Snapshot the preference before changing it and apply it when the supported Claude config is generated again.
- Provide a confirmed local GUI control for editing the supported choices.

## Capabilities

### New Capabilities

- `phase-model-preferences`: Durable model preferences for supported orchestrator delivery.

### Modified Capabilities

None.

## Impact

Affects Claude orchestrator config generation and the local GUI. Native Codex and other unsupported clients keep their existing behavior.
