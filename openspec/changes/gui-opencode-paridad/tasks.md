# Tasks

Rama `ui51-gui-opencode-paridad-UI`, PR a `main-UI`. TDD: cada tarea empieza por la prueba, con mensajes ACP grabados y sintéticos.

## 1. Verificaciones previas (antes de cualquier código)

- [ ] 1.1 Prueba acotada de `opencode serve` frente a ACP; si cambia el diseño, vuelve a revisión
- [ ] 1.2 Comprobar el agente propio por `OPENCODE_CONFIG_CONTENT` con configuraciones permisivas, globales y de proyecto, en Windows y Linux
- [ ] 1.3 Reproducir las fallas de la revisión: subagente, archivo nuevo, shell en comandos y `allow_always`
- [ ] 1.4 Qué permiten leer y buscar las reglas copiadas, incluido `.env`
- [ ] 1.5 Reproducir el `session/prompt` sin respuesta después de `session/load`, también desde otra carpeta

## 1B. Correcciones de seguridad (crítico; con el diseño aprobado)

- [ ] 1B.1 Niveles restrictivos con agente propio, reglas copiadas y versión verificada, con pruebas de rechazo
- [ ] 1B.2 Rechazar el shell embebido en argumentos y filtrar los comandos que lo usen
- [ ] 1B.3 Aceptar la creación de archivos (`oldText: ""`)
- [ ] 1B.4 Interrumpir un turno bloqueado

## 2. Modelo, modo y comandos

- [ ] 2.1 Catálogo de modelos y cambio de modelo en el driver
- [ ] 2.2 Modos informados por la sesión y cambio entre turnos
- [ ] 2.3 Catálogo de comandos y envío de «/»
- [ ] 2.4 Selectores en la pantalla y sus pruebas

## 3. Actividad en vivo

- [ ] 3.1 Streaming de texto y razonamiento
- [ ] 3.2 Herramientas con salida, código de salida e imágenes
- [ ] 3.3 Lista de tareas, tokens, contexto y costo

## 4. Adjuntos

- [ ] 4.1 Imágenes según la capacidad informada
- [ ] 4.2 Texto de PDF

## 5. Permisos y conversaciones guardadas

- [ ] 5.1 Aprobaciones de herramientas; «en esta sesión» recordado por el driver, respondiendo `allow_once`
- [ ] 5.2 Historial y retomar, generalizando lo que hoy es solo de Codex

## 6. Cierre

- [ ] 6.1 `go test ./...`, `go vet ./...`, pruebas y build web
- [ ] 6.2 Prueba en el panel real con OpenCode, a 390×844 y 1440×900
- [ ] 6.3 Actualizar `docs/gui/` y corregir `opencode-modos-2026-12-07.md`
