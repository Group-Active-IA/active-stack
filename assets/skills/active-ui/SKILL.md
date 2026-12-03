---
name: active-ui
description: Open, check, or stop the local Active Stack GUI. Use when the user says «levantá la UI», «abrí la interfaz», «abrí el panel», «iniciá la GUI», «mostrame el panel de Active Stack», «apagá la UI», «cerrá el panel» or «¿está abierta la UI?», or asks to open the UI, launch the GUI, start the Active Stack panel, bring up the interface, show the Active Stack dashboard, stop the UI, close the panel, or check whether it is running.
---

# Active Stack GUI

Run the matching command using the installed `active-stack` executable.

| User intent | Command |
|---|---|
| Open the panel | `active-stack gui --detach --json` |
| Check if it is running | `active-stack gui --status --json` |
| Stop the panel, when asked explicitly | `active-stack gui --stop --json` |

Read the JSON result and answer in the user's language. For `started` with `browser: opened`, say the panel opened. For `already_running`, say it is already running and its sessions are still active. For `running`, report the local port when helpful. For `stopped` or `not_running`, report that state. When `browser` is `failed`, explain that the panel is running but the browser did not open.

If the user asks to recover access to a running panel, explain that restarting it closes its chats and terminals. Run `--stop --json` and then `--detach --json` only after the user explicitly asks for a restart and the stop succeeds. If the binary is missing or rejects the launcher flags, explain that a compatible release must be installed first. Treat missing or invalid JSON as a command failure.

Leave URL and browser handling to the binary. Keep access codes, cookies and session tokens out of the conversation. Use the fixed commands above without forwarding user input as shell arguments or inspecting or terminating processes directly.
