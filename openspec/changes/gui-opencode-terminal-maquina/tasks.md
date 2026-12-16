# Tasks

Rama `ui53-gui-opencode-terminal-UI`, PR a `main-UI`. TDD: cada tarea empieza por la prueba, con salidas sintéticas de la CLI.

## 1. Verificaciones previas

- [x] 1.1 Qué conversaciones lista `opencode session list` según la carpeta y los worktrees, y con qué máximo
- [x] 1.2 Que la TUI abre con `--session` una conversación vacía creada por `session/new` y que persiste
- [ ] 1.3 Formato de `agent list`, `debug agent` y `auth list` en Windows y Linux

## 2. Modelo y agente

- [x] 2.1 Lectura acotada del catálogo de modelos y agentes
- [x] 2.2 Validación en el servidor y argumentos de arranque
- [x] 2.3 Selectores de terminal y preferencias

## 3. Conversaciones

- [x] 3.1 Lista del proyecto y continuar con `--session`, con pruebas de rechazo
- [x] 3.2 Crear la conversación antes de abrir la terminal; reanudar y cambiar de modelo

## 4. Máquina e inspector

- [x] 4.1 Estado de proveedores
- [ ] 4.2 Tareas en el inspector (después del PR 208)

## 5. Cierre

- [x] 5.1 `go test ./...`, `go vet ./...`, pruebas y build web
- [ ] 5.2 Prueba en el panel real con OpenCode, a 390×844 y 1440×900, incluidas las áreas sin cambios
- [ ] 5.3 Actualizar `docs/gui/`

## Evidencia (2026-12-15, Windows, OpenCode 1.18.32, perfil aislado)

- `session list` lista las conversaciones del proyecto (incluye subcarpetas) y el panel filtra por carpeta con un máximo de 200.
- La TUI abre con `--session` una conversación vacía creada por `session/new`; persiste.
- En el panel: agentes y modelos reales, terminal con `plan`, cierre, reanudar la misma conversación y lista para continuar; 800×600 y 390×844.
- Pendiente: 1.3 en Linux, 1440×900, 4.2 (tras el PR 208) y 5.3.
- Límite: una terminal en un worktree separado abre sin identidad (la copia no existe al crear la conversación), así que no ofrece reanudar.
