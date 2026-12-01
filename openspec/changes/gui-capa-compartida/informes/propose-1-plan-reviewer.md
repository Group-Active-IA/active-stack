# Informe: propose, intento 1, plan-reviewer

Autor: subagente plan-reviewer (fase propose del change `gui-capa-compartida`, ficha GUI-03,
2026-11-30). Rama verificada con git: `ui03-gui-capa-compartida-UI`, HEAD `b2e49f8`. No se
editaron artefactos ni código, no se hicieron commits, no se corrió `go build`. Único archivo
escrito: este informe.

**Veredicto: APTO CON CORRECCIONES.** Cero bloqueantes, 5 hallazgos MAYOR y 13 MENOR. Las
correcciones son de redacción de tareas y de diseño; no obligan a rehacer el plan.

## Comandos ejecutados

| Comando | Hora (2026-11-30, -03:00) | Resultado |
|---|---|---|
| `openspec validate gui-capa-compartida --strict` | 20:02:11 | `Change 'gui-capa-compartida' is valid` |
| `go list -deps` sobre `internal/{model,install,uninstall,backup,pipeline,system,verify,i18n}`, filtrado por `cmd/active-stack`, `internal/tui`, `internal/gui`, `headless` | 20:02 | 0 coincidencias: ningún paquete del motor importa a los consumidores |
| `go test ./cmd/active-stack/headless/... ./internal/tui/...` | 20:02:42 a 20:03:12 | `ok headless 9.655s`, `ok internal/tui 1.711s` (línea base verde sobre el código sin tocar) |

No se corrió `go test ./...` completo.

## EVIDENCIA (verificado contra el código)

- Las citas que sostienen decisiones coinciden con el árbol en `b2e49f8`: `windows.go:125-184`
  (detect y filtrado por registro), `:186-226` (opciones), `:239-314` (pipeline JSON con buffer y
  reenvío como `step_output`; el reenvío es `:291-304`), `:345` (`plain` declarado y nunca
  escrito), `:351-355` (`uninstall.Options` sin `RestoreManifest` ni `OverwriteEdited`),
  `:513-534` (`configStateAgent`), `executor.go:66-215` (orden: plan, dry-run en `:100`, guarda
  en `:111-132`, ejecución, verify, degradados, `OnSuccess`). `internal/uninstall/plan.go:52-53`
  devuelve `StrategyRestore requires RestoreManifest in Options`. `internal/tui/model.go:10` y
  `uninstall_screen.go:9` importan `headless`; `backups_screen.go:32` usa `backup.ListManifests`.
  `main.go:172-190` y `windows_dispatch.go:110-133` / `main.go:232-250` repiten el cableado.
  `headless` tuvo 6 commits desde 2026-09-01; el último `cdd1f24` (2026-11-18). 2.128 líneas de
  producción (suma de los 12 archivos). Desvíos de cita: ninguno que cambie una decisión.
- `ParseUninstallFlags` acepta `--strategy restore` sin exigir manifiesto
  (`uninstall_flags.go:116-117`); `windows_dispatch.go:135-154` llama a `RunWindowsUninstall` sin
  tocar `RestoreManifestPath`. El defecto es real y alcanzable aun con `--restore-manifest <ruta>`.
- Existen pruebas internas (`package headless`) que llaman funciones no exportadas:
  `windows_detect_agents_test.go:31` llama `detectAgents(`; `windows_dependencies_test.go:21`
  llama `toWindowsDependenciesResponse(`; `windows_pipeline_test.go:138` llama `runWindowsPipeline(`.
- Las costuras citadas existen: `install.SetSnapshotCreate`, `SetExternalInstallFnWithDownload`,
  `SetClaudeDetectFn`, `SetAddToUserPathFn` (`internal/install/testseams.go`); también existe
  `uninstall.SetSnapshotCreate` (usada en `windows_test.go:832`).
- `install.externalStep` distingue `OnDownload == nil` de no nulo (`internal/install/steps.go:81`).
- `.gitattributes` fija `* text=auto eol=lf`, por lo que los goldens de bytes no sufren
  conversión CRLF por `core.autocrlf=true`. Única CI presente: `release.yml` en `windows-latest`.
