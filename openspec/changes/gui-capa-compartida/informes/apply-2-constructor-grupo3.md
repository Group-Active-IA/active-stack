# Informe: apply 2, constructor (grupo 3)

Autor: subagente constructor (Claude Code, 2026-12-01). Change `gui-capa-compartida` (GUI-03),
governance MEDIO (`internal/app` cae en `agents, harness/*` → MEDIO; el proposal no lo sube a
ALTO porque este grupo no toca `backup`, `filemerge`, `pipeline`, `install` ni `uninstall` en
producción, solo crea un paquete nuevo). Rama `ui03-gui-capa-compartida-UI`. **Alcance de la
tanda: tareas 3.1 a 3.4 de `tasks.md`.** No se tocó el grupo 4 en adelante, ni los dos archivos
`*golden*_test.go` de `cmd/active-stack/headless/` (congelados, gate 8.3), ni código de producción
existente fuera de `internal/app/`.

## Resultado

- **SHA del commit local del grupo 3:
  `2b4567dba0d7b7d57a092fd4669f4d3515a65df8` (`2b4567d`).** 3 archivos:
  `internal/app/deps_test.go`, `internal/app/doc.go`, `ARCHITECTURE.md`. Sin push, sin PR.
  Mensaje conventional commit en español, sin atribución de coautoría a la IA (convención de
  este repo; ver el commit `6039e4b` como ejemplo).
- `git diff --stat 2b4567d~1 2b4567d` → los 3 archivos de arriba únicamente.
- Tareas marcadas en este informe como completas: 3.1, 3.2, 3.3, 3.4. **No edité `tasks.md`**
  (queda para el responsable, junto con la evidencia).

## 3.1 — `internal/app/deps_test.go` (RED)

Archivo: `internal/app/deps_test.go`.

- `forbiddenImports(deps []string) []string`: función pura, compara por segmento completo de ruta
  contra `cmd/active-stack`, `cmd/active-stack/headless`, `internal/tui`, `internal/gui` (igualdad
  exacta o prefijo seguido de `"/"`).
- `TestForbiddenImports_DetectsFakeList`: lista falsa con los 4 prefijos prohibidos (más un
  subpaquete de cada uno) y, a propósito, `internal/tuiextra` (que comparte el texto de prefijo
  con `internal/tui` sin ser un segmento propio). Afirma que el resultado incluye los 7 imports
  prohibidos y **no** incluye `internal/tuiextra` ni los paquetes sanos.
- `TestForbiddenImports_EmptyOnCleanFakeList`: lista falsa sin ningún import prohibido (incluido
  `internal/tuiextra`) → resultado vacío.
- `TestAppPackageHasNoForbiddenImports`: la prueba real. Usa `exec.LookPath("go")` y hace
  `t.Skipf(...)` con mensaje si no lo encuentra; si lo encuentra, corre
  `go list -deps -f '{{.ImportPath}}' .` (sin `-test`, cwd = paquete `internal/app` por defecto de
  `go test`) y aplica `forbiddenImports` sobre la salida.

Como `forbiddenImports` vive en el propio archivo de prueba (no hay implementación de producción
que mover), el "RED que demuestra el fallo" pedido por la tarea es la demostración sobre listas
falsas (`TestForbiddenImports_DetectsFakeList`), no un estado de compilación roto: hoy la
función y su prueba nacen juntas, correctas, y la prueba falsa es la que prueba que el detector
funciona. No había ningún `internal/app` antes de este grupo, así que no hay "antes" que falle
por falta de implementación — el `go list -deps` real pasa desde el primer commit porque
`doc.go` (3.2) se escribió respetando la regla.

Evidencia de la corrida (antes y después de agregar `doc.go`, ambas en verde; comando exacto):

