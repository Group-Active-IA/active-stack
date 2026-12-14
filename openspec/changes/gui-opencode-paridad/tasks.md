# Tasks

Rama `ui51-gui-opencode-paridad-UI`, PR a `main-UI`. TDD: cada tarea empieza por la prueba, con mensajes ACP grabados y sintéticos.

## 1. Verificaciones previas

- [ ] 1.1 Verificar cómo forzar `ask` en `opencode acp` sin tocar archivos del usuario
- [ ] 1.2 Reproducir el `session/prompt` sin respuesta después de `session/load`
- [ ] 1.3 Verificar cuánto dura `allow_always`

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

- [ ] 5.1 Aprobaciones de herramientas y «en esta sesión», con pruebas de rechazo
- [ ] 5.2 Nivel «pedir permiso» según 1.1 (requiere aprobación previa)
- [ ] 5.3 Historial y retomar, generalizando lo que hoy es solo de Codex

## 6. Cierre

- [ ] 6.1 `go test ./...`, `go vet ./...`, pruebas y build web
- [ ] 6.2 Prueba en el panel real con OpenCode, a 390×844 y 1440×900
- [ ] 6.3 Actualizar `docs/gui/` y corregir `opencode-modos-2026-12-07.md`
