# Verificación parcial de GUI-05

Fecha: 2026-12-01. Base: main-UI en `4b63a28`. Plataforma local: darwin/amd64.

- `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./web/... ./internal/gui/... ./cmd/active-stack -skip '^TestAddToUserPath$'` pasó con configuración temporal.
- `go vet ./web/... ./internal/gui/... ./cmd/active-stack` pasó.
- `npm run typecheck` y `npm run build` pasaron. El ZIP de 166.439 bytes fue idéntico al compilar con `TZ=UTC` y `TZ=America/Argentina/Mendoza`.
- El binario local compilado con `go build -trimpath ./cmd/active-stack` entregó el catálogo de 55 arneses y 5 starters, el índice y el JavaScript y CSS del índice desde un directorio sin `web/dist`. Chromium completó el canje, borró el código de la URL y renderizó React con recursos del mismo origen.
- Dos binarios locales compilados con los mismos parámetros, con y sin ZIP embebido, pesaron 17.202.144 y 17.034.208 bytes. El incremento observado fue 167.936 bytes. La prueba usó la interfaz existente de GUI-04.
- `openspec validate gui-catalogo-y-registro --strict` pasó.
- Pendiente: aprobación de mockups, integración de Catálogo en la interfaz y prueba 4 con el artefacto generado en GitHub Actions. Repetir la medición sobre el frontend final.

## Tiempo y uso

- Inicio de trabajo técnico: 2026-12-01T15:57:09Z.
- Cierre del bloque de proveedor, rutas y empaquetado: $(date -u +%FT%TZ).
- Cliente: Codex. Contadores de tokens atribuibles a la rama: pendientes de recuperar. La evidencia de archivo de OpenSpec sigue pendiente.
