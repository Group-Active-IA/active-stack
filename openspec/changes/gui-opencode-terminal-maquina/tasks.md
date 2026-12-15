# Tasks

Rama `ui53-gui-opencode-terminal-UI`, PR a `main-UI`. TDD: cada tarea empieza por la prueba, con salidas sintéticas de la CLI.

## 1. Verificaciones previas

- [ ] 1.1 Qué conversaciones lista `opencode session list` según la carpeta y los worktrees, y con qué máximo
- [ ] 1.2 Que la TUI abre con `--session` una conversación vacía creada por `session/new` y que persiste
- [ ] 1.3 Formato de `agent list`, `debug agent` y `auth list` en Windows y Linux

## 2. Modelo y agente

- [ ] 2.1 Lectura acotada del catálogo de modelos y agentes
- [ ] 2.2 Validación en el servidor y argumentos de arranque
- [ ] 2.3 Selectores de terminal y preferencias

## 3. Conversaciones

- [ ] 3.1 Lista del proyecto y continuar con `--session`, con pruebas de rechazo
- [ ] 3.2 Crear la conversación antes de abrir la terminal; reanudar y cambiar de modelo

## 4. Máquina e inspector

- [ ] 4.1 Estado de proveedores
- [ ] 4.2 Tareas en el inspector (después del PR 208)

## 5. Cierre

- [ ] 5.1 `go test ./...`, `go vet ./...`, pruebas y build web
- [ ] 5.2 Prueba en el panel real con OpenCode, a 390×844 y 1440×900, incluidas las áreas sin cambios
- [ ] 5.3 Actualizar `docs/gui/`
