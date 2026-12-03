---
name: "Active: UI"
description: "Open the local Active Stack panel in the default browser."
category: Workflow
tags:
  - active-stack
---

Run the fixed command `active-stack gui --detach --json`. The binary handles opening the browser. Summarize the JSON in the user's language.

Report `already_running` as an open panel with its sessions preserved. If the browser failed to open, report that the panel is still running. If the binary is missing or does not support these flags, explain that it needs to be installed or updated to a compatible release.

Keep bootstrap coordinates and session credentials out of chat. Use the command as written and leave the running instance in place.
