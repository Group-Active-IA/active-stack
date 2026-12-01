# Verificación de GUI-23

- Inicio de implementación de rama 2026-12-01 17:45:11 UTC. Base de producto GUI-21 `b4bdd8b`. La rama incorpora la punta oficial `83b03c3` de [GUI-21 #136](https://github.com/Group-Active-IA/active-stack/pull/136). Tokens y costo de implementación pendientes de evidencia verificable.
- Perfil normal desde un proyecto temporal, ejecutando `opencode acp` sin `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN` ni `CLAUDE_CODE_OAUTH_TOKEN`. Falló antes de `initialize`. Salida: `EACCES: permission denied, open '~/.local/share/opencode/log/opencode.log'`.
- Perfil descartable con HOME/XDG temporales ejecutó el mismo comando y respondió `protocolVersion=1`, `sessionId present=True`, `model currentValue present=True`, `claude-agent model announced=False`. No se copiaron credenciales ni se realizaron llamadas a un proveedor.
- Prueba 5 con una suscripción Claude Agent **NO VERIFICADA**. El perfil accesible no anuncia ese modelo, y el perfil habitual falla antes de negociar ACP. El resultado no determina qué ocurrirá con un perfil accesible y conectado. Este proveedor usa la terminal.
- El fixture de proceso verifica el protocolo del driver, la respuesta de chat, diff, aprobación, rechazo, detección de cambios al confirmar y cancelación. La prueba simulada no sustituye la prueba 5.
