# Visual verification

Chrome ran the embedded GUI in Spanish on an authenticated loopback server with a disposable project and HOME. Compare the approved [mobile](../GUI-19/previews/mobile.png) and [desktop](../GUI-19/previews/desktop.png) references with the implementation.

| Resolution | Panel | Request preview |
| --- | --- | --- |
| 390 × 844 | [Foundation](mobile-foundation.png) | [Request](mobile-request-preview.png) |
| 1440 × 900 | [Foundation](desktop-foundation.png) | [Request](desktop-request-preview.png) |

The mobile view stacks the two panels and the desktop view presents them side by side. Both showed team mode in progress and memory policy deferred. A confirmed Codex request opened the foundation session. Chrome recorded zero uncanceled network failures, unexpected HTTP errors or JavaScript exceptions. Both viewports fit horizontally.

Minor differences observed by opening a project and navigating to Fundación:

- At 1440 × 900 the approved phases panel is twice as wide as the request panel. The integrated view uses equal widths and the shared sidebar and heading.
- At 390 × 844 the approved sample stacks each label and status. The integrated view puts them on one row when they fit. Ten catalog rows extend the request action below the initial fold.
- At both resolutions the form adds the agent selector. The dialog shows the exact command and terminal confirmation. The approved reference modal shows the selected phase.

Browser captures exercise recorded v5 state and a Codex fixture. Legacy state, unavailable agents and other client requests have automated Go or web coverage. Live agent execution remains pending.
