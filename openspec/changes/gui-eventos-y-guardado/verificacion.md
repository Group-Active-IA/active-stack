# Evidencia GUI-16

- Producto `16ba70c`; incluye GUI-15 `9885b6b`, cuyo PR #129 verificó la terminal nativa en Linux y Windows en la corrida `46702095393`.
- Go completo, vet, build y `go test -race ./internal/gui/session` pasaron con configuración temporal. Se omitió localmente solo TestAddToUserPath por la excepción acordada. Web typecheck, 108 pruebas, Vite build y OpenSpec strict pasaron.
- [Browser E2E](mockups/verify/README.md): desconexión visible por un fallo de lectura, reanudación desde el mismo cursor, recarga sobre el mismo proceso y sin eco duplicado, estado de proceso terminado, copia efectiva tras consentimiento y eliminación del archivo de salida sin eliminar metadata.
- Las pruebas de almacenamiento cubren el límite de 256 KiB, datos apagados por defecto, aislamiento entre perfiles, rechazo de raíces redirigidas y acceso al historial por proyecto.
- La copia se guarda en la carpeta privada del perfil. El archivo de salida no se crea mientras el guardado está desactivado.

## Uso

- Inicio: 2026-12-01T17:17:06Z.
- Cierre del bloque: $(date -u +%FT%TZ).
- Cliente: Codex. Contadores de tokens atribuibles pendientes.
