## Context

GUI-29 aporta hilos guardados de Codex con origen y carpeta comprobados. La búsqueda nativa por título del App Server no abarca los mensajes de un hilo.

## Decisions

- Recorrer páginas de hilos autorizados y comparar la rama guardada y el texto de mensajes accesibles. Leer el texto a demanda desde el App Server.
- Acotar el trabajo de cada petición y conservar la posición de búsqueda en un cursor. Aplicar al abrir un resultado las mismas comprobaciones de proyecto que usa la reanudación.
- Reutilizar la vista de transcripciones y mostrar resultados, estado vacío y errores. Decision: no (project policy).

## Risks / Trade-offs

- Una consulta de texto puede requerir más de una petición antes de encontrar una coincidencia. La GUI conserva la búsqueda mientras ofrece cargar otra página.