- `RunWindowsDetect` llama al `system.Detect` real y codifica `windowsDetectResponse` sin costura
  (`windows.go:125-137`).

## Hallazgos

### MAYOR

**M1. `detect` no queda fijado byte a byte y el requisito lo promete.** El spec dice que cada
respuesta `windows detect|...` produce los mismos bytes, y el escenario «Detección con
dependencias fijas» habla de `detect` con «agentes de configuración fijos y un reporte fijo».
Con el código actual eso no se puede ejecutar a través de `RunWindowsDetect` (no hay costura y
D7 prohíbe agregar una a `headless`). El plan (D11, tarea 1.6) fija solo dos piezas por
separado: `detected_agents` vía una función interna y `toWindowsDependenciesResponse`. Queda sin
fijar justo lo que el paso 4.2 reescribe: el sobre `{"detected_agents":...,"dependencies":...}`
(orden de claves, salto de línea final, `[]` frente a `null` del campo `detected_agents` cuando
no hay agentes), y la composición de ambas piezas. Corrección: (a) agregar en 1.6 un golden de
forma del `RunWindowsDetect` real con valores enmascarados (claves y orden, tipos, `\n` final;
los valores de dependencias dependen de la máquina), y (b) reformular el requisito y el
escenario para decir qué se fija exactamente (el sobre y la forma de la corrida real, más el
contenido con entradas fijas por las piezas) en lugar de «los mismos bytes» para `detect`.

**M2. Contradicción entre mover funciones no exportadas y «pruebas sin editar».** 4.1 mueve
`detectAgents`/`detectSupportedAgents` a `app` devolviendo `[]model.Agent`, y 4.2 afirma que
`windows_detect_agents_test.go` pasa sin editar; pero esa prueba interna llama
`detectAgents(homeDir)` con retorno `[]string`. Igual con `toWindowsDependenciesResponse` y
`runWindowsPipeline` (este último queda). El texto de excepción del encabezado de tareas
(«puntos de llamada a funciones no exportadas que cambien de firma») choca con el gate 8.3.
Corrección: declarar en design.md que `headless` conserva envoltorios no exportados con la misma
firma (`detectAgents`, `detectSupportedAgents`) que delegan en `app` y convierten a `string`, y
quitar la excepción de las tareas; así 8.3 queda sin salvedades.

**M3. El destino del PR se decide demasiado tarde.** Las tareas ubican la decisión en 8.5 («antes
del paso 8.5»), pero (b) cambia la rama base (rama desde `main` sin `-UI`) y (c) parte la
carpeta del change y envía los grupos 1 y 2 a otro destino: ambas obligan a rehacer el trabajo si
se deciden al final. Además la propia ficha se contradice: línea 6 «PR a `main-UI`», línea 25
«Destino `(TBD)`». Corrección: la decisión es precondición del grupo 1 (mover 8.5 a una tarea 0
o a «Antes de empezar»), y la ficha debe quedar consistente con lo decidido.

**M4. Reversibilidad e inmutabilidad de los goldens no son verificables.** D12 y las tareas dicen
«se revierte el paso y no se edita el golden», pero no definen el punto de retorno: no hay un
commit por grupo ni un SHA registrado. Y 8.3 (`git diff origin/main-UI -- '*_test.go'`) no puede
detectar la edición de un golden tras el paso 2, porque los goldens son archivos nuevos respecto
de `origin/main-UI`. Corrección: (a) un commit local por grupo (con la autorización del
responsable, ya cubierta por la regla de cierre de objetivos de `CLAUDE.md` §3), con el SHA de
los grupos 1-2 registrado en el informe de apply; (b) gate nuevo: `git diff <SHA grupos 1-2> --
cmd/active-stack/headless/testdata/contract '*golden*_test.go'` vacío al final; (c) 8.2 contra
`b2e49f8` (base fija) o `git merge-base`, no contra una referencia móvil `origin/main-UI`.

