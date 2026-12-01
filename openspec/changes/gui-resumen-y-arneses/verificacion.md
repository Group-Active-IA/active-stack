# Evidencia GUI-13

- Producto: `414fd65`, sobre GUI-12 `72c907a`.
- Go aislado: `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./... -skip '^TestAddToUserPath$'`, `go vet ./...` y `go build -trimpath ./cmd/active-stack` pasaron.
- Web: typecheck, 101 pruebas y Vite build pasaron. OpenSpec estricto pasó.
- Git real: se compararon rama y cantidad de worktrees con `git branch --show-current` y `git worktree list --porcelain`.
- Seguridad: se rechaza la ruta directa en el endpoint, se exigen ambos factores, y un symlink de estado fuera de la carpeta no produce salida. Los datos proyectados omiten el contenido de las fuentes.
- [Verificación visual](mockups/verify/README.md) de ambas vistas a 1440 × 900 y 390 × 844.
- El caso de un worktree creado con Git y registrado aparte verifica que la vista detecta los metadatos enlazados y explica el límite de lectura sin usar sus destinos. El registro y la fundación se siguen leyendo dentro de la carpeta registrada.

## Uso

- Inicio: 2026-12-01T16:53:26Z.
- Cierre de implementación: $(date -u +%FT%TZ).
- Cliente: Codex. Contadores atribuibles pendientes.
