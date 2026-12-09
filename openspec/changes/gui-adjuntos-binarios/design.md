## Decisions

- **Solo bytes, nunca rutas**, para que un mensaje no sirva para leer el disco.
- **El tipo se toma del contenido** (firma del archivo), no de lo que declara el navegador.
- **Topes:** 5 archivos, 3,75 MiB por imagen, 6 MiB por PDF, 8 MiB en total.
- **Los eventos guardan nombre y tamaño**, no el contenido.
- **La miniatura se dibuja en un canvas**: la política de contenido del panel no se afloja.
- Decision: no (project policy), sin maqueta por cambio.

## Risks / Trade-offs

- En «Anteriores», un mensaje cuya línea de transcripción supera 4 MiB no se muestra.
- Codex y OpenCode quedan sin imágenes ni PDF `(TBD)`.
