# Apply-10 — Constructor: seam BuildPlan simétrico en UninstallRequest

## Tarea

Agregar a `app.Uninstall` un seam `BuildPlanFn` equivalente al que ya tiene
`Install`, para poder espiar la construcción completa del `uninstall.Options`
(JUICIO pendiente registrado en `informes/apply-9-constructor-fixes-auditoria.md`,
tarea 3, sobre el hallazgo I2 de `informes/apply-8-auditoria-opus.md`).

## Cambios

- `internal/app/uninstall.go`:
  - Nuevo campo `UninstallRequest.BuildPlan func(cat uninstall.Catalog, intent
    uninstall.Intent, opts uninstall.Options) (uninstall.Plan, error)`, mismo
    patrón de nombre y forma que `InstallRequest.BuildPlan`.
  - `Uninstall` ahora resuelve `buildPlanFn := in.BuildPlan`, default
    `uninstall.BuildPlan` si es `nil`, y llama `buildPlanFn(cat, in.Intent,
    opts)` en vez de llamar directo a `uninstall.BuildPlan`.
- `internal/app/field_mapping_test.go`:
  - Se reemplazó `TestUninstall_MapsHomeDirAndRegistryToOptions` (que solo
    afirmaba `HomeDir` vía un adaptador espía, más las aserciones indirectas
    de otras pruebas) por `TestUninstall_MapsEveryRequestFieldToOptions`,
    simétrica a `TestInstall_MapsEveryRequestFieldToOptions`: construye un
    `UninstallRequest` con **todos** los campos que viajan a
    `uninstall.Options` (`HomeDir`, `Registry` vía el `reg` pasado a
    `Uninstall`, `OnProgress` vía el `Observer`, `RestoreManifest`,
    `OverwriteEdited`) en valores distintos de cero/distinguibles, usa
    `spyBuildPlan` para capturar el `uninstall.Options` real recibido, y
    afirma cada campo contra el valor esperado.
  - Se eliminó el tipo `homeDirCapturingAdapter` (quedó sin uso: la nueva
    prueba ya no necesita el adaptador espía porque captura `opts`
    directamente).
  - No se tocaron `uninstall_test.go` ni ningún golden.

## Verificación

```
go vet ./...                                                   -> sin salida (OK)
go test -skip 'TestAddToUserPath' ./cmd/active-stack/... \
  ./internal/tui/... ./internal/install/... ./internal/uninstall/... \
  ./internal/app/... -count=1
  ok  cmd/active-stack
  ok  cmd/active-stack/headless
  ok  internal/tui
  ok  internal/install
  ok  internal/uninstall
  ok  internal/app
```

### Prueba de sensibilidad

Se comentó temporalmente el mapeo de `OverwriteEdited` en `internal/app/uninstall.go`
(`OverwriteEdited: in.OverwriteEdited` -> `OverwriteEdited: false, // TEMP...`):

```
go test ./internal/app/... -run TestUninstall_MapsEveryRequestFieldToOptions -v -count=1
=== RUN   TestUninstall_MapsEveryRequestFieldToOptions
    field_mapping_test.go:203: opts.OverwriteEdited = false, want true
--- FAIL: TestUninstall_MapsEveryRequestFieldToOptions (0.00s)
FAIL
```

La prueba detecta correctamente el mapeo roto. Se revirtió el cambio temporal
y se corrió de nuevo `go vet ./...` y la batería completa de tests indicada
arriba: todo OK (ver salida de verificación).

## Commit

```
95d6993 feat(app): agregar seam BuildPlan a UninstallRequest para espiar el mapeo completo
```

Archivos: `internal/app/uninstall.go`, `internal/app/field_mapping_test.go`.
Sin coautoría, sin mención a Claude/IA. No se tocó ningún golden.

## JUICIO

- El seam se nombró `BuildPlan` (no `BuildPlanFn`) para igualar exactamente
  el nombre de campo que ya usa `InstallRequest.BuildPlan` — mantiene la
  simetría pedida en la consigna por sobre un nombre "más explícito".
- `homeDirCapturingAdapter` se eliminó porque quedó sin ningún uso tras el
  reemplazo de la prueba; no se dejó como código muerto.
- No se tocó `headless` ni ningún otro caller de `app.Uninstall`: ninguno
  pasaba antes un `BuildPlan`, así que el campo nuevo queda en `nil` para
  ellos y el comportamiento de producción no cambia (default a
  `uninstall.BuildPlan`, igual que antes).
- Ningún otro JUICIO pendiente de esta tarea.
