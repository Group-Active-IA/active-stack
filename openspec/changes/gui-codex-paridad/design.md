## Decisions

- Formas tomadas de los esquemas JSON publicados en `openai/codex` (`codex-rs/app-server-protocol/schema/json`). **Sin prueba contra un Codex real** `(TBD)`.
- `initialize` pide `experimentalApi` para recibir preguntas.
- Solo `/compact`: el app-server no interpreta comandos escritos, y `/review` necesita la terminal, que el panel deshabilita.
- Una pregunta que pide un secreto se rechaza: el panel no maneja credenciales.
- En las herramientas usadas se muestran rutas, no texto libre, igual que con Claude: de un comando solo el programa (`curl`, `npm`), y del subagente y la búsqueda solo el nombre. Un comando o un prompt pueden traer un token (revisión del 08/12).
- Decision: no (project policy), sin maqueta por cambio.

## Risks / Trade-offs

- Una línea del protocolo de más de 1 MiB se descarta con un aviso y el chat sigue. Si esa línea era un pedido de aprobación o el fin del turno, el chat queda «trabajando» hasta que la persona lo detiene. Es un límite conocido `(TBD)`: subir el límite o interpretar una línea cortada se decide con pruebas contra un Codex real.
- Por confirmar en vivo: que Codex ofrezca `request_user_input` en modo normal, que `thread/compact/start` abra un turno y que las skills carguen con plugins deshabilitados.
