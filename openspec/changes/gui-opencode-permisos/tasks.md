## 0. Aprobación (crítico)

- [ ] 0.1 Aprobación explícita de este change antes de escribir código

## 1. Driver (TDD, con mensajes sintéticos)

- [ ] 1.1 Heredar los `deny` con `opencode debug agent build`, con pruebas de fallo cerrado
- [ ] 1.2 Armar el perfil y el entorno de arranque, combinando `OPENCODE_CONFIG_CONTENT`
- [ ] 1.3 Probar los patrones en subcarpetas y en una carpeta sin Git, también los heredados
- [ ] 1.4 Comprobar versión y agente actual de la sesión
- [ ] 1.5 Creación de archivo con `oldText` vacío

## 2. Pantalla

- [ ] 2.1 Capacidad «solo edita», aviso en ES y EN, y quitar «permisos amplios»
- [ ] 2.2 Motivo claro cuando el chat no está disponible

## 3. Verificación

- [ ] 3.1 Prueba en vivo opcional con `opencode acp` y modelo falso local: comando, subagente, MCP, `.env`, ruta externa, `deny` de la persona, archivo nuevo y «Solo leer»
- [ ] 3.2 `go test ./...`, `go vet ./...`, pruebas, typecheck y build web
- [ ] 3.3 Panel real a 390×844 y 1440×900
- [ ] 3.4 Actualizar `docs/gui/` y registrar tiempo y tokens antes de archivar
- [ ] 3.5 PR a `main-UI` marcado `[revisar]`
