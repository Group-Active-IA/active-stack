# Tasks

Rama `ui04-gui-frontend-base-UI`, PR hacia `main-UI`. Revisa Matías Torres. Governance medio: se trabaja con checkpoints, uno al cerrar cada grupo. Ninguna tarea compila (`go build`, `npm run build`) sin pedido explícito; las verificaciones usan `go test`, `go vet`, `npm test` y `npm run typecheck`, y la compilación real la prueba el workflow.

## 1. Embebido y pipeline (prueba 4)

- [x] 1.1 Crear el paquete `web/` con `embed.go` (`Assets()`), `dist/.gitkeep` y `web/.gitignore`, con sus pruebas. Verificar con `go vet ./web/...` y `go test ./web/...` en un clon sin Node, que `git status` no muestre archivos generados y que `go.mod` no cambió.
- [x] 1.2 Crear el esqueleto del frontend en `web/`: `package.json`, `package-lock.json`, `.nvmrc`, configuración de TypeScript y de Vite, `index.html` y una pantalla mínima sin estilos (no es un cambio visual), con una prueba de humo. Confirmar contra `setup-node` que la versión de Node es soportada. Verificar con `npm ci`, `npm run typecheck` y `npm test`.
- [x] 1.3 Escribir `web/README.md`: versión de Node, cómo compilar, cómo se usa `web.Assets()`, qué pasa con un binario sin frontend y que `build.sh`, `build.bat` e `installer/windows/build.ps1` locales no lo compilan. Verificar que cada comando documentado corre tal como está escrito (la compilación, solo con pedido explícito).
- [x] 1.4 Agregar la prueba del embebido: con `ACTIVE_STACK_REQUIRE_WEB=1` falla si falta `index.html` o si trae un script en línea o una URL externa. Verificar que pasa sin la variable y que falla con ella sobre un `dist` vacío.
- [x] 1.5 Modificar `release.yml`: `setup-node`, `npm ci`, `npm run build` y `go test ./web/...` con la variable, antes de "Build instalador Windows". Verificar leyendo el archivo que el orden es el de D10 y que el resto quedó idéntico (`git diff`).
- [x] 1.6 Correr `workflow_dispatch` sobre la rama (no publica), dentro del tope aprobado de 3 corridas. Verificar con la URL de la corrida en verde, la duración y el tamaño de cada binario, y registrar el resultado de la prueba 4 con comando, salida y conclusión en `design.md` (D11); la ficha GUI-04 lo recibe en el follow-up. Si falla, parar y redefinir la fase en GUI-00.
- [x] 1.7 Checkpoint: mostrar al usuario el resultado de la prueba 4 antes de seguir con el diseño.

## 2. Sistema de diseño (puerta de aprobación)

- [x] 2.1 Autenticar el conector de Figma y comprobar el acceso al archivo "Interfaz Active Stack". Verificar abriendo las secciones Fusión, v2 y Documentos. El enlace no se versiona (D14).
- [x] 2.2 Invocar la skill `design-system` con el modo ya decidido (`system-and-mockups`) para crear `design-system/` desde Figma (README, brand, tokens, componentes, assets). Verificar que `README.md` dice `Mode: system-and-mockups`, `Revision: 1` y `Approval: pending`.
- [x] 2.3 Renderizar `components.html` a 390x844 y 1440x900, guardar las capturas en `design-system/previews/` y revisarlas. Verificar mostrando las imágenes y el enlace al HTML.
- [x] 2.4 Obtener la aprobación explícita de Juan Cruz y registrarla (`Approval: approved (fecha, por Juan Cruz)`). Verificar leyendo el README. Aprobado por Juan Cruz el 2026-12-01 (revisión 2, commit 0903400, con los pendientes TBD anotados).

## 3. Mockups de la navegación y los componentes base (puerta de aprobación)

