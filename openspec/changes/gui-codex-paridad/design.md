## Decisions

- Formas tomadas de los esquemas JSON publicados en `openai/codex` (`codex-rs/app-server-protocol/schema/json`). **Sin prueba contra un Codex real** `(TBD)`.
- `initialize` pide `experimentalApi` para recibir preguntas.
- Solo `/compact`: el app-server no interpreta comandos escritos, y `/review` necesita la terminal, que el panel deshabilita.
- Una pregunta que pide un secreto se rechaza: el panel no maneja credenciales.
- Decision: no (project policy), sin maqueta por cambio.

## Risks / Trade-offs

- Por confirmar en vivo: que Codex ofrezca `request_user_input` en modo normal, que `thread/compact/start` abra un turno y que las skills carguen con plugins deshabilitados.
