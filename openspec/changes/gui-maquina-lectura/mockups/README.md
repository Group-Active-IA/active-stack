# Esta máquina · GUI-06

Sistema de diseño revisión 2. Aprobación de Matías Torres, 2026-12-01. Paquete aprobado con manifiesto SHA-256 `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.

Abrir [mockup aprobado](approved/index.html) y consultar las capturas [móvil](approved/previews/mobile.png) y [escritorio](approved/previews/desktop.png). La referencia es Fusión de Interfaz Active Stack, reproducida en p05 y p07 de la propuesta.

## Verificación del producto

Chrome headless mediante Playwright. Ejecutable real construido fuera del repositorio y abierto por el flujo de acceso habitual. HOME temporal con un manifiesto de prueba. Los seis recorridos muestran el panel correspondiente y mantienen el ancho de viewport. La API respondió 200. Se cerraron el servidor y Chrome. Durante el canje se canceló la solicitud de metadatos al navegar. Chrome pidió `/favicon.ico` y recibió 404 del shell base. Sin excepciones JavaScript ni errores del endpoint de máquina.

| Panel | 390 × 844 | 1440 × 900 |
|---|---|---|
| Agentes | [captura](verify/mobile-agentes.png) | [captura](verify/desktop-agentes.png) |
| Dependencias | [captura](verify/mobile-dependencias.png) | [captura](verify/desktop-dependencias.png) |
| Backups | [captura](verify/mobile-backups.png) | [captura](verify/desktop-backups.png) |

Diferencias menores: el shell base incluye selector de idioma, indicador local y navegación completa. En móvil la altura del encabezado del shell varía al alternar entre paneles cortos y largos, mientras el encabezado del mockup es fijo. Se reproduce alternando Backups y Agentes a 390 × 844. El producto reemplaza los datos de ejemplo y las notas de revisión por las lecturas del equipo. La etiqueta negativa dice «No detectado en PATH» porque esa es la fuente disponible.
