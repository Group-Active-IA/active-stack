# Informe: apply final, verificación y gates (grupo 8)

Autor: orquestador (Claude Code, 2026-12-01). Change `gui-capa-compartida` (GUI-03),
governance MEDIO con gates ALTO-adyacentes. Rama `ui03-gui-capa-compartida-UI`. HEAD
en `3c56ad2` (cierre del grupo 7) al empezar este informe.

## 8.1 Suites completas y go vet

- `go test -skip 'TestAddToUserPath' ./... -count=1` → **todos los paquetes `ok`**,
  exit 0 (incluye `internal/app`, `internal/backup`, `internal/gui/server`, `eval/...`,
  todos los paquetes del repo). Corrida completa en Windows.
- `go vet ./...` → sin salida, exit 0.
- **Linux/WSL: sin verificar.** Solo hay un distro WSL disponible (`docker-desktop`,
  el interno de Docker Desktop) y no tiene Go instalado (`which go` → not found). No
  existe CI de pruebas en este repo: el único workflow (`release.yml`) corre en
  `windows-latest`. Coincide con lo ya registrado en la verificación de GUI-02. Queda
  como punto para la revisión de Emiliano o para correrse manualmente antes del PR si
  alguien tiene un entorno Linux con Go 1.26 a mano.

## 8.2 Gate ALTO contra la base fija

- `git diff --stat b2e49f8 -- internal/backup internal/filemerge internal/pipeline internal/install internal/uninstall` → **vacío.**
- `git diff --stat b2e49f8 -- internal/tui cmd/active-stack/*.go installer` → **NO vacío**
  a primera vista (`cmd/active-stack/gui.go`, `gui_browser.go`, `gui_test.go`, `main.go`),
  pero ese contenido es enteramente de **GUI-02**, que entró por el merge de `main-UI`
  en `171c396` (antes de que empezara el trabajo propio de este change sobre `internal/app`).
  Confirmado con `git diff --stat 171c396 -- internal/tui cmd/active-stack/*.go installer`
  → **vacío**. El trabajo propio de GUI-03 no toca ninguno de esos paquetes.

## 8.3 Gate de inmutabilidad

- `git diff --stat 6039e4b -- cmd/active-stack/headless/testdata/contract '*golden*_test.go'`
  → **vacío.** Los 82 goldens y los 2 archivos `*golden*_test.go` siguen bit a bit iguales
  al punto de retorno de los grupos 0-2.
- `git diff b2e49f8 -- '*_test.go'` lista 15 archivos; los 15 son **archivos nuevos**
  (confirmado con `git cat-file -e b2e49f8:<archivo>`, ninguno existía antes): 4 de GUI-02
  (`gui_test.go`, 4 en `internal/gui/server/`) y 11 propios de GUI-03 (los 2 golden test de
  `headless`, `windows_two_consumers_test.go`, y los 7 `_test.go` de `internal/app/`).
  Ninguna aserción preexistente fue modificada ni borrada.

## 8.4 Validación de OpenSpec

`openspec validate gui-capa-compartida --strict` → **"Change 'gui-capa-compartida' is valid"**.

## 8.5 Cierre: SHA por grupo, RED de cada grupo, sensibilidad, tiempo y costo

### SHA por grupo (rama `ui03-gui-capa-compartida-UI`)

| Grupo | Commit de código | Commit de evidencia/docs |
|---|---|---|
| 0-2 (propuesta + caracterización) | `6039e4b` | `efac020`, `55df560` |
| Checkpoint 2.8 (Emiliano) | — | `da96fd1` |
| 3 (`internal/app` + regla de dependencia) | `2b4567d` | `eab15a1` |
| 4 (lecturas puras: agentes, opciones, starters) | `2a6b1cf` | `c34972c` |
| 5 (backups) | `863d3cd` | `0396865` |
| 6 (instalación) | `c23f541` | `c0baca4` |
| Checkpoint 6.5 (Emiliano) | — | `18f15a9` |
| 7 (desinstalación) | `7c32257` | `3c56ad2` |
| 8 (verificación final, este informe) | — | (siguiente commit) |

Base fija de toda la ficha: `b2e49f8`. Punto de retorno e inmutabilidad de los goldens:
`6039e4b` (sin cambios en ningún punto posterior).

### RED de cada grupo (resumen; detalle completo en el informe de cada grupo)

- Grupo 3: `go vet` falla con `undefined: ...` antes de crear `internal/app/doc.go`.
- Grupo 4: pruebas de `internal/app` fallan por símbolos indefinidos antes de mover
  `DetectAgents`/`InstallOptions`/`UninstallOptions`/`StarterCatalog`.
- Grupo 5: `internal/app/backups_test.go` falla (`undefined: ListBackups`/`BackupAction`)
  antes de implementar.
- Grupo 6: `go vet` falla con `undefined: InstallRequest` antes de crear `install.go`;
  un bug propio del constructor (falta `Target: params.Target`) fue detectado por dos
  tests preexistentes sin editar y corregido en la misma tanda.
- Grupo 7: pruebas RED de `internal/app/uninstall_test.go` antes de mover la lógica
  real desde `uninstall_executor.go`.

### Pruebas de sensibilidad por familia de golden (grupos 0-2, registradas en `tasks.md`)

options, uninstall-options, starters list, backups list, backups action, detect (forma),
detect (dependencias), install Windows, install texto, OnSuccess con buffer, starters
install, uninstall texto, uninstall Windows, restore Windows, restore texto — las 15
familias, cada una con un byte alterado y restaurado, cada una hizo fallar la prueba
correspondiente. Detalle en `informes/apply-1-constructor.md`.

### Tiempo y tokens (grupos 3 a 7, subagentes constructor)

| Grupo | Tokens del subagente | Duración |
|---|---|---|
| 3 | 134.888 | ~6,8 min |
| 4 | 222.935 | ~19,1 min |
| 5 | 155.672 | ~5,1 min |
| 6 | 183.149 | ~10,4 min |
| 7 | 178.227 | ~9,5 min |
| **Total grupos 3-7** | **~874.871** | **~51 min** |

Grupos 0-2 (constructor, sesión anterior): ~30 min (20:20 a 20:50), sin medición de
tokens disponible en ese momento. Checkpoints 2.8 y 6.5: tiempo de espera de la
revisión de Emiliano, no cómputo (no se cuenta acá). Verificación independiente del
orquestador en cada grupo: no medida por separado, del orden de minutos por grupo.

Costo: no calculado en moneda; el responsable usa un plan Claude Pro/Max, sin costo
marginal por token en esta sesión.

## Resultado

Grupo 8 cerrado. Gates 8.1 (Windows completo en verde; Linux sin verificar, registrado),
8.2 (ALTO intacto), 8.3 (inmutabilidad de goldens y pruebas intacta) y 8.4 (OpenSpec
válido) pasan. Queda pendiente, fuera de este grupo (ver "Workflow follow-up" de
`tasks.md`): la auditoría (Opus, apply mode (b) elegido por el responsable), abrir el
PR a `main-UI`, actualizar `knowledge-base/entrega/GUI-03.md` y `CHANGES.md`, abrir el
change propio en `main` para el defecto de `restore`, y archivar el change.
