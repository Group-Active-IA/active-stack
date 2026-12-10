## 1. Driver y compositor

- [x] 1.1 Probar la interrupción mediante RPC, la carrera con el arranque, el estado en reposo y las notificaciones tardías con pruebas del driver.
- [x] 1.2 Invalidar preguntas y permisos del turno interrumpido y comprobar con fixtures que un turno posterior solicita su propia revisión del diff.
- [x] 1.3 Comprobar con pruebas del compositor que la cola conserva dos seguimientos durante la interrupción y el sondeo. Simular un fallo de envío y verificar orden, reintento y borrador.

## 2. Verificación integrada

- [x] 2.1 Compilar y comprobar en una GUI descartable la interrupción y la continuación con Codex autenticado. Registrar versión, recorrido y resultado.
- [x] 2.2 Ejecutar las suites de regresión y validar el change con `openspec validate gui-codex-interrupcion --strict`. Ver resultados y fallos de línea base en [verificación](verification.md).

## Workflow follow-up

- Rama `ui28-gui-codex-interrupcion-UI` y PR a `main-UI`, con revisión independiente y checks requeridos.
- Validar la evidencia de uso y el SHA de merge antes de archivar.