- [x] 3.1 Escribir el brief del diseño (audiencia, tarea, pantallas y estados, tamaños, tokens y restricciones) con la barra lateral decidida en D13. Verificar que cubre todas las rutas del spec `gui-web-shell`.
- [x] 3.2 Crear en `mockups/` el HTML y CSS locales de la navegación en ambos anchos, el cambio de idioma, la pantalla provisoria y los estados de los componentes base, con README y `Approval: pending`. Verificar que importan `design-system/tokens.css` y no copian valores.
- [x] 3.3 Renderizar a 390x844 y 1440x900 y guardar en `mockups/previews/`. Verificar mostrando las capturas y los enlaces.
- [x] 3.4 Obtener la aprobación explícita de Emiliano Caceres sobre la revisión mostrada y completar en `design.md` la sección `UI Mockups` (revisión del sistema, aprobación, vista previa). No se empieza el grupo 4 sin esto. Aprobado el 2026-12-01 por Emiliano Caceres.

## 4. Estructura, textos y rutas

- [x] 4.1 Crear `web/src/{shell,ui,i18n,styles}` e importar `design-system/tokens.css` desde los estilos globales. Agregar la prueba que rechaza colores, fuentes y medidas literales en los CSS. Verificar con `npm test`, incluyendo un archivo de prueba que debe fallar.
- [x] 4.2 Implementar los diccionarios `es` y `en` en `web/src/i18n/` y el contexto de idioma, con el idioma inicial del navegador y sin guardar nada en el navegador. Verificar con pruebas de paridad de claves, de valores no vacíos, del cambio sin recargar y del almacenamiento bloqueado.
- [x] 4.3 Implementar la tabla de rutas en `web/src/shell/` con enrutador por hash, la pantalla provisoria y la de ruta inexistente. Verificar con una prueba que recorre todas las rutas del spec, incluida Agregar o crear, y otra que simula la recarga.

## 5. Componentes base y distribución

- [x] 5.1 Implementar en `web/src/ui/` botón (con sus estados), insignia de estado, pestañas, aviso, estado vacío y estado de carga, cada uno con su prueba y su chequeo de accesibilidad. Verificar con `npm test` y con un recorrido por teclado.
- [x] 5.2 Implementar la distribución: navegación lateral que se pliega en el ancho chico, selector de idioma, movimiento reducido y foco visible. Verificar con pruebas de navegación y comparando con los mockups aprobados.
- [x] 5.3 Incluir fuentes e íconos dentro del paquete. Verificar que la salida compilada no tiene URLs externas ni scripts en línea (prueba de 1.4) y, con el servidor de desarrollo, que el navegador no registra pedidos a otro origen.
- [x] 5.4 Actualizar `web/README.md` con la estructura de carpetas, cómo agregar una ruta y cómo agregar un texto. Verificar siguiendo los pasos para sumar una ruta de prueba y revertirla.

## 6. Verificación final

- [x] 6.1 Correr `npm run typecheck`, `npm test`, `go vet ./...`, `go test ./...` y `openspec validate gui-frontend-base --strict`. Verificar que todo termina sin errores y anotar lo que no se pudo correr (por ejemplo Linux y macOS). Resultado 2026-12-01: typecheck, 76 pruebas de Vitest, `go vet ./web/...`, `go test ./web/...` (con `ACTIVE_STACK_REQUIRE_WEB=1` sobre la salida real) y `openspec validate --strict` en verde. No corrido: `go test ./...` completo (varios paquetes escriben en la instalación real de la máquina; lo cubre la CI) ni compilación en Linux y macOS (la hace el workflow de release).
- [x] 6.2 Verificación visual: con el servidor de desarrollo, capturar cada pantalla a 390x844 y 1440x900, revisar la consola y los pedidos de red, y guardar en `mockups/verify/`. Verificar comparando con los mockups y listando diferencias por prioridad; si no hay navegador, registrar `Visual verify: manual` con la lista de comprobación.
- [x] 6.3 Registrar en `design.md` el resultado de `Visual verify` y detener el servidor que se haya levantado. Verificar leyendo la sección.

## Workflow follow-up

- Actualizar la ficha GUI-04 con los criterios cumplidos, la evidencia y la prueba 4: es un documento de seguimiento y va a `main` en una rama `docs/gui-04-<tema>`.
- Abrir el PR hacia `main-UI` con la etiqueta `UI`, la plantilla `ui.md` y revisión de Matías Torres. Commits convencionales y sin atribución de coautoría; commitear solo con el visto bueno del responsable.
- Antes de archivar, registrar tiempo, tokens y costo con la skill `active-delivery`.
- Archivar el change después de la revisión y verificar el resultado archivado.
