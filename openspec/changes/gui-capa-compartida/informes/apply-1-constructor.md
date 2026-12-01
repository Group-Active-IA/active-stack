# Informe: apply 1, constructor (grupos 0, 1 y 2)

Autor: subagente constructor (Claude Code, 2026-11-30, 20:20 a 20:50). Change `gui-capa-compartida`
(GUI-03), governance MEDIO. Rama `ui03-gui-capa-compartida-UI`, partida de `abb34bd` sobre la base
fija `b2e49f8`. **Alcance de la tanda:** tareas 0.1 a 2.7. La **2.8 (checkpoint de Emiliano Caceres)
queda abierta** y no se empezo el grupo 3. Solo pruebas: ningun archivo de produccion cambio.

## Resultado

- **SHA del commit local de los grupos 0 a 2 (punto de retorno e inmutabilidad):
  `6039e4b6681e3294b12aa24e15b5a87eb05a3dec`** (`6039e4b`), 84 archivos: 82 goldens y 2 archivos de
  prueba. Sin push, sin PR. Mensaje conventional commit en español, sin atribucion de coautoria.
- `git diff --stat b2e49f8 HEAD -- cmd internal ':!*_test.go' ':!*/testdata/*'` -> vacio.
- Este informe y la evidencia de `tasks.md` van en un commit aparte de documentacion (no pueden
  vivir dentro del commit cuyo SHA registran); el SHA de referencia sigue siendo `6039e4b`.
- Tareas marcadas `[x]` con evidencia: 0.1, 0.2, 1.1 a 1.7, 2.1 a 2.7. Sin marcar: 2.8 y todo lo posterior.

## Resultado de 0.2 y comando exacto de las corridas

Ninguna prueba de `package main` llega a la autoinstalacion que escribe el PATH de usuario (detalle en
la tarea 0.2 de `tasks.md`). Punto delicado: `selfInstallStep.Run` salta los binarios `*.test` solo
cuando `SelfInstallBinaryPath == ""`; `main.go:227` y `windows_dispatch.go:113` fijan
`BinaryPath = os.Executable()` y asi esquivan esa guarda, pero ninguna prueba de `package main` llama
a `runInstall` ni ejecuta un `install` sin `--dry-run`. Por eso el alcance incluye `./cmd/active-stack`:

```
go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/...
go vet ./...
```

Linea base (20:22): cmd/active-stack 21.8s, headless 17.4s, tui 2.7s, install 10.5s, uninstall 7.7s, todo `ok`.
Cierre (20:39 a 20:40): los mismos cinco paquetes `ok` con `-count=1`; `go vet ./...` sin salida.
Para 8.1 queda pendiente decidir si `internal/system` e `internal/harness/external` entran en la
corrida completa (el `-skip` cubre `TestAddToUserPath*`; `external` tiene `TestMain` hermetico).

## Archivos creados

- `cmd/active-stack/headless/windows_contract_golden_test.go` (`package headless`): bandera `-update`,
  normalizador, su prueba de unidad, catalogo y registros falsos, y los goldens de lectura
  (options, uninstall-options, starters list, backups list y acciones, detect en tres piezas).
- `cmd/active-stack/headless/windows_contract_flows_golden_test.go` (`package headless`): flujos
  `windows install`, `windows starters install`, `RunHeadless`, `RunHeadlessUninstall`,
  `windows uninstall`, el caso `restore` y las pruebas de seguridad ALTO-adyacentes.
- `cmd/active-stack/headless/testdata/contract/*.golden`: 82 goldens (lista y hashes al final).

Familias: options (4 conjuntos de agentes x en/es = 8), uninstall-options (3), starters list (4),
backups list (6), backups action (11), detect (1 de forma vacia + 3 de agentes + 4 de dependencias + 1 de sobre = 9), install Windows (10), install texto (9
incluido `on_success_sees_buffer`), starters install (3), uninstall texto (10), uninstall Windows (9).

## Pruebas de sensibilidad (revertidas; ver cada tarea)

