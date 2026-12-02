## Decisions

- The adapter starts `opencode acp` over stdio as a child process. It exchanges JSON-RPC using one newline-delimited message per record and negotiates version 1. It reads the model from `session/new.configOptions` with category `model`. It requires a usable current model and keeps Claude Agent in the terminal pending the real subscription test.
- A client instance owns one conversation and one active prompt. Messages, cancellation and decisions adapt to the existing `AgentDriver` and `Session` interfaces.
- A permission must supply one file diff, one allow-once option and one reject-once option. The driver checks the path, file type, full original content and size from a confined root before emitting the request. It rechecks the preview before sending an approval. Multiple paths, missing previews, stale files and unrelated operations take the reject or cancel path. GUI-21 retains its own expiry, path policy and event audit.
- The driver does not advertise client filesystem or shell capabilities. OpenCode retains control of its own native permissions. The adapter advertises that broader context so the integration can disclose it.
- The driver leaves account handling to OpenCode. The working profile is used by the official process when available. The GUI does not read provider credentials. A process whose ACP protocol or model is unavailable is eligible only for the terminal.
- Live evidence and limitations are recorded in [verification](verificacion.md).

Protocol references: [OpenCode ACP](https://opencode.ai/docs/cli/acp/), [ACP tool calls](https://agentclientprotocol.com/protocol/v1/tool-calls), [OpenCode providers](https://opencode.ai/docs/providers/).

## UI Mockups

Decision: no (no UI). GUI-24 owns the associated visual change.
