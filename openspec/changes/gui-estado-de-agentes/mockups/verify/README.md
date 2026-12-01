# Verificación visual de Estados de agentes

2026-12-01. Chromium sobre el binario darwin/amd64 de `a68f2a2`. Se usó un perfil temporal con respuestas de CLI y un registro de instalación controlados.

| Viewport | Mockup aprobado | Aplicación | Resultado |
|---|---|---|---|
| 1440 × 900 | [Escritorio](../GUI-07/previews/desktop.png) | [Escritorio](desktop.png) | Cuatro columnas con etiquetas claras y sin desbordamiento horizontal. |
| 390 × 844 | [Móvil](../GUI-07/previews/mobile.png) | [Móvil](mobile.png) | Tres estados con sus etiquetas en cada fila, sin desbordamiento horizontal. |

Reproducción: arrancar la interfaz con un HOME temporal, abrir la URL de acceso y entrar a Esta máquina → Agentes. Comparar las tres columnas y reducir el viewport a 390 × 844. El fixture permite ver un agente disponible y configurado, otro disponible y sin configuración, y un tercero configurado cuyo ejecutable falta.

Diferencias menores:

- La aplicación reutiliza la navegación y el selector de GUI-04 y la escala de la interfaz. El mockup usa una barra lateral reducida y datos de ejemplo.
- La tabla usa los agentes del catálogo, con una nota que explica el origen de la configuración.
- Las etiquetas informativas usan el tono compartido. El mockup usa neutro para estados negativos y amarillo para incertidumbre.

La verificación cubrió la vista Agentes. Dependencias y Backups se preservan de GUI-06.