```
$ go test ./internal/app/... -v
=== RUN   TestForbiddenImports_DetectsFakeList
--- PASS: TestForbiddenImports_DetectsFakeList (0.00s)
=== RUN   TestForbiddenImports_EmptyOnCleanFakeList
--- PASS: TestForbiddenImports_EmptyOnCleanFakeList (0.00s)
=== RUN   TestAppPackageHasNoForbiddenImports
--- PASS: TestAppPackageHasNoForbiddenImports (1.72s)
PASS
ok  	github.com/Group-Active-IA/active-stack/internal/app	2.960s
```

Sensibilidad demostrada con la propia arquitectura de la prueba: `TestForbiddenImports_
DetectsFakeList` ya es, en sí misma, la prueba de que el detector marca cada prefijo prohibido
sobre datos fabricados (no se mutó código de producción para esto porque no hay ninguno que
mutar sobre este punto: romper la regla significaría agregar un import real prohibido a
`doc.go`, lo que a propósito no se hizo).

## 3.2 — `internal/app/doc.go`

Archivo: `internal/app/doc.go`. Contiene:

- El comentario de paquete (doc comment) con la regla de dependencia de un solo sentido, citando
  los mismos cuatro prefijos de `deps_test.go` y el mecanismo de verificación
  (`TestAppPackageHasNoForbiddenImports`).
- El listado de las 10 operaciones previstas (de `design.md` D3): `DetectAgents`, `DetectMachine`,
  `InstallOptions`, `UninstallOptions`, `ListStarters`, `ResolveStarterInstall`, `ListBackups`,
  `BackupAction`, `Install`, `Uninstall`.
- Tipos base sin lógica real:
  - `Observer` (interfaz, `OnProgress(pipeline.ProgressEvent)`).
  - `DownloadObserver` (interfaz opcional, `OnDownload(install.DownloadEvent)`).
  - `StepRef{Stage, ID string}`.
  - `BackupListError{Err error}` con `Error()` (mensaje `"list backups: %v"`, D8) y `Unwrap()`.
  - `ErrBackupNotFound`, `ErrUnknownBackupAction` (sentinels con `errors.New`, D8).

Importa `internal/install` (por `install.DownloadEvent`) e `internal/pipeline` (por
`pipeline.ProgressEvent`), ambos permitidos por la regla de D1. No importa nada del motor que no
use todavía (no agregué `model`, `uninstall`, `backup`, `system`, `verify` ni `i18n` porque
`doc.go` no los necesita aún; entran con las operaciones reales en los grupos 4 y 5).

Evidencia:

```
$ go vet ./internal/app/...
(sin salida, exit 0)
```

## 3.3 — `ARCHITECTURE.md`

- **§1.2** ("Interfaz visual: ampliación del alcance"): la línea `Rutas: cmd/active-stack/gui.go,
  internal/gui/, web/ y la capa compartida internal/app/.` se reemplazó por una tabla de 4 filas
  (`cmd/active-stack/gui.go`, `internal/gui/`, `web/`, `internal/app/`) con columnas Ruta / Qué es
  / Regla de dependencia, más un párrafo que aclara que `cmd/active-stack/headless/` consume
  `internal/app` de la misma manera (dependencia de un solo sentido).

  **JUICIO:** la tarea dice "tabla de rutas de paquetes, agregar fila para `internal/app/`", pero
  §1.2 no tenía ninguna tabla de rutas antes de este cambio (solo la tabla de Hitos A/B/C y una
  línea de prosa "Rutas: ..."). Interpreté la instrucción como pedir que esa línea de prosa se
  convierta en una tabla con una fila por ruta, en vez de buscar una tabla preexistente que no
  existe. Si el responsable quería una tabla distinta (p. ej. en otro documento), esto puede
  necesitar ajuste.

