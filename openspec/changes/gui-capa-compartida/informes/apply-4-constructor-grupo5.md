# Apply 4 — Constructor, grupo 5 (Backups)

Rama `ui03-gui-capa-compartida-UI`, HEAD inicial `c34972c` (cierre del grupo 4). Alcance: tareas
5.1, 5.1-bis y 5.2 (incluidas), 5.3 de `tasks.md`. No se tocó `tasks.md` ni ClickUp/GitHub.

## 5.1 — `app.ListBackups` y `app.BackupAction` (RED/GREEN)

RED registrado antes de implementar:

```
go test ./internal/app/...
# github.com/Group-Active-IA/active-stack/internal/app [...test]
internal\app\backups_test.go:42:14: undefined: ListBackups
...
internal\app\backups_test.go:270:12: undefined: BackupAction
FAIL
```

Implementado `internal/app/backups.go`:

- `backupSlots = []string{"install", "uninstall"}` (movido literal de
  `headless.windowsBackupSlots`).
- `BackupInfo` (sin etiquetas JSON): `ID`, `CreatedAt time.Time`, `Source` (localizado),
  `Description`, `FileCount`, `Pinned`, `Compressed`, `DisplayLabel`, `ManifestPath` (separador
  nativo del SO, SIN normalizar — ver 5.1-bis).
- `ListBackups(homeDir, lang) ([]BackupInfo, error)`: lee las ranuras fijas, omite las ausentes,
  localiza `Source` con `localizedBackupSource` (movida literal), devuelve el error CRUDO de
  lectura (sin envolver en `*BackupListError`: ver JUICIO abajo).
- `readBackupSlots` y `findBackupManifest`: movidos literal de
  `readWindowsBackupSlots`/`findWindowsBackupManifest`.
- `BackupAction(homeDir, action, id, description) error`: busca el id entre las ranuras; si falla
  la lectura devuelve `&BackupListError{Err: err}`; si no encuentra el id devuelve
  `ErrBackupNotFound` (gana sobre acción desconocida porque el chequeo de id corre primero, igual
  que `windows_backups_action.go:24-33`); si la acción no es `restore|delete|rename` devuelve
  `ErrUnknownBackupAction`; en los tres casos conocidos devuelve el error CRUDO de
  `RestoreService{}.Restore` / `DeleteBackup` / `RenameBackup` (nil si la acción tuvo éxito).

Pruebas RED→GREEN en `internal/app/backups_test.go` (ranuras fabricadas solo con la API pública de
`internal/backup`, igual que los tests preexistentes de `headless`): almacén vacío, ranura ausente
omitida sin error, directorio interno (`sdd-orchestrator-claude`) que no aparece, manifiesto
ilegible (`{` malformado) para `ListBackups` y para `BackupAction`, localización con respaldo
crudo, campos y `manifest_path`, las tres acciones (restore con efecto real en disco verificado,
delete con `os.Stat` tras borrar, rename con `ReadManifest` tras renombrar), id inexistente gana
sobre las cuatro variantes de acción (incluida una acción bogus), acción desconocida con id
conocido.

**JUICIO:** `ListBackups` devuelve el error de `readBackupSlots` SIN envolver en
`*BackupListError`. Verifiqué en `windows_dispatch.go:330-333` que `RunWindowsBackupsList` hoy
hace `fmt.Fprintf(w, "error: %v\n", err)` sin el prefijo `"list backups: "` — ese prefijo es
exclusivo de la ruta de `BackupAction` (`windows_backups_action.go:27`, antes del move). Envolver
en `ListBackups` habría cambiado ese mensaje. Hay un test explícito
(`TestListBackups_UnreadableManifest`) que afirma que el error NO es `*BackupListError`.

## 5.1-bis — aserción del separador crudo de `manifest_path` en Windows (deuda de la nota 1, checkpoint 2.8)

