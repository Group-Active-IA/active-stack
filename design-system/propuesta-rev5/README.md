# Propuesta de revisión 5 (BORRADOR, sin aprobar)

Estado: `Approval: pending`. No reemplaza la revisión 4 vigente hasta que Juan Cruz la apruebe por escrito.

Qué muestra [shell-proyecto.html](shell-proyecto.html): el shell de un proyecto con el layout A.
- Barra de íconos, encabezado de dos filas (estado y «necesita tu atención» arriba; carpeta e insignias abajo).
- Riel de recorrido por fases (solo si el proyecto usa Fundación).
- Chat con filas de herramienta en lenguaje llano (Calmo) o técnico (Detallado), permiso con diff, compositor con chips.
- Inspector con seis secciones, solo en Detallado.
- Usa solo los tokens y la paleta de la revisión 4. Es un borrador en HTML: no es la pantalla real.

Capturas: `calmo-1440x900.png`, `detallado-1440x900.png`, `calmo-390x844.png`.
No verificado: contraste con las herramientas del repo, teclado, lector de pantalla.

## Cambios tras la primera revisión (2026-12-07)
- **Sin emojis.** Íconos de línea (trazo 1.75, esquinas redondeadas). En la interfaz real se usa el set propio `web/src/ui/Icono.tsx`, que ya está en el repo; se le suman los que falten (lápiz, escudo, clip, flecha) con el mismo trazo. No se agrega librería de íconos: una dependencia más no aporta nada que ese set no pueda dar.
- **Permisos junto al chat.** El compositor lleva un selector de permisos como el de Claude: «Pedir permiso para editar» (por defecto), «Solo leer» y «Permitir ediciones». Cambiar el nivel es governance ALTO (F6): no se implementa hasta que se apruebe la propuesta de seguridad.