- **§5** ("Arquitectura del instalador"): agregué `app/` y `gui/` al bloque de estructura de
  paquetes (`[NEW]`, con una línea de descripción cada uno) y un párrafo nuevo después del
  bloque, antes de la sección 5.1, con la regla de dependencia de un solo sentido completa
  (mismos cuatro paquetes prohibidos, mecanismo de verificación, y la nota D10 de que
  `internal/tui` sigue importando `headless` por `ParsedUninstallFlags`, dependencia invertida ya
  existente y aceptada).

- Estilo e idioma: se mantuvo el español y el formato de tabla/código existente del resto del
  archivo (comillas de línea con backtick, `[NEW]`/`[PORT]`, enlaces relativos a `design.md`).

- Los paquetes que cita `doc.go` (`internal/{model,install,uninstall,backup,pipeline,system,
  verify,i18n}`, `cmd/active-stack`, `cmd/active-stack/headless`, `internal/tui`, `internal/gui`)
  son los mismos que cita el párrafo nuevo de `ARCHITECTURE.md` §5.

## 3.4 — Suites, diff de producción y commit

Comando exacto (idéntico al de la tarea 1.1):

```
$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/...
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	49.969s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	52.595s
ok  	github.com/Group-Active-IA/active-stack/internal/tui	9.153s
ok  	github.com/Group-Active-IA/active-stack/internal/install	26.678s
ok  	github.com/Group-Active-IA/active-stack/internal/uninstall	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/app	11.442s

$ go vet ./...
(sin salida, exit 0)
```

Diff de producción fuera de `internal/app/` desde el punto de retorno del grupo 0-2 (`6039e4b`):

```
$ git diff --stat 6039e4b HEAD -- cmd internal ':!*_test.go' ':!*/testdata/*' ':!internal/app/*'
 cmd/active-stack/gui.go                | 180 +++++++++++++++++++++++++++++++++
 cmd/active-stack/gui_browser.go        |  42 ++++++++
 cmd/active-stack/main.go               |   3 +
 internal/gui/server/access.go          | 104 +++++++++++++++++++
 internal/gui/server/assets/access.html |  13 +++
 internal/gui/server/assets/access.js   |  30 ++++++
 internal/gui/server/controls.go        | 111 ++++++++++++++++++++
 internal/gui/server/meta.go            |  11 ++
 internal/gui/server/page.go            |  45 +++++++++
 internal/gui/server/server.go          | 159 +++++++++++++++++++++++++++++
 internal/i18n/table_en.go              |  15 +++
 internal/i18n/table_es.go              |  15 +++
 12 files changed, 728 insertions(+)
```

**Esto NO es diff mío.** Antes de tocar nada confirmé con `git status --short` que los únicos
archivos sin commitear eran `ARCHITECTURE.md` (modificado por mí) y `internal/app/` (nuevo, mío);
los 12 archivos de arriba ya estaban integrados a la rama (GUI-02, merge `171c396` de
`origin/main-UI`, anterior a este grupo) y no forman parte de mi commit. El diff contra `6039e4b`
no es cero porque `6039e4b` es el punto de retorno de los grupos 0-2, anterior a ese merge de
GUI-02; no es una referencia "sin tocar producción desde ayer", es el ancestro de hace dos
checkpoints. El diff correcto para esta tanda es el de mi propio commit:

```
$ git diff --stat 2b4567d~1 2b4567d
 ARCHITECTURE.md             |  31 ++++++++-
 internal/app/deps_test.go   | 102 +++++++++++++++++++++++++
 internal/app/doc.go         | 100 ++++++++++++++++++++++++++
 3 files changed, 231 insertions(+), 2 deletions(-)
```

Fuera de `internal/app/` solo cambia `ARCHITECTURE.md` (documentación), ningún archivo de
`cmd/` o de `internal/{model,install,uninstall,backup,pipeline,system,verify,i18n,tui,gui}`.

**Commit local del grupo 3:**

```
$ git log --oneline -1
2b4567d feat(app): crear internal/app con la regla de dependencia verificada (GUI-03, grupo 3)
```

SHA completo:

