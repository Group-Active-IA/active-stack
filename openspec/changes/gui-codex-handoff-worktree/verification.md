# Evidencia inicial

En macOS con Codex App Server 0.176.0-alpha.10 y un proveedor Responses en loopback, un hilo guardado se reabrió primero en otro worktree y luego en el checkout. En ambos cambios, App Server devolvió el mismo ID y el nuevo `cwd`, y el proveedor recibió el marcador contextual de la conversación previa. El archivo seguido modificado y el no seguido continuaron en el checkout. El archivo seguido del worktree mantuvo su versión original.

El protocolo permitió cambiar la carpeta efectiva. La prueba de producto comprueba por separado la selección y copia de archivos.

## GUI compilada

- Chrome con el App Server instalado y un proveedor Responses local. En 1440 × 900 y 390 × 844, la vista previa mostró el destino y dos archivos seleccionables. El botón confirmó la copia de un archivo seguido modificado y otro no seguido. Se comprobaron los bytes en los dos directorios y el aviso de recuperación en la sesión nueva.
- El trayecto de ida y vuelta preservó el ID del hilo y el marcador de contexto. Un destino con un archivo nuevo produjo HTTP 409 y conservó el archivo. Sin conflictos se reabrió el hilo en el destino.
- Los fixtures de Go comprobaron copias anteriores accesibles, rollback de archivos recién creados, conservación de una escritura concurrente y rechazo de flags Git que ocultan cambios, cálculo de estado sin ejecutar un filtro local configurado y rechazo de rutas protegidas. Pasaron Go, Go con detector de carreras en los paquetes afectados, vet, 377 pruebas web, typecheck y OpenSpec estricto. Los recorridos nativos se realizaron en macOS con volúmenes compatibles con enlaces duros.

## Verificación sobre main-UI

En `8904bc2`, Chrome y App Server con un proveedor local verificaron la copia de archivos seguidos y no seguidos, origen intacto, ida y vuelta con el mismo ID de hilo y contexto, y rechazo del destino con cambios. Se verificaron Go con detector de carreras, las 404 pruebas web, TypeScript, build y OpenSpec estricto.

## Segunda revisión

La vista previa lista los archivos de subcarpetas con su motivo y conserva la selección de archivos válidos. En un repositorio descartable se comprobó que `git status` y `git add -A` omiten las copias de recuperación, que siguen disponibles en disco. Pasaron Go con detector de carreras, TypeScript, 407 pruebas web y OpenSpec estricto.