Cambiando la primera `e` por `E` en un golden de cada familia, la prueba correspondiente falla
(`--- FAIL`); tras restaurar, los 82 hashes coinciden con los originales (`sha256sum -c` -> 0 discrepancias).
Familias: options, uninstall-options, starters list, backups list, backups action, detect (forma),
detect (dependencias), install Windows, install texto, OnSuccess con buffer, starters install,
uninstall texto, uninstall Windows, restore Windows, restore texto.
Mutaciones de PRODUCCION (cada una revertida con `git checkout`; el diff de produccion volvio a
vacio): mensaje `Backup restored successfully.`; glifo `✓` de `executor.go`; tag JSON `detected_agents`;
tipo `step_output` de `windows.go`; texto `Uninstall failed:`; umbral de la guarda
(`> 0` -> `> 99`); `if params.DryRun` -> `if false && params.DryRun`. Todas hicieron fallar las pruebas esperadas.

## EVIDENCIA

- Las pruebas pasan sobre el codigo sin tocar y sin `-update`; `-count=3 -shuffle=on` de `TestContract`
  verde (22.6s). Los goldens contienen `<HOME>`, `<PROJECT>` y `<TS>`; un barrido de `C:`, `Temp`, `AppData`,
  `.test`, `/tmp/` y del usuario no encontro nada en `testdata/contract`.
- Los 82 goldens y los 2 archivos de prueba estan en LF (`git ls-files --eol`: `i/lf w/lf attr/text eol=lf`).
- `gofmt -l` no lista los dos archivos nuevos (si lista tres archivos de prueba preexistentes; no se tocaron).

## JUICIO

- Los dos archivos se llaman `*golden*_test.go`; ambos quedan congelados por el gate 8.3.
- `package headless` (interno), no `headless_test`: hace falta `toWindowsDependenciesResponse` y
  `windowsDetectResponse`. Por eso no se pudieron reutilizar los falsos `fakeExec*` de `executor_test.go`
  (`package headless_test`) y se definieron falsos propios con prefijo `contract*`.
- Catalogo FIJO para `options` en vez del embebido, para que los goldens no cambien en cada sincronizacion de `main`.
- Normalizacion de separadores mas ancha que `manifest_path` (cola tras `<HOME>`/`<PROJECT>`), porque el
  mensaje de `backups ... unreadable manifest` cita la ruta con `%q` dentro de JSON. Acotada y con prueba de unidad.
- `detect`: la mascara cubre el arreglo completo de dependencias y los tres campos derivados de la maquina
  (no solo sus valores internos); el contenido de cada dependencia lo cubre la pieza (c).
- `pinUTC` cambia `time.Local` (display_label usa hora local). No hay `t.Parallel` en el paquete, asi que no choca.
- `SetExecPathFn` con error en los flujos de starters: `BuildStarterInstallParams` no fija `NoSelfInstall`, el
  plan trae el paso `self-install` y, sin la costura, el golden dependia del nombre del binario de prueba. Con
  la costura el paso emite un `step_failed` determinista y no copia nada ni toca el PATH.
- Catalogo de desinstalacion con DOS arneses y falla de la segunda remocion: con uno solo no existe paso previo
  que revertir y `Rollback: failed` es inalcanzable. Los IDs de la instalacion con fallo (`ext-a-ok`, `ext-z-fail`)
  respetan el orden alfabetico del plan (con `ext-ok`/`ext-fail` el fallido corria primero y no habia reversion).
- Falso de descarga (plan 2.2): el motor entrega `downloadFn == nil` cuando `DownloadEventFn == nil`; un falso que
  la invocara a ciegas paniquearia hoy. La prueba fija: nula sin observador, no nula con observador.
- El flujo de desinstalacion con `restore` ejecutado en terminal (`valid_manifest_executes`) es un extra del plan.

## SUPOSICION

- Linux/WSL: goldens y normalizador solo se verificaron en Windows. Siguen **sin verificar en Linux** hasta 8.1,
  incluido si `system.RequiredDependencies` devuelve dependencias para un arnes npm en Linux (si fuera vacio, la
  guarda no se evalua y el golden `guard_aborts` cambiaria).
- Que ninguna prueba de `package main` alcance `main.go:227` por una via indirecta.
- La comparacion de arbol de las pruebas de dry-run es debil (los pasos son falsos y no escriben); la mutacion
  `if false && DryRun` la detectaron los contadores de las costuras, no el arbol.
- Las pruebas de `-skip 'TestAddToUserPath'` no se compararon contra el PATH de usuario real antes/despues.

## Contaminacion y desvios

