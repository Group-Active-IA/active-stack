## Decisions

- Formas tomadas de los esquemas JSON publicados en `openai/codex` (`codex-rs/app-server-protocol/schema/json`).
- `initialize` pide `experimentalApi` para recibir preguntas.
- Solo `/compact`: el app-server no interpreta comandos escritos, y `/review` necesita la terminal, que el panel deshabilita.
- Una pregunta que pide un secreto se rechaza: el panel no maneja credenciales.
- Los eventos de shell, subagentes y búsqueda muestran únicamente el nombre de la herramienta. Sus entradas pueden contener secretos, incluso en asignaciones de shell con escapes.
- Decision: no (project policy), sin maqueta por cambio.

## Risks / Trade-offs

- Una línea del protocolo de más de 1 MiB se descarta con un aviso y el chat sigue. Si esa línea era un pedido de aprobación o el fin del turno, el chat queda «trabajando» hasta que la persona lo detiene. Es un límite conocido `(TBD)`: subir el límite o interpretar una línea cortada se decide con pruebas contra un Codex real.
- Prueba en vivo del driver (2026-12-09, macOS, Codex CLI 0.174.0-alpha.17): un turno de chat, el listado y la invocación de una skill local con plugins deshabilitados y un turno de `/compact` terminaron correctamente. El envío de respuestas y el rechazo de preguntas secretas se verificaron con pruebas automatizadas. Queda por confirmar si Codex ofrece `request_user_input` en modo normal.
