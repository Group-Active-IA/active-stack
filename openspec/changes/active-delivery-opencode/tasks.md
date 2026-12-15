## 1. Comprobaciones antes de codificar (OpenCode 1.18.32, carpeta de usuario aislada, datos sintéticos)

- [x] 1.1 Confirmar que un archivo de `instructions` alcanza a `build`, `plan`, un agente primario con prompt propio y un subagente, y que `~/.claude/CLAUDE.md` se sigue cargando
- [x] 1.2 Confirmar que la ruta relativa de `instructions` se resuelve desde un subdirectorio del proyecto
- [x] 1.3 Confirmar cómo se listan y exportan las sesiones de subagentes

## 2. Catálogo y skill (pruebas primero)

- [x] 2.1 Separar T-F7-1: `active-delivery` con Codex, Claude y OpenCode; `active-roadmap` sin cambios
- [x] 2.2 Ajustar las pruebas de instalación y actualización de la skill y sumar `opencode` en el catálogo
- [x] 2.3 En `SKILL.md`, indicar `openspec init --tools opencode`, con prueba de contrato
- [x] 2.4 En `usage-accounting.md`, agregar OpenCode: campos, filtro y subagentes, con prueba de contrato

## 3. Guía de activación (MEDIO)

- [x] 3.1 Pruebas: se agrega una vez, reinstalar no cambia bytes, conserva las entradas propias, no toca `AGENTS.md` y la copia previa es la original
- [x] 3.2 Implementar D1 y D2 en `InjectPrimaryAgent`
- [x] 3.3 Regenerar el golden T-F7-2 y explicar en la prueba por qué cambian solo los archivos de OpenCode

## 4. Desinstalar y verificar (ALTO)

- [x] 4.1 Pruebas: desinstalar deja las entradas propias, el rollback restaura y los otros agentes no cambian
- [x] 4.2 Implementar D3 en `internal/uninstall`
- [x] 4.3 Agregar el chequeo `Soft` de `verify` con su prueba

## 5. Verificación real y cierre

- [ ] 5.1 Compilar e instalar en la carpeta aislada; `opencode debug skill` muestra la skill desde `.config/opencode/skills`
- [ ] 5.2 Con `build`: un arreglo acotado recomienda ODD, un cambio de contrato recomienda SDD y ambos esperan confirmación
- [ ] 5.3 Un subagente con encargo acotado no se frena a pedir el modo
- [ ] 5.4 Correr el validador de equipo desde la ruta instalada
- [ ] 5.5 Medir una sesión con subagente y validarla con `usage.py`
- [ ] 5.6 Reinstalar no duplica y desinstalar deja `opencode.json` y `AGENTS.md` como estaban
- [ ] 5.7 `go test ./...` y `openspec validate active-delivery-opencode --strict`
- [ ] 5.8 Actualizar `plan-trabajo-en-equipo.md` (§3.10 y §10), `equipo.md`, `README.md` y `CHANGES.md`
- [ ] 5.9 PR a `main` y registro de tiempo y tokens antes de archivar
