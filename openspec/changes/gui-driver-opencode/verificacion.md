# Verificación de GUI-24

- Producto `b8ea841`. La rama incorpora [GUI-23 #137](https://github.com/Group-Active-IA/active-stack/pull/137) y [GUI-22 #138](https://github.com/Group-Active-IA/active-stack/pull/138) para reutilizar el transporte y el chat compartido.
- Verificación real del binario OpenCode en HOME/XDG descartable, con variables de Anthropic excluidas. `initialize` informó `agentInfo.version=2.4.3`, `protocolVersion=1`. `session/new` devolvió un modelo configurado y no anunció Claude Agent. El perfil habitual dio EACCES al abrir su log. No hubo llamada real a un modelo.
- Go completo y `go vet ./...` con HOME aislado y frontend embebido. Única exclusión local `TestAddToUserPath`. Race detector en ACP, sesión y servidor. Web: 113 pruebas, typecheck y build. OpenSpec strict válido.
- [Comparación con el mockup y cuatro capturas](mockups/verify/README.md). El panel compartido mostró proveedor/modelo, envió un mensaje al proceso simulado y comprobó retorno a la terminal OpenCode para un modelo no compatible.
- Inicio del trabajo 2026-12-01 17:51:52 UTC. Evidencia local terminada el 2026-12-01 UTC. Tokens y costo pendientes de una fuente verificable.
