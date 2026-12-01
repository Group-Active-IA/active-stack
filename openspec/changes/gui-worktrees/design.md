## Selección de carpeta

El servidor lee un proyecto registrado y devuelve ruta, rama y sesiones activas en el mismo directorio. Cuenta por identidad del directorio, incluso si dos entradas llegan con rutas distintas al mismo destino. Al iniciar, vuelve a contar bajo el lock del gestor. Si hay otra sesión y se pidió compartir sin reconocerlo, devuelve HTTP 409 con un código específico. El cliente vuelve a consultar el estado y muestra el aviso.

Un worktree nuevo se crea solo tras confirmación, dentro del almacenamiento local del panel. Se parte del commit HEAD del Git registrado y se asigna una rama local nueva derivada del ID aleatorio. Solo se permite desde la raíz Git registrada, con Git disponible y un commit válido. La consulta de meta no crea carpetas. Esta selección de carpeta no reserva ni modifica fichas ni sus ramas en el modo equipo.

## Limpieza

La sesión conserva el directorio si sigue usándolo otra terminal, si Git no confirma la propiedad y la limpieza, o si hay cambios registrados, no registrados, no rastreados, ignorados o señales del índice que podrían ocultarlos. Se rechazan rutas ajenas, symlinks internos del almacén y ramas que ya no pertenecen a la sesión. Solo se usa `git worktree remove` sin fuerza, sin borrar la rama. En un fallo de limpieza se conserva el árbol.

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado y capturas](mockups/approved/index.html), paquete `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, [capturas y comparación](mockups/README.md))
