# Verificación de Resumen y Arneses

2026-12-01. Chromium sobre darwin/amd64, código `414fd65`. Se abrió y registró una carpeta temporal con un repositorio Git, un estado de fundación, OpenSpec y un registro de instalación controlado.

| Vista | Escritorio 1440 × 900 | Móvil 390 × 844 |
|---|---|---|
| Resumen | [Captura](resumen-desktop.png) | [Captura](resumen-mobile.png) |
| Arneses | [Captura](arneses-desktop.png) | [Captura](arneses-mobile.png) |

Se comparó con el [HTML aprobado](../GUI-13/index.html), sus [capturas de Resumen](../README.md) y la variante Arneses del mismo HTML. Las dos vistas usan dos columnas en escritorio y una en móvil, sin desbordamiento horizontal. Chromium cargó la rama real, las fases y las dos procedencias de arneses sin excepciones.

Diferencias menores: navegación y título mantienen el estilo de GUI-04. Repositorio y Fundación se reparten el espacio en columnas iguales y las listas de etiquetas usan dos columnas también en móvil. La aplicación muestra nombres y descripciones del catálogo, fichas de entrega y diseño si existen, y el origen de los arneses heredados.

Reproducción: abrir una carpeta de prueba que contenga Git y OpenSpec en Proyectos, seleccionar el proyecto y alternar Resumen/Arneses a ambos tamaños. El caso de una versión incompatible está cubierto mediante pruebas web y de proveedor.