- Lei los informes del propose (planner y reviewer de la ronda 2) antes de codificar; `tasks.md`/`design.md` mandan.
- La primera mutacion del glifo no se aplico (patron `sed` mal escapado: sin diff, sin fallo); se repitio bien.
- Un primer intento de edicion con `python3` en heredoc se colgo y quedo en segundo plano; lo detuve (`TaskStop`
  de la tarea `bl09kh2g8`) y rehice la edicion con la herramienta de edicion. Se uso brevemente `/tmp` para un
  archivo `sed` vacio y se borro. No quedan procesos en segundo plano.
- No se tocaron `docs/research/`, `eval/baseline/clauderun/` ni `revision-pr8-*.md` (siguen sin trackear).
- `tasks.md` tenia CRLF en el arbol de trabajo; las lineas nuevas van en LF y Git las normaliza al commitear.

## Consecuencias del congelamiento (para los grupos 3 a 7)

- Cualquier helper nuevo va en OTRO archivo: agregar al `*golden*_test.go` rompe el gate 8.3.
- Los archivos congelados dependen de simbolos no exportados de `headless`: `windowsDetectResponse` (campos
  `DetectedAgents` y `Dependencies`) y `toWindowsDependenciesResponse`, ademas de `RunWindows*`, `RunHeadless*`,
  `ParsedFlags`, `ParsedUninstallFlags`, `ParsedStarterAddFlags`, `ParseUninstallFlags`, `SetDetectDepsForFn`,
  `StarterCatalog`. La tarea 4.2 debe conservarlos; conviene anotar `windowsDetectResponse` en la lista de D2.
- La bandera `-update` ya esta registrada en el binario de prueba de `headless`: otra `flag` llamada `update`
  en cualquier archivo `headless_test` provoca panico por redefinicion.

## Que debe revisar Emiliano en la 2.8

Comportamiento FIJADO tal como esta hoy, no endosado:

- `self-install` emite `step_failed` y luego `step_succeeded` en el flujo de starters (con la costura de `SetExecPathFn`).
- `starters install` con starter desconocido emite un unico `starter_finished` sin `timestamp` (no pasa por `emit`).
- `install_finished`/`uninstall_finished` fallidos no llevan `success` (por `omitempty`); el exito si lo lleva.
- El buffer `plain` de `windows uninstall` queda vacio: en ambos `uninstall_windows_step_failure_*` no hay `step_output`.
- `windows uninstall --strategy restore` falla siempre y el manifiesto se ignora (comentario con citas en la prueba).
- El verify del texto de terminal es `BuildReport(nil)`, siempre «0 passed».
- `Rollback: succeeded` aparece aun cuando solo se revierte el snapshot de Prepare (sin paso `↩`).
- Orden del plan por ID alfabetico (p. ej. `skill:` antes que `external:` en el mismo plan).

Decisiones de juicio sobre las que puede objetar: catalogo fijo para `options`; alcance de la mascara de `detect`;
normalizacion de separadores; `pinUTC`; `SetExecPathFn`; catalogo de desinstalacion de dos arneses.

## Fuentes

`tasks.md`, `design.md` (D1 a D12), `proposal.md`, `specs/app-layer/spec.md`, `informes/propose-2-planner.md`,
`informes/propose-2-plan-reviewer.md`; `cmd/active-stack/headless/*.go` y sus pruebas; `internal/install`
(`steps.go`, `self_install.go`, `testseams.go`, `plan.go`), `internal/uninstall` (`plan.go`, `testseams.go`),
`internal/backup/manifest.go`, `internal/system/{config_scan,install_deps,deps}.go`;
`internal/install/no_team_golden_test.go` (patron de `-update`).

## Hashes (`git hash-object`)

Archivos de prueba:

```
b872b7ae0c0e0325397f40c0f744bc23fd1dd380 cmd/active-stack/headless/windows_contract_golden_test.go
e600c83b3eeabf8f30dbb403351ce9848101005e cmd/active-stack/headless/windows_contract_flows_golden_test.go
```

Goldens (82, `git hash-object` de cada archivo comprometido en `6039e4b`):