**M5. La ruta de fallo de ejecución de las dos desinstalaciones no está caracterizada.** 2.3
(terminal) cubre éxito, dry-run, plan fallido, restore, manifiesto ilegible y fallo de
`OnSuccess`; 2.4 (Windows) cubre éxito, dry-run, plan fallido y `restore`. Falta el caso de un
paso que falla durante `Execute` con reversión: el texto `Uninstall failed: ...` /
`Rollback: succeeded|failed` de `uninstall_executor.go:225-234` y el evento
`uninstall_finished` con `Details: result.Err.Error()` de `windows.go:417-437` (donde además vive
el bloque muerto de `plain`, `:418-429`). El proposal declara «rollback» como gate ALTO-adyacente
(2) y el paso 7 mueve justo ese código. Corrección: agregar a 2.3 y 2.4 el caso «paso falla con
reversión exitosa y con reversión fallida» (falsos con `uninstall.SetSnapshotCreate` y un paso
que devuelve error), más el fallo de `OnSuccess` en Windows (`:440-445`).

### MENOR

- **m1. Semántica de `nil` en `OnDownload`.** `externalStep` solo pasa `downloadFn` al instalador
  externo si `onDownload != nil` (`steps.go:81`). El `Observer` de D3 trae `OnDownload` siempre;
  si `app.Install` lo cablea siempre y el observador de `headless` llama
  `params.DownloadEventFn` sin guardar contra `nil`, la terminal (`RunHeadless`, donde
  `DownloadEventFn == nil`) puede entrar en pánico al primer evento de descarga. Corrección:
  que `app` asigne `opts.OnDownload` solo si el observador lo pide, y agregar a 2.2 un caso de
  `RunHeadless` con arnés externo cuyo falso invoque el callback de descarga con
  `DownloadEventFn == nil`.
- **m2. Orden de `OnSuccess` frente al texto.** Hoy `OnSuccess` corre después de imprimir el
  reporte de verify y el resumen de degradados (`executor.go:158-179`). Con D4, `Install` llama
  `OnSuccess` y devuelve; `headless` imprime después. El texto final es idéntico, pero un
  `OnSuccess` que escriba en el `Writer` o que inspeccione la salida cambia de orden. Agregar a
  2.2 un caso con `OnSuccess` que registre el contenido del buffer en el momento de la llamada, o
  documentar la diferencia como aceptada.
- **m3. Costura de la guarda es una variable global.** El spec exige que la capa reciba sus
  dependencias inyectadas y D3 mueve `detectDepsForFn` a una variable de paquete de `app`. Para
  un servidor (GUI-02) con solicitudes concurrentes y pruebas en paralelo, una global mutable es
  frágil. Corrección: campo `InstallRequest.DetectDeps` con valor por defecto igual a la
  costura actual; `SetDetectDepsForFn` sigue delegando.
- **m4. El requisito «sin etiquetas de serialización» no tiene tarea que lo verifique.** 7.5
  busca `encoding/json|fmt.Fprint|os.Stdout`, pero las etiquetas `json:"..."` no necesitan el
  import. Tampoco busca `os.Getenv`, `os.Args`, `flag`, que el requisito «no leer flags ni
  variables de proceso» menciona. Corrección: ampliar el grep (`json:"`, `os.Getenv`, `os.Args`,
  `"flag"`) o una prueba de reflexión sobre los tipos exportados de `app`.
- **m5. Prueba de dependencias.** (a) Comparar por segmentos de ruta, no por prefijo de cadena,
  para no fallar con nombres como `internal/tuiextra`; (b) factorizar el verificador como función
  pura con su propia prueba sobre una lista falsa, así «falla si aparece un import prohibido» se
  demuestra sin editar código; (c) `go list` debe resolverse con `exec.LookPath("go")` o
  `runtime.GOROOT()` y saltarse con mensaje claro si falta; (d) `-deps` sin `-test` ignora los
  imports de las pruebas de `app` (es lo deseado: dejarlo escrito). Verificado: hoy el motor no
  importa ningún consumidor, así que la regla es satisfacible.
