# apply-1 · verificación independiente del orquestador · gui-capa-compartida (grupos 0 a 2)

Fecha 2026-11-30, 21:17–21:20 (-03). Ejecutor: orquestador (Claude), a pedido del responsable ("verificá todo"). No reemplaza la revisión humana de la tarea 2.8 (Emiliano Caceres) ni al auditor del cierre.

## EVIDENCIA
- Rama `ui03-gui-capa-compartida-UI`; commits sobre `b2e49f8`: `abb34bd` (propuesta), `6039e4b` (82 goldens + 2 archivos de prueba, 84 archivos, +2143), `efac020` (evidencia). Árbol limpio salvo archivos ajenos sin trackear.
- `git merge-base HEAD origin/main-UI` = `b2e49f8`.
- Producción intacta: `git diff --stat b2e49f8 HEAD -- cmd internal ':!*_test.go' ':!*/testdata/*'` vacío.
- Paquetes ALTO, `internal/tui` e `installer/`: `git diff --stat b2e49f8 HEAD -- internal/backup internal/filemerge internal/pipeline internal/install internal/uninstall internal/tui installer` vacío.
- Goldens congelados: `git diff --stat 6039e4b -- cmd/active-stack/headless/testdata/contract` y los dos `*golden*_test.go` vacío.
- `gofmt -l` de los dos archivos nuevos: vacío. Sin líneas `Co-Authored-By` en `git log b2e49f8..HEAD`.
- `openspec validate gui-capa-compartida --strict`: válido. Tareas `[x]`: 16 (0.1 a 2.7).
- `go vet ./cmd/... ./internal/...`: sin salida.
- `go test -count=1 -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/...`: los cinco paquetes `ok` (21:17–21:19).
- `go test -count=2 -shuffle=on -run 'Contract|Golden' ./cmd/active-stack/headless/`: `ok`.
- Sensibilidad propia: se alteró el primer `"` de `testdata/contract/backups_list_only_uninstall_en.golden` → `--- FAIL: TestContractWindowsBackupsList`; restaurado, `git status` del directorio vacío.

## JUICIO
Las afirmaciones del constructor sobre producción intacta, goldens congelados, suites en verde y sensibilidad se reproducen. Confianza alta en Windows. Linux sigue sin verificar (no hay CI ni WSL con Go en esta máquina).

## SUPOSICIÓN
No se revisó el contenido de cada uno de los 82 goldens ni la adecuación de las normalizaciones; eso es objeto de la revisión humana 2.8.