```
0ceb364332ab3f241eda6b2cbdd844149cbf7e3f cmd/active-stack/headless/testdata/contract/backups_action_delete_ok.golden
e24d3309f5c0f7cd1f11127c11c02c1817fb8e4b cmd/active-stack/headless/testdata/contract/backups_action_raw_error_delete.golden
e24d3309f5c0f7cd1f11127c11c02c1817fb8e4b cmd/active-stack/headless/testdata/contract/backups_action_raw_error_rename.golden
a51e7536d156e1e9a779dfb8ccf03e130dcc818e cmd/active-stack/headless/testdata/contract/backups_action_rename_ok.golden
ce11b3fcd2002e2f1d944912ecae0f1155deed5a cmd/active-stack/headless/testdata/contract/backups_action_restore_ok.golden
8048ec11d47595804a9a3a1fc8ad8e30e6c0119b cmd/active-stack/headless/testdata/contract/backups_action_unknown_action_existing_id.golden
ed06ba3ae9246eb61655b05c3669971ee7526aa3 cmd/active-stack/headless/testdata/contract/backups_action_unknown_action_unknown_id.golden
ed06ba3ae9246eb61655b05c3669971ee7526aa3 cmd/active-stack/headless/testdata/contract/backups_action_unknown_id_delete.golden
ed06ba3ae9246eb61655b05c3669971ee7526aa3 cmd/active-stack/headless/testdata/contract/backups_action_unknown_id_rename.golden
ed06ba3ae9246eb61655b05c3669971ee7526aa3 cmd/active-stack/headless/testdata/contract/backups_action_unknown_id_restore.golden
4f6d52a90dce32bdbbf1101294f18daf99bd7064 cmd/active-stack/headless/testdata/contract/backups_action_unreadable_manifest.golden
38fa0879663fbbf4932f46deb0df9b118747814f cmd/active-stack/headless/testdata/contract/backups_list_empty_en.golden
30a427b3a27501f334e1553d331b8f46cfb23c4c cmd/active-stack/headless/testdata/contract/backups_list_only_uninstall_en.golden
39927776e0e6fb3f9522103fa55bbfcb0ea753e1 cmd/active-stack/headless/testdata/contract/backups_list_two_slots_en.golden
1b98e4697f9748203422d281f73033d15b451972 cmd/active-stack/headless/testdata/contract/backups_list_two_slots_es.golden
66559a8361930539ed68d422caa03dc0451ee700 cmd/active-stack/headless/testdata/contract/backups_list_unknown_source_es.golden
39927776e0e6fb3f9522103fa55bbfcb0ea753e1 cmd/active-stack/headless/testdata/contract/backups_list_with_internal_dir_en.golden
21b88c5939445e770be6d9c4b1dfb8ba102e678e cmd/active-stack/headless/testdata/contract/detect_agents_filtered.golden
7806761bdd8bcc8e5523309e46d057351fb0b3b5 cmd/active-stack/headless/testdata/contract/detect_agents_nil_registry.golden
1b6adbb0fffd490c799c7aad45a6b6df16ad4c24 cmd/active-stack/headless/testdata/contract/detect_agents_none_supported.golden
32a663341637975194bb87a6b462f87af5d6234f cmd/active-stack/headless/testdata/contract/detect_dependencies_empty_lists_windows.golden
bf7904ba155f753ec722b11d40d1c7dfb40f645b cmd/active-stack/headless/testdata/contract/detect_dependencies_filled_linux_apt.golden
d1f39bb9f54fb9d6a8a2bea4c762db1d98470f70 cmd/active-stack/headless/testdata/contract/detect_dependencies_nil_lists_windows.golden
8322bfeefb894f501fda1d3f19c8347ce6cb2f60 cmd/active-stack/headless/testdata/contract/detect_dependencies_zero_darwin.golden
16bf310ed82879e4e7ded9430d949cd67dc0a005 cmd/active-stack/headless/testdata/contract/detect_envelope_zero_value.golden
1b6adbb0fffd490c799c7aad45a6b6df16ad4c24 cmd/active-stack/headless/testdata/contract/detect_shape_empty_home.golden
e1dea79bf6ddb9f1a86ec6b45b2aa3db3b553abc cmd/active-stack/headless/testdata/contract/install_text_dry_run.golden
80e24fa1cc54dcf0365ea656f53528eb640647dc cmd/active-stack/headless/testdata/contract/install_text_guard_aborts.golden
4e3d3c1db605c246223bc361c02ac2cc0a5a4159 cmd/active-stack/headless/testdata/contract/install_text_on_success_fails.golden
88510ba083d17f10b4809720ccd209b743d883fb cmd/active-stack/headless/testdata/contract/install_text_on_success_sees_buffer.golden
13486a4a69bdb3644e99d207ed4995184d9c6cbc cmd/active-stack/headless/testdata/contract/install_text_plan_fails_without_adapter.golden
db20eaa918bd9b4916c94eba819cf89a1a4df137 cmd/active-stack/headless/testdata/contract/install_text_step_failure_rollback_failed.golden
68a860bd900e43d3db34c79e1d92901ebac3a514 cmd/active-stack/headless/testdata/contract/install_text_step_failure_rollback_ok.golden
fd9ee297d8977548debde19223a8e05658460592 cmd/active-stack/headless/testdata/contract/install_text_success_clean.golden
88510ba083d17f10b4809720ccd209b743d883fb cmd/active-stack/headless/testdata/contract/install_text_success_download_degraded.golden
c653b267f3a9baf6839e4de289561f40488d0d8f cmd/active-stack/headless/testdata/contract/install_windows_dry_run_en.golden
cec87af3cce1724e746ef5fb720e7eb88f850948 cmd/active-stack/headless/testdata/contract/install_windows_guard_aborts_en.golden
e4d1fa06a868fc37f4a0c51af7a8dfbed4c3b76d cmd/active-stack/headless/testdata/contract/install_windows_on_success_fails_en.golden
ff827201eff11903afdedaeebe6b283f35307159 cmd/active-stack/headless/testdata/contract/install_windows_plan_fails_without_adapter_en.golden
2bea4d20fdb649b268bcd988e6674546ef3f7d5d cmd/active-stack/headless/testdata/contract/install_windows_step_failure_rollback_failed_en.golden
fbb0322bb52c1302e1f4d403368b52e0a84f7d8d cmd/active-stack/headless/testdata/contract/install_windows_step_failure_rollback_ok_en.golden
3c4df4e53d43e5f927a95d1be3234d7f140f3386 cmd/active-stack/headless/testdata/contract/install_windows_step_failure_rollback_ok_es.golden
9fc59882309c3c4f41c74e882953d5a1560f98d2 cmd/active-stack/headless/testdata/contract/install_windows_success_clean_en.golden
575c1b9ac01926fb8988013704579706c2b3fd34 cmd/active-stack/headless/testdata/contract/install_windows_success_download_degraded_en.golden
ae302f7e2a22a20722dec020744d5f5801a30dea cmd/active-stack/headless/testdata/contract/install_windows_success_download_degraded_es.golden
612efe4a885262d498ac299601891daa21e4feb1 cmd/active-stack/headless/testdata/contract/options_many_agents_en.golden
02dc0d612fa739490b6284acb248d3d37f1e9377 cmd/active-stack/headless/testdata/contract/options_many_agents_es.golden
64f7e299d89b6cff4db6d23d8f4296b13d2a673e cmd/active-stack/headless/testdata/contract/options_one_agent_en.golden
922ebd74ed322922ac6d3e8bc283cf8fd84d5691 cmd/active-stack/headless/testdata/contract/options_one_agent_es.golden
99edc62a04ea5a2f00a0429eebdd539cc05a6493 cmd/active-stack/headless/testdata/contract/options_opencode_only_en.golden
57a94f8eb205b49c8c486311218fe4248b603d35 cmd/active-stack/headless/testdata/contract/options_opencode_only_es.golden
287ddcbaa81ec69da338e7789aa0b150a3aefe28 cmd/active-stack/headless/testdata/contract/options_with_codex_en.golden
a410a89726b98dd75a2b4351a4e8b66723a78d52 cmd/active-stack/headless/testdata/contract/options_with_codex_es.golden
39caff9176a9a52c423278293f7a6a3701469161 cmd/active-stack/headless/testdata/contract/starters_install_dry_run.golden
18fa0356cc10f442656a584adf4498cde5477ec5 cmd/active-stack/headless/testdata/contract/starters_install_success.golden
97e6b259df81ca70a80fb9d346070e22506110b2 cmd/active-stack/headless/testdata/contract/starters_install_unknown_starter.golden
dfb151ce1f51c51b68d01a6d164ec7b1111d53c5 cmd/active-stack/headless/testdata/contract/starters_list_none_en.golden
dfb151ce1f51c51b68d01a6d164ec7b1111d53c5 cmd/active-stack/headless/testdata/contract/starters_list_none_es.golden
d1dd31562482ee74a5114c9e3d3abcac73f635d7 cmd/active-stack/headless/testdata/contract/starters_list_two_en.golden
6b6e01813862b2a888417f8a788a682bebbac374 cmd/active-stack/headless/testdata/contract/starters_list_two_es.golden
2ff51b156ac49c8f0463d8e1c7c3ffffdd6f95a1 cmd/active-stack/headless/testdata/contract/uninstall_options_empty_en.golden
97b99bf6ef00bff2be4556cefe2da9daa3e1c148 cmd/active-stack/headless/testdata/contract/uninstall_options_filtered_en.golden
f9c4daa05fae41d8ab5b6f8a1eb6a089bba5ec21 cmd/active-stack/headless/testdata/contract/uninstall_options_filtered_es.golden
18dbb4a202b11090a3941fe6066e30a91f0071fe cmd/active-stack/headless/testdata/contract/uninstall_text_dry_run.golden
64eb6c573c154e380674331d0f2e633fb6434a34 cmd/active-stack/headless/testdata/contract/uninstall_text_on_success_fails.golden
7814074b3e55176d5dc1ad2d6bc341848f4ec46c cmd/active-stack/headless/testdata/contract/uninstall_text_plan_fails_without_adapter.golden
c4200b27b2d36f2066a5b1507252e68ddaab4701 cmd/active-stack/headless/testdata/contract/uninstall_text_restore_missing_manifest_path.golden
f1dc3fb275c9732b5c54fbf99480d7a2daf49830 cmd/active-stack/headless/testdata/contract/uninstall_text_restore_unreadable_manifest.golden
e8be501b5f28a9cc615c60408307230b3dc1059d cmd/active-stack/headless/testdata/contract/uninstall_text_restore_valid_manifest_dry_run.golden
b480de53b09e996201f698d37e1be0c960bd8d2b cmd/active-stack/headless/testdata/contract/uninstall_text_restore_valid_manifest_executes.golden
18492eb6de4147a074f0e9175725668d6d4ee36c cmd/active-stack/headless/testdata/contract/uninstall_text_step_failure_rollback_failed.golden
0d9f5a4853bf02a016cc70b0a3ecc9951291468d cmd/active-stack/headless/testdata/contract/uninstall_text_step_failure_rollback_ok.golden
d7c4916a92b77d5566f0f3dea175c1d2b26ab0d2 cmd/active-stack/headless/testdata/contract/uninstall_text_success.golden
c48c289a5d3aaee464ebc0517d8d5a6fab3e362e cmd/active-stack/headless/testdata/contract/uninstall_windows_dry_run.golden
cec7bafd3b954ea1d698428c67a2ab939a92824e cmd/active-stack/headless/testdata/contract/uninstall_windows_empty_strategy_es.golden
a7a15321bf7d106d4a02c79693d790aba726bdbc cmd/active-stack/headless/testdata/contract/uninstall_windows_on_success_fails.golden
fbfc474bde83453db0e9810b07b806b30001dbb4 cmd/active-stack/headless/testdata/contract/uninstall_windows_plan_fails_without_adapter.golden
b6ab30ac4e25bddf5e7dc5b887565e6f43eebf6c cmd/active-stack/headless/testdata/contract/uninstall_windows_restore_with_valid_manifest_ignored.golden
b6ab30ac4e25bddf5e7dc5b887565e6f43eebf6c cmd/active-stack/headless/testdata/contract/uninstall_windows_restore_without_manifest.golden
66b3c7a1778a64ed4915e02c9b9180b8a754acaf cmd/active-stack/headless/testdata/contract/uninstall_windows_step_failure_rollback_failed.golden
894aac8821b862d8f1ee8fcb938d26f2618e0656 cmd/active-stack/headless/testdata/contract/uninstall_windows_step_failure_rollback_ok.golden
67f0398133dba82c2c1d360b4f19db34ff4c3d15 cmd/active-stack/headless/testdata/contract/uninstall_windows_success.golden
```