- **m6. Acciones de backup.** `app.BackupAction` debe distinguir el error de lectura (mensaje
  `list backups: %v`) de los errores de restaurar/borrar/renombrar (mensaje crudo `err.Error()`,
  `windows_backups_action.go:155-170`); D8 los menciona sin definir cómo se distinguen
  (centinela o tipo). Además faltan en 1.5 dos casos: acción desconocida con id inexistente (el
  chequeo de id va primero, `:145-152`) y manifiesto ilegible (`list backups:`).
- **m7. Normalización.** (a) El flujo de starters usa `ProjectRoot`, no `HomeDir` (HomeDir
  vacío, `starter_params.go:123-125`): hace falta `<PROJECT>` además de `<HOME>`; (b) 2.1 y 2.4
  usan costuras de `uninstall` y no solo de `install` (D11 lista solo las de `install`); (c) para
  que los goldens sean independientes del SO, fijar `NoSelfInstall` y falsos de descarga, porque
  `runtime.GOOS` entra en `Profile` y los pasos de autoinstalación difieren por plataforma.
- **m8. Portabilidad no comprobable hoy.** No existe CI de pruebas (solo `release.yml` en
  `windows-latest`; el workflow de las reglas §6 llega con GUI-01), y 8.1 condiciona Linux a
  «si hay CI o WSL». Los goldens podrían romper recién cuando GUI-01 los ejecute en Linux.
  Corrección: exigir una corrida en Linux/WSL antes del PR o registrar explícitamente que queda
  sin verificar.
- **m9. Alcance de las pruebas de línea base.** 1.1 y 2.6 corren `./cmd/...`, que incluye
  `package main`; sus pruebas no instalan la costura `SetAddToUserPathFn` (solo `headless` e
  `internal/install` lo hacen, `hermetic_main_test.go`). SUPOSICIÓN: no se verificó si alguna
  prueba de `cmd/active-stack` llega a la autoinstalación y escribe el PATH de usuario. Corrección:
  limitar 1.1/2.6 a `./cmd/active-stack/headless/... ./internal/tui/...` o confirmar la
  hermeticidad de `package main`, y revisar 8.1 con el mismo criterio.
- **m10. Defecto `restore` de Windows.** Bien tratado (D5, tarea 2.4, 7.3, seguimiento a `main`).
  Precisar que el golden pase por `ParseUninstallFlags` con `--strategy restore
  --restore-manifest <ruta válida>` y compruebe que el manifiesto se ignora, además del caso sin
  manifiesto, para distinguir «ruta ignorada» de «falta de ruta». El buffer `plain` queda
  documentado como código muerto conservado; como no emite nada no se puede fijar con un golden
  propio, y su cobertura depende de M5.
- **m11. Orden de pasos.** Correcto y seguro (solo pruebas, luego paquete sin consumidores, luego
  lecturas puras, backups, instalación, desinstalación), pero D12 enumera 7 pasos y las tareas 8
  grupos; D12.3 incluye backups y D12.4 vuelve a listarlos. Alinear la numeración.
- **m12. `BuildStarterInstallParams`.** 4.5 fija el mensaje `unknown starter %q...` pero
  `starter_params.go:79-87` también envuelve con `%w` (`resolve starter %q: %w`,
  `resolve starter MCPs for %q: %w`); mantener la cadena de errores (`errors.Is`). Y D3 declara
  `StarterCatalog` con nombres de métodos sin firmas: completar al implementar.
- **m13. MEDIO sin checkpoints explícitos.** `CLAUDE.md` §4 pide «implementa con checkpoints» y
  la regla global «surface decisions». Las tareas solo tienen revisión al final. Agregar una
  pausa para revisión de Emiliano tras el grupo 2 (goldens fijados) y tras el grupo 6 (instalación,
  la pieza ALTO-adyacente).

### Hallazgos de redacción del spec (MENOR, agrupados)

- Los flujos de `windows uninstall` (éxito, dry-run, plan fallido) y `windows starters install`
  están en tareas pero sin escenario en el spec; solo `restore` lo tiene.
- «Dos consumidores obtienen el mismo resultado» no tiene tarea que lo pruebe (una prueba que
  compare la salida de `headless` con el resultado de `app`).
- `--events-file` (tee del flujo a archivo) no se caracteriza; queda cubierto por la prueba
  existente `TestRunWindowsInstall_WritesJSONStreamToEventsFile` y por no tocar
  `windows.go:239-314`.

