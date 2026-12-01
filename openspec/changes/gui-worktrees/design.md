## Selección de carpeta

El servidor lee un proyecto registrado y devuelve ruta, rama y sesiones activas en el mismo directorio. Cuenta por identidad del directorio, incluso si dos entradas llegan con rutas distintas al mismo destino. Al iniciar, vuelve a contar bajo el lock del gestor. Si hay otra sesión y se pidió compartir sin reconocerlo, devuelve HTTP 409 con un código específico. El cliente vuelve a consultar el estado y muestra el aviso.

Un worktree nuevo se crea solo tras confirmación, dentro del almacenamiento local del panel. Se parte del commit HEAD del Git registrado y se asigna una rama local nueva derivada del ID aleatorio. Solo se permite desde la raíz Git registrada, con Git disponible y un commit válido. La consulta de meta no crea carpetas. Esta selección de carpeta no reserva ni modifica fichas ni sus ramas en el modo equipo.

## Retención

Si Git creó el worktree, la carpeta y la rama permanecen después de cerrar la sesión o de que falle el inicio del agente. Un proceso externo puede escribir en cualquier momento. Conservar ambos evita la carrera entre inspección y borrado y permite que la persona decida cuándo retirar su worktree.

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado y capturas](mockups/approved/index.html), paquete `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, [capturas y comparación](mockups/README.md))
