# Tasks

Rama `ui02-gui-servidor-seguro-UI`, base y PR `main-UI`. Governance alto. Cada grupo escribe primero la prueba que falla. Las pruebas corren con `HOME`, `USERPROFILE`, `LOCALAPPDATA` y `APPDATA` en una carpeta temporal.

## 1. Aprobación

- [x] 1.1 Registrar en `design.md` la aprobación de Gianfranco: artefactos, puerto 7420, vencimiento de 2 minutos, toques fuera de la UI (decisión 7) y mockup (sección «UI Mockups»); verificar que no queda nada «pendiente» ni «propuesto»

## 2. Controles de pedidos

- [x] 2.1 Crear `internal/gui/server` con la cadena de controles y las cabeceras de seguridad; verificar con pruebas de los escenarios de `Host`, `Origin`, procedencia y cabeceras
- [x] 2.2 Exigir sesión en todo salvo la lista cerrada de rutas públicas; verificar con pruebas de sin cookie, cookie falsa y ruta desconocida

## 3. Acceso

- [x] 3.1 Implementar el código de un solo uso y el canje; verificar los escenarios de usado, vencido (con reloj inyectado), incorrecto y simultáneos
- [x] 3.2 Emitir la sesión en memoria y servir `GET /api/v1/meta`; verificar atributos de la cookie, respuesta con versión y rechazo tras reiniciar
- [x] 3.3 Agregar la página de acceso mínima en `es` y `en`, sin estilos ni código en línea, que canjea el fragmento y lo borra; verificar con una prueba de lo servido y de que cumple la política de contenido

## 4. Comando

- [x] 4.1 Crear `cmd/active-stack/gui.go` con `--port`, `--no-open`, `--lang` y `--help`, y el caso `gui` en `main.go`; verificar pruebas de flags inválidos e idioma, y paridad de `internal/i18n`
- [x] 4.2 Implementar el aviso de puerto no disponible y la oferta; verificar con un puerto ocupado en la prueba: aceptar, rechazar y entrada cerrada
- [x] 4.3 Abrir el navegador por sistema con un lanzador reemplazable en pruebas, y apagar ante interrupción; verificar fallo de apertura, `--no-open`, puerto liberado y salida sin la sesión ni el código repetido

## 5. Credenciales

- [x] 5.1 Escribir la prueba estructural de `import` y llamadas; verificar que falla al agregar a propósito una lectura de archivo y vuelve a pasar al quitarla
- [x] 5.2 Escribir la prueba con credenciales señuelo en una carpeta de usuario temporal; verificar que recorre todas las rutas registradas

## 6. Verificación integral

- [x] 6.1 Correr `go test ./...` y `go vet ./...` en Windows y en Linux, y `openspec validate gui-servidor-seguro --strict`; registrar comandos y salida en `verification.md`, indicando lo que no se haya corrido
- [x] 6.2 Probar en Windows con un navegador real: apertura con el fragmento, canje, atributos de la cookie, segundo uso rechazado, pedido desde otro puerto rechazado y `netstat` mostrando solo `127.0.0.1`; registrar en `verification.md`
- [x] 6.3 Contrastar cada criterio de `knowledge-base/entrega/GUI-02.md` con su prueba en `verification.md`
- [x] 6.4 Pedir la revisión adversarial de seguridad del diff y resolver o anotar cada hallazgo en `verification.md`

## 7. Arreglos de la revisión de seguridad

- [x] 7.1 Comparar la ruta tal como llegó con la lista pública y rechazar la forma absoluta (M1, I1), con pruebas previas que fallaron
- [x] 7.2 Subir el límite de cabeceras a 1 MiB (B1), con prueba previa que falló
- [x] 7.3 Cerrar la prueba de credenciales: listas de funciones permitidas, lanzador en su propio archivo y prueba de punta a punta (A1)
- [x] 7.4 Agregar los casos que faltaban y comprobar rompiendo cada control (M4)
- [x] 7.5 Repetir la verificación en Windows, Linux y navegador, y registrar el resultado

## Workflow follow-up

- Abrir el PR a `main-UI` con la plantilla de la interfaz y la etiqueta `UI`; revisa Giuliano.
- Publicar el estado de la ficha y de `CHANGES.md` en `main` con una rama `docs/gui-02-<tema>`, y actualizar ClickUp con vista previa y confirmación.
- Completar la evidencia de uso en `usage/` y validarla antes de archivar.