```
$ git rev-parse HEAD
2b4567dba0d7b7d57a092fd4669f4d3515a65df8
```

Mensaje completo del commit (sin atribución de coautoría a la IA, en español, estilo
`6039e4b`):

```
feat(app): crear internal/app con la regla de dependencia verificada (GUI-03, grupo 3)

Paquete internal/app: deps_test.go fija forbiddenImports (comparacion por
segmento completo de ruta) con pruebas sobre listas falsas y una prueba real
con go list -deps -f '{{.ImportPath}}' . (sin -test), con t.Skip si falta el
binario go. doc.go documenta la regla de dependencia de un solo sentido y el
listado de operaciones previsto, y define los tipos base sin logica
(Observer, DownloadObserver, StepRef, BackupListError, ErrBackupNotFound,
ErrUnknownBackupAction). Actualiza ARCHITECTURE.md SS1.2 y SS5 con la tabla de
rutas y la regla de dependencia.
```

No se tocó `tasks.md` en este commit (3 archivos exactos, ver arriba).

## JUICIO

- `forbiddenImports` vive en `deps_test.go` como código de PRUEBA (`package app`, visible solo a
  las pruebas del paquete), no en `doc.go` ni en un archivo de producción aparte, porque la tarea
  3.1 lo pide explícitamente dentro de `deps_test.go` y la tarea 3.2 solo pide tipos base "sin
  lógica" en `doc.go`. Si en los grupos 4+ se necesitara esta función fuera de las pruebas (por
  ejemplo para un `go generate` o un check en CI separado de `go test`), habría que moverla a un
  archivo de producción; hoy no hace falta.
- `doc.go` importa `internal/pipeline` e `internal/install` porque `Observer` y `DownloadObserver`
  necesitan `pipeline.ProgressEvent` e `install.DownloadEvent` ya existentes; no inventé tipos
  nuevos para esto, usé los reales del motor.
- La tabla de §1.2 es una tabla nueva, no una fila agregada a una preexistente (ver nota en 3.3).
- No agregué ninguna prueba de sensibilidad "mutar y ver fallar" para 3.1/3.2 en el sentido de
  `apply-1-constructor.md` (mutar producción y ver qué golden rompe) porque este grupo no tiene
  goldens ni comportamiento observable todavía: son cimientos. La "demostración de fallo" pedida
  por la tarea 3.1 es la prueba sobre listas falsas, que ya está en el archivo y pasa.

## SUPUESTO

- Asumí que la gobernanza de este grupo es MEDIO (crear un paquete nuevo sin consumidores,
  `agents, harness/*` ≈ "paquete nuevo del motor compartido"), no ALTO: no toqué `backup`,
  `filemerge`, `pipeline`, `install` ni `uninstall` de producción, solo agregué dos archivos
  nuevos en un paquete que todavía no importa nadie. Si el responsable considera que
  `internal/app` ya es ALTO desde este grupo (por ser el futuro punto único de escritura sobre
  config de usuario), este grupo no cambió ningún comportamiento observable de todas formas.
- Interpreté "comando exacto de la tarea 1.1" como el comando literal que aparece en el texto de
  la tarea 3.4 (que coincide con el de 1.1), e incluí `./internal/app/...` como la propia tarea
  3.4 indica.
- No corrí las suites de Linux/WSL (el informe de apply-1 ya deja registrado que esto sigue sin
  verificar hasta la tarea 8.1); esta tanda se corrió solo en Windows, igual que la anterior.

## Fuentes

`openspec/changes/gui-capa-compartida/tasks.md` (preámbulo y grupo 3), `design.md` (D1, D3, D8,
D10), `ARCHITECTURE.md` (antes del cambio), `informes/apply-1-constructor.md` (formato y
convención de commit), `internal/pipeline/stages.go` (`ProgressEvent`), `internal/install/
types.go` (`DownloadEvent`), `go.mod` (módulo `github.com/Group-Active-IA/active-stack`).