Agregada en una prueba NUEVA (no en ningún golden ni archivo `*golden*_test.go`):
`TestListBackups_ManifestPathRawSeparatorOnWindows` en `internal/app/backups_test.go`, con
`if runtime.GOOS != "windows" { t.Skip(...) }`. Afirma que `BackupInfo.ManifestPath` contiene un
`\` crudo y que es exactamente igual a `filepath.Join(m.RootDir, backup.ManifestFilename)` (sin
normalizar), para que un cambio futuro de separador en el move se note incluso aunque el golden
normalizado no lo detecte. Corrida en esta máquina (Windows):

```
go test ./internal/app/... -run TestListBackups_ManifestPathRawSeparatorOnWindows -v
=== RUN   TestListBackups_ManifestPathRawSeparatorOnWindows
--- PASS: TestListBackups_ManifestPathRawSeparatorOnWindows (0.02s)
PASS
```

No se tocó el normalizador de los goldens existentes (`cmd/active-stack/headless/
windows_contract_golden_test.go`) ni ningún golden.

## 5.2 — `RunWindowsBackupsList` / `RunWindowsBackupsAction` delegan

- `cmd/active-stack/headless/windows_backups.go`: `RunWindowsBackupsList` ahora llama a
  `app.ListBackups(homeDir, lang)` y mapea a `windowsBackupEntry` campo a campo (mismo orden,
  mismas etiquetas JSON; `CreatedAt.UTC().Format(time.RFC3339)` se conserva en `headless`, igual
  que antes). `windowsBackupSlots`, `readWindowsBackupSlots` y `localizedBackupSource` se
  eliminaron de `headless` (movidos a `app`, confirmado sin otras referencias por `go vet`/build).
- `cmd/active-stack/headless/windows_backups_action.go`: `RunWindowsBackupsAction` llama a
  `app.BackupAction` y reconstruye los mensajes exactos con un `switch` sobre
  `errors.As(err, &listErr)` / `errors.Is(err, app.ErrBackupNotFound)` /
  `errors.Is(err, app.ErrUnknownBackupAction)` / error crudo por defecto, y
  `windowsBackupActionSuccessMessage(action)` para las tres frases de éxito
  (`"Backup restored successfully."`, `"Backup deleted successfully."`,
  `"Backup renamed successfully."`). `findWindowsBackupManifest` se eliminó de `headless`.

Goldens de 1.4 y 1.5 (`backups_list_*`, `backups_action_*`) y los tests preexistentes
`windows_backups_test.go` / `windows_backups_action_test.go` pasan SIN editarse (ver evidencia de
corrida abajo).

## 5.3 — `internal/backup` de solo lectura; corridas; commit

```
git diff --stat b2e49f8 -- internal/backup
```
→ salida vacía (sin cambios en `internal/backup`, gobernanza ALTO intacto).

Corridas finales (Windows, `-count=1`):

```
go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/... -count=1
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	43.508s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	44.175s
ok  	github.com/Group-Active-IA/active-stack/internal/tui	4.907s
ok  	github.com/Group-Active-IA/active-stack/internal/install	23.623s
ok  	github.com/Group-Active-IA/active-stack/internal/uninstall	18.050s
ok  	github.com/Group-Active-IA/active-stack/internal/app	6.559s

go vet ./...
(sin salida)
```

Diffs de confirmación antes del commit:

```
git diff --stat HEAD -- cmd/active-stack/headless/testdata/contract '*golden*_test.go'
(vacío)

git diff --stat HEAD -- cmd/active-stack/headless/windows_backups_test.go cmd/active-stack/headless/windows_backups_action_test.go
(vacío)
```

Ningún golden ni prueba preexistente cambió. Los únicos archivos tocados fueron:
`internal/app/backups.go` (nuevo), `internal/app/backups_test.go` (nuevo),
`cmd/active-stack/headless/windows_backups.go` (modificado),
`cmd/active-stack/headless/windows_backups_action.go` (modificado).

**Commit local del grupo 5: `863d3cd`** (`feat(app): mover backups y su accion a internal/app
(GUI-03, grupo 5)`), sobre la base `c34972c` (cierre del grupo 4), sin push, sin atribución de
coautoría a la IA. 4 archivos, 550 inserciones, 122 eliminaciones.

## Pendiente / dudoso

Nada quedó bloqueado en esta tanda. No se corrió `openspec validate` (fuera de alcance, tarea 8.4)
ni se tocó `tasks.md`. El archivo `docs/research/gui-pwa-agentes-2026-11-30.md`,
`eval/baseline/clauderun/` y `revision-pr8-claude-native-opsx.md` quedaron sin agregar al commit
porque no son del alcance de esta tanda (ya estaban como `??` al empezar).
