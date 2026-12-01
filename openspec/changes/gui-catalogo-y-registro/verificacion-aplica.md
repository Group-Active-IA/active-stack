# Verificación parcial de GUI-05

Fecha: 2026-12-01. Base: main-UI en `4b63a28`. Plataforma local: darwin/amd64.

- `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./web/... ./internal/gui/... ./cmd/active-stack -skip '^TestAddToUserPath$'` pasó con configuración temporal.
- `go vet ./web/... ./internal/gui/... ./cmd/active-stack` pasó.
- `npm run typecheck` y `npm run build` pasaron. El ZIP de 166.439 bytes fue idéntico al compilar con `TZ=UTC` y `TZ=America/Argentina/Mendoza`.
- El binario local compilado con `go build -trimpath ./cmd/active-stack` entregó el catálogo de 55 arneses y 5 starters, el índice y el JavaScript y CSS del índice desde un directorio sin `web/dist`. Chromium completó el canje, borró el código de la URL y renderizó React con recursos del mismo origen.
- Dos binarios locales compilados con los mismos parámetros, con y sin ZIP embebido, pesaron 17.202.144 y 17.034.208 bytes. El incremento observado fue 167.936 bytes. La prueba usó la interfaz existente de GUI-04.
- `openspec validate gui-catalogo-y-registro --strict` pasó.
- El [workflow release #46687179176](https://github.com/Group-Active-IA/active-stack/actions/runs/46687179176) compiló el commit `3f72099` sin publicar un release. Los seis checksums del artefacto coincidieron después de normalizar los finales de línea de Windows. Desde una carpeta vacía, ejecuté `active-stack_darwin_amd64 gui --no-open` con HOME aislado y comprobé el canje, el índice compilado, JS y CSS embebidos, 55 arneses y 5 starters. El binario de release mide 16.174.720 bytes y su SHA-256 es `f0663b1606910a7d74b2f6dee0d8038340c9e8965f29239c6c093fe10dd47c4a`.
- Pendiente: aprobación de mockups e integración visual. Repetir la prueba de release y medir el delta sobre el frontend final.

## Tiempo y uso

- Inicio de trabajo técnico: 2026-12-01T15:57:09Z.
- Cierre del bloque de proveedor, rutas y empaquetado: 2026-12-01T16:06:38Z como límite superior, correspondiente al inicio del job de release sobre el commit del bloque.
- Cliente: Codex. Contadores de tokens atribuibles a la rama: pendientes de recuperar. La evidencia de archivo de OpenSpec sigue pendiente.

## Catálogo aprobado y verificado

- Código integrado: `09e35a3`. Capturas verificadas en [390 × 844 y 1440 × 900](mockups/verify/README.md).
- Pasaron `npm run typecheck`, `npm test` (91 pruebas), `npm run build`, `go vet ./...` y `go build -trimpath ./cmd/active-stack`.
- Pasó `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./... -skip '^TestAddToUserPath$'` con configuración temporal. La exclusión local está cubierta por la CI de Windows.
- El catálogo cargó sus 60 entradas y filtró por tipo en Chromium. La CI y la comprobación del artefacto final se registran por separado.
- Intervalo de integración visual: 2026-12-01T16:31:13Z hasta la verificación de este bloque. Los tokens atribuibles siguen pendientes.

## Prueba 4 con el artefacto oficial

- [Workflow de release `46692830354`](https://github.com/Group-Active-IA/active-stack/actions/runs/46692830354): `success`, sobre el código `09e35a3`, sin publicar un release.
- El artefacto descargado pasó las seis comprobaciones del archivo SHA256SUMS. El ejecutable oficial darwin/amd64 ocupa 16.178.816 bytes y su SHA256 es `3f7bb066511491c8ec8166df53b393d2eb2ed69d16a9850f941b007acdd0d552`.
- El ejecutable oficial, desde un directorio y HOME temporales sin `web/dist`, completó el canje y sirvió el HTML compilado, los recursos JS/CSS y el JSON con 55 arneses y 5 starters.
- Cada pareja local se compiló desde el mismo código con `-trimpath` y versión `v0.0.0`, con y sin el ZIP embebido. Los cuatro destinos de release quedan por debajo del tope de 300.000 bytes.

| Destino | Con frontend (bytes) | Sin frontend (bytes) | Incremento (bytes) |
|---|---:|---:|---:|
| Windows amd64 | 17.338.880 | 17.169.408 | 169.472 |
| Linux amd64 | 16.950.264 | 16.778.144 | 172.120 |
| macOS amd64 | 17.206.288 | 17.034.240 | 172.048 |
| macOS arm64 | 16.057.138 | 15.875.506 | 181.632 |

Se ejecutó el artefacto oficial macOS amd64. Para los otros destinos se verificaron la compilación cruzada, la integridad de los artefactos oficiales y el incremento de tamaño. La prueba de ejecución de sus artefactos oficiales queda NO VERIFICADA.
