# Tasks

Rama `ui51-gui-opencode-paridad-UI`, PR a `main-UI`. TDD: cada tarea empieza por la prueba, con mensajes ACP grabados y sintéticos.

## 0. Condiciones (crítico)

- [ ] 0.1 `gui-opencode-permisos` (PR 212) aprobado e integrado
- [ ] 0.2 Aprobación explícita de este change, incluida la ampliación del perfil

## 1. Verificaciones previas

- [ ] 1.1 Que `GET /command` de `opencode serve` informa agente, subtarea y plantilla sin credenciales; evaluar ahí `serve` frente a ACP
- [ ] 1.2 `bash: ask` frente a redirecciones y comandos compuestos, en Windows y Linux
- [ ] 1.3 Que una conversación cargada acepta el agente del panel antes del primer mensaje
- [ ] 1.4 Reproducir el `session/prompt` sin respuesta después de `session/load`, también desde otra carpeta
- [ ] 1.5 Si la herramienta `skill` ejecuta shell embebido

## 2. Modelo y comandos

- [ ] 2.1 Catálogo de modelos y esfuerzo, y cambio en el driver
- [ ] 2.2 Catálogo de comandos verificados (servidor con contraseña), envío de «/» y rechazo de shell embebido y `@`
- [ ] 2.3 Selectores en la pantalla y sus pruebas

## 3. Actividad en vivo

- [ ] 3.1 Streaming de texto y razonamiento
- [ ] 3.2 Herramientas con salida, código de salida e imágenes
- [ ] 3.3 Lista de tareas, tokens, contexto y costo

## 4. Adjuntos

- [ ] 4.1 Imágenes según la capacidad informada
- [ ] 4.2 Texto de PDF

## 5. Ampliación del perfil y conversaciones guardadas

- [ ] 5.1 `bash`, `webfetch` y `skill` con aprobación y sus `deny` heredados, con pruebas de rechazo
- [ ] 5.2 Aprobaciones de herramientas y «en esta sesión», respondiendo `allow_once`
- [ ] 5.3 Historial y retomar con el agente del panel confirmado

## 6. Cierre

- [ ] 6.1 `go test ./...`, `go vet ./...`, pruebas y build web
- [ ] 6.2 Prueba en el panel real con OpenCode, a 390×844 y 1440×900
- [ ] 6.3 Actualizar `docs/gui/` y corregir `opencode-modos-2026-12-07.md`
