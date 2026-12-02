# Visual verification

Playwright drove Chrome against the production frontend embedded in the Go binary, with an authenticated loopback server, disposable HOME and an OpenCode ACP fixture.

| Resolution | Supported chat | Terminal fallback |
| --- | --- | --- |
| 390 × 844 | [Conversation](mobile-chat.png) | [Incompatible model](mobile-fallback.png) |
| 1440 × 900 | [Conversation](desktop-chat.png) | [Incompatible model](desktop-fallback.png) |

The test registered two temporary projects and selected OpenCode in Sesiones. It verified one message and response, the provider and model reported by the fixture, and the protocol label. It then tested a project configured with a fixture Claude Agent model. The chat rejected the model and the terminal action preserved OpenCode and opened the terminal. No horizontal overflow, unexpected HTTP failures or JavaScript errors were observed. The incompatible chat session intentionally returned HTTP 503.

Compared with the approved [mobile](../GUI-24/previews/mobile.png) and [desktop](../GUI-24/previews/desktop.png) samples:

- Both resolutions keep the conversation and session panels. Desktop retains the two-column layout and mobile stacks them below the shared header. In the mobile screen some session details require scrolling.
- The sample includes provider and model selectors plus an authenticated-provider label. The implementation shows the provider and model reported by the active CLI as read-only values, and sends model changes to the terminal. Provider availability is inferred only from what the official CLI reports. The panel makes no claim about provider authentication based on a handshake.
- The application adds the shared agent name as speaker, a close-chat button and the broad-permissions disclosure. The inactive send action is disabled before text is entered.

The screenshots cover the supported fixture and actual terminal fallback behavior. A live Claude Agent subscription, its chat response and permission/diff evidence remain unverified in GUI-23.
