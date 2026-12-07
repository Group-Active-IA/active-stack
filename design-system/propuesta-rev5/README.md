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

## Segunda revisión (2026-12-07)
- El selector de permisos muestra los **modos reales de Claude** (Manual, Planificación, Aceptar ediciones, Automático, Omitir permisos), verificados con el CLI instalado. Cada agente muestra los suyos.
- Menú «/» con los comandos y skills que informa el agente, con los de Active Stack separados.
- Capturas: `detallado-1440x900.png` (con modos de permisos), `calmo-1440x900.png` (con menú «/»), `oscuro-1440x900.png` (tema oscuro, borrador de la revisión 6).
- Siguen sin aprobar. No verificado: teclado y lector de pantalla sobre esta maqueta.

## Barra lateral de íconos (borrador, sin aprobar)

Maqueta: [barra-iconos.html](barra-iconos.html). Se abre con un servidor local de la carpeta `design-system/`. Parámetros: `?abierta=1` y `?tema=oscuro`.

- **Plegada** (3,75 rem): solo íconos del set propio, con el nombre al pasar el mouse o al enfocar con el teclado. La sección activa lleva una marca de acento a la izquierda.
- **Abierta** (13,5 rem): ícono y texto, con los rótulos «General» y el nombre del proyecto.
- El botón de abajo la alterna y la elección se recuerda. Con movimiento reducido no hay animación.
- Preferencias y el estado «Solo en esta máquina» quedan abajo. En la barra plegada el estado es un punto.
- Capturas: `barra-plegada-claro.png`, `barra-abierta-claro.png`, `barra-plegada-oscuro-foco.png`.

Aprobada por Juan Cruz (2026-12-07, en la conversación) y aplicada a la interfaz real: arranca plegada, el nombre sale al pasar el mouse o enfocar con el teclado, la sección activa lleva una marca de acento y la elección se recuerda (`active-stack.barra`). Capturas reales: `real-barra-plegada.png` y `real-barra-nombre.png`.