## JUICIO

- **Plan de caracterización.** Sólido para lecturas, backups, instalación y desinstalación (goldens
  normalizados mínimamente, costuras existentes, sin producción tocada). No fija byte a byte
  `detect` (M1), deja sin cubrir el fallo de ejecución de ambas desinstalaciones (M5) y no tiene
  protección contra la edición posterior de goldens (M4). El criterio «RED equivalente» está bien
  definido en D11; la prueba de sensibilidad («falla si se altera un campo a mano») solo se pide
  en 1.3: conviene exigirla por familia de golden y registrar la salida en el informe de apply.
  Para los grupos 3 a 7, registrar también la salida RED (fallo de compilación o aserción) antes
  de implementar.
- **Orden y reversibilidad.** Orden seguro: ningún paso toca producción antes de fijar el
  contrato, y `app` nace sin consumidores. Cada paso es reversible solo si hay punto de retorno
  (M4).
- **Regla de dependencia.** Testeable como se propone con los ajustes de m5; hoy se cumple.
- **Riesgo `internal/tui` y alias `StarterCatalog`.** Bajo y bien acotado: la TUI importa solo
  `ParsedUninstallFlags`; el alias de interfaz es compatible con `RunWindowsStartersInstall`
  (`cat.(install.Catalog)`), con los falsos de `starter_params_test.go` y con la interfaz espejo de
  `package main`. Sin ciclo posible: ningún paquete del motor importa `headless` ni `tui`. Las
  suites `headless` e `internal/tui` pasan hoy (línea base).
- **Clasificación MEDIO y gates.** Adecuada: no se modifica ningún paquete ALTO, y los gates
  ALTO-adyacentes del proposal (diff vacío en los cinco paquetes, caracterización de dry-run, guarda,
  reversión, `OnSuccess`, revisión de Emiliano) son proporcionales. Se refuerzan con M4, M5 y m13.
- **Fuera de alcance bien documentado:** defecto de `restore` y `plain` (D5), TUI sin migrar (D10),
  cableado de `package main` y su deuda asignada a GUI-08 (D9), listado de backups de la TUI frente
  al de las ranuras (Inventario).

## SUPOSICIÓN (no verificado)

- Que ninguna prueba de `cmd/active-stack` (package main) escriba el PATH de usuario (m9).
- Que las suites .NET (`installer/windows/ui/*.Tests`) no ejecuten el binario de Go (heredada del
  planner; no se abrieron; la tarea 7.4 la confirma).
- Que `go list` resuelve dentro de `go test` en el CI futuro de Linux (m5).
- Que no hay diferencias de goldens entre Windows y Linux más allá de las enumeradas en m7 y m8.

## Fuentes

`openspec/changes/gui-capa-compartida/{proposal,design,tasks}.md`, `specs/app-layer/spec.md`;
`knowledge-base/entrega/GUI-03.md`; `docs/reglas-para-trabajar-en-la-ui.md` §1-§10;
`docs/gui/propuesta.md` (F1, estructura de carpetas, API local); `CLAUDE.md` §3-§5;
`cmd/active-stack/headless/{windows,executor,gate_seam,starter_params,starter_flags,
uninstall_executor,uninstall_flags,windows_backups,windows_backups_action,windows_starters,
windows_uninstall_options}.go` y sus pruebas (`windows_detect_agents_test.go`,
`windows_dependencies_test.go`, `windows_pipeline_test.go`, `hermetic_main_test.go`);
`cmd/active-stack/{windows_dispatch,main}.go`; `internal/uninstall/plan.go`;
`internal/install/{steps,testseams}.go`, `no_team_golden_test.go`; `internal/tui/*`;
`.gitattributes`; `.github/workflows`; `git log`.

## Contaminación

Leí `informes/propose-1-planner.md` junto con los artefactos, antes de contrastar con el código; mis
hallazgos salen de la comparación contra el código y no de su informe. Coincido con sus citas y
con sus suposiciones declaradas; los hallazgos M1, M2, M4, M5, m1, m2 y m6 no figuran en su informe.
