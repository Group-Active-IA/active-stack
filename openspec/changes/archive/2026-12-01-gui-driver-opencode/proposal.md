## Why

OpenCode users need to choose between chat and the existing terminal while seeing which model the official CLI selected.

## What Changes

- Register a detected OpenCode CLI with the common ACP driver, gated by the handshake and supported current model.
- Show agent-reported provider, model and protocol in the same chat component used by the other agents.
- Present the terminal path when the installed version, configured model or profile cannot support chat.

## Capabilities

### New Capabilities

- `gui-opencode-chat` integrates ACP into the project's common sessions panel.

### Modified Capabilities

None.

## Impact

The authenticated chat API carries optional session metadata. The existing agent driver and session contracts remain unchanged. GUI-22 supplies the shared chat component and GUI-23 supplies the ACP transport.
