# Evidencia de GUI-07

- Código comprobado: `a68f2a2`. Worktree propio sobre GUI-06 en `3f25986`.
- Pasaron `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./... -skip '^TestAddToUserPath$'`, `go vet ./...` y `go build -trimpath ./cmd/active-stack` con configuración temporal.
- Pasaron el typecheck, 94 pruebas web y Vite build. Pasó `openspec validate gui-estado-de-agentes --strict`.
- Chromium comprobó independencia de los estados y la [comparación visual](mockups/verify/README.md) en ambas medidas.
- La consulta oficial `codex login status` devolvió el resultado de sesión ausente con código 1 en un perfil limpio. No generó archivos en el perfil. La CLI oficial de Claude no estaba instalada. El clasificador de Claude se verificó con fixtures. Su prueba real en esta máquina queda NO VERIFICADA.

## Fuentes de los probes

- [Referencia oficial de Claude Code CLI](https://code.claude.com/docs/en/cli-reference).
- [Referencia de Codex CLI](https://learn.chatgpt.com/docs/developer-commands?surface=cli#codex-login) y [clasificador oficial de estado](https://github.com/openai/codex/blob/main/codex-rs/cli/src/login.rs).

## Uso

- Inicio del bloque: 2026-12-01T16:42:00Z.
- Cierre del bloque: $(date -u +%FT%TZ).
- Cliente: Codex. Contadores de tokens atribuibles y evidencia de archivo pendientes.
