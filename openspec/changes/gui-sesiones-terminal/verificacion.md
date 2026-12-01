# Verificación de GUI-15

## Prueba 3 · plataforma

- macOS amd64, sonda nativa de Fase 0: `python3 prueba-pty-unix-gui15.py`. Pasaron entrada/salida, cambio a 31 × 112 y cierre/recolección.
- macOS amd64, producto: `go test -v ./internal/gui/session`. La prueba nativa comprueba stdin/stdout como terminal real, entrada/salida, cambio de tamaño y cierre/espera del proceso.
- Windows amd64: compilación cruzada del producto PTY y binario de pruebas, y vet específicos pasaron. La prueba nativa se ejecuta en el runner Windows del PR. Linux ejecuta la misma sonda de producto en su runner.
- Termux: **NO VERIFICADO** por falta de entorno real y declarado sin soporte de terminal integrada en esta revisión. El backend Android no anuncia programas.

## Producto

- Commit de producto `0420cb3`; integración con GUI-13 actualizada en `cf3ccb0`.
- Pasaron Go completo con perfil temporal y la exclusión acordada de TestAddToUserPath, vet y build después de incorporar GUI-13. Pasaron typecheck, 106 pruebas web y Vite build. OpenSpec strict pasó.
- [Chromium, PTY y comparación visual](mockups/verify/README.md): inicio con proyecto registrado, entrada real, salida del pseudoterminal, SDD/ODD, ambos tamaños y cierre sin proceso restante.
- Las pruebas de servidor confirman que la cookie sola no autoriza las operaciones de consola.
- Dependencias: [PTY Unix](https://github.com/creack/pty), [xterm.js](https://xtermjs.org/docs/) y ConPTY a través de Windows/x/sys.

## Uso

- Inicio: 2026-12-01T17:03:21Z.
- Cierre del bloque de implementación: $(date -u +%FT%TZ).
- Cliente: Codex. Contadores atribuibles pendientes.
