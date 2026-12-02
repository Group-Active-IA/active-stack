## Why

GUI sessions need a way to integrate an ACP agent with the existing driver contract and review mediated file changes with a verifiable preview.

## What Changes

- Add the ACP v1 stdio driver using the official OpenCode command.
- Normalize text turns and permission requests that include a single verified file diff.
- Offer the terminal when the configured agent or model cannot provide a supported ACP session.

## Capabilities

### New Capabilities

- `gui-acp-driver` provides conversation and mediated permissions through ACP.

### Modified Capabilities

None.

## Impact

`internal/gui/drivers/acp` adds the backend adapter. The GUI-24 integration owns registration, the chat screen and terminal fallback presentation.
