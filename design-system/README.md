# Sistema de diseño de Active Stack

Mode: system-only
Revision: 4
Approval: approved (2026-12-04, por el usuario)

Base visual de la interfaz de Active Stack. La usa el frontend de `web/`. Desde el 2026-12-02 los cambios visuales no requieren mockup por pantalla: se guían por el sistema de diseño, las reglas de estructura y un contrato corto por pantalla.

Las skills de diseño (Impeccable, emil-design-eng) proponen; este sistema decide. Si una propuesta se aparta de los tokens, se sube `Revision:` y se registra en el historial. Procedimiento en `docs/gui/Estado.md`.

## Historial

- Revisión 4 (2026-12-04, densidad de escritorio): la interfaz es solo para computadoras, así que los controles dejan la medida táctil. `--as-size-touch` pasa de 44 a 28 px y `--as-size-control-compact` de 36 a 24 px; los botones secundarios usan el borde tenue (`line-strong`), no se desplazan al presionarse y ya no hay regla para puntero táctil. El chat muestra el texto del agente sin caja, con más aire entre turnos que dentro de un turno y el autor solo cuando cambia; el cuadro de texto crece hasta un tope. Colores, tipografía y radios no cambian. Reglas completas en `docs/gui/arquitectura-y-calidad-ui.md`. Las capturas de `previews/` son de la revisión 3 y se renuevan (TBD).
- Pulido de G12 (2026-12-03): el catálogo muestra tonos neutros, avisos con ícono, tabla, diálogo y la navegación móvil actual. Los controles comparten las medidas con nombre de `layout.css`. El estado en curso usa puntos cuando se pide reducir el movimiento. Los colores y escalas aprobados de `tokens.css` siguen en la revisión 3.
- Revisión 3 (2026-12-02, G4): monograma «AS» sin chip, barra móvil con alto definido por su contenido, jerarquía 26/15/13 px, borde de control con contraste de al menos 3:1, foco de 2 px, variantes y estados de botón y campos comunes. La revisión 2 fue la base aprobada. Se renovaron las cinco capturas del catálogo y se volvieron a renderizar a ambos tamaños las 22 referencias HTML archivadas que consumen tokens o logo. Los originales archivados se conservan por Q10–Q11.
- Breakpoint (2026-12-08): se suma `--as-bajo` para pantallas de poca altura. No cambia ningún valor de `tokens.css`, por eso se mantienen `Revision:` y `Approval:`; queda a confirmar por la persona responsable.
- Política (2026-12-02): el modo pasa de `system-and-mockups` a `system-only` por pedido explícito de Juan Cruz. No cambia ningún valor visual, así que `Revision:` y `Approval:` se mantienen. Los mockups ya aprobados quedan como referencia de tono y estructura, no como especificación píxel a píxel. Motivo: definir un mockup por pestaña antes de implementar limita lo que aparece durante el desarrollo. Detalle en `docs/gui/auditoria-ui-2026-12-02.md`, sección 6.
- Revisión 2 (2026-12-01): cambios pedidos por Juan Cruz. Botón «en curso»; menú plegable a 390 px; capturas a tamaño real; `text-faint` oscurecido a 4,66:1 o más; foco con contorno transparente para el alto contraste de Windows. Insignias SDD y ODD con el estilo de información, como en Figma (se distinguen por el texto). Aprobación vuelve a pendiente.
- Revisión 1 (2026-12-01): primera versión. No aprobada.

## Fuentes

- Figma, archivo "Interfaz Active Stack", sección "Fusión · Active Stack UI", pantalla "Proyecto · Sesiones · SDD": 39 colores y la fuente Inter, leídos el 2026-12-01. El enlace no se versiona (D14 de GUI-00).
- Política `system-only`: revisión del 2026-12-02 sobre la política `system-and-mockups` decidida en GUI-00. No hay `.active-orchestrator-state.json` en este repo, así que el modo se registra aquí.
- Marca y alcance: `docs/gui/propuesta.md`.

## Qué hay

| Archivo | Para qué |
|---|---|
| `tokens.css` | Variables `--as-*` de color, tipografía, espaciado, radios, sombras, foco y movimiento. |
| `layout.css` | Dimensiones de íconos, blancos táctiles, diálogos y contenido. |
| `states.css` | Estado de carga con y sin movimiento, y estilo base de diálogos. |
| `brand.js` | Constante del nombre y enlace con `[data-brand-name]`. |
| `assets/logo.svg` | Monograma violeta «AS». El favicon embebido usa el mismo SVG. |
| `fields.css` | Estilos de campo compartidos entre la interfaz y el catálogo portable. |
| `components.html` | Componentes base y sus estados, con el menú de móvil. |
| `previews/` | Capturas a 1440x900 y 390x844 (también con el menú abierto) y de la página completa. |

## Puntos de corte

La interfaz usa consultas con nombre. Vite sustituye los nombres por consultas CSS estándar y el test de estilos rechaza los anchos y altos de viewport sin nombre.

| Consulta | Intervalo | Uso |
|---|---|---|
| `(--as-movil)` | Hasta 48 rem | Menú plegable, controles y contenido en una columna. |
| `(--as-escritorio)` | Más de 48 rem | Barra lateral. |
| `(--as-contenido-estrecho)` | Hasta 64 rem | Reorganizar grillas anchas y paneles con poco espacio para su contenido. |
| `(--as-escritorio-amplio)` | A partir de 80 rem | Reservada para grillas que requieren escritorio ancho. |
| `(--as-bajo)` | Hasta 48 rem de alto | Compactar encabezados en pantallas bajas, como 1360×768. |

El catálogo HTML portable usa la consulta CSS estándar de 48 rem. Los anchos intrínsecos y proporcionales se escriben en el componente. Si una dimensión fija se comparte entre componentes, se declara en `layout.css`. Las dimensiones fijas particulares se declaran cerca de su selector con un nombre que describa su uso.

## Decisiones abiertas (TBD)

- Tema oscuro: Figma solo tiene el claro.
- Radios, sombras y escala tipográfica: derivados de las capturas, sin confirmar contra los valores de Figma.
- Familia monoespaciada: `JetBrains Mono` provisoria.
- Fuentes empaquetadas (Inter, mono): se incluyen en la tarea 5.3 de `gui-frontend-base`.

## Cómo reemplazar

- Nombre mostrado: cambiar `BRAND_NAME` en `brand.js`.
- Logo: reemplazar `assets/logo.svg` conservando la ruta y sincronizar `internal/gui/server/assets/favicon.svg`.
- Colores, tipos y medidas: editar `tokens.css`. Al cambiar un valor compartido, subir `Revision:`, volver a `Approval: pending`, listar los mockups afectados y volver a renderizarlos.

## Tema oscuro: borrador de la revisión 6 (2026-12-07)
`tokens-oscuro.css` define el tema oscuro (solo color) y se activa con `data-tema="oscuro"`. **Approval: pending**: no reemplaza la revisión 4 hasta que Juan Cruz lo apruebe por escrito. El contraste de los pares de texto y fondo está comprobado en `web/src/styles/contrasteOscuro.test.ts`. Verificado en el panel real (2026-12-07): pantallas, grilla (dockview) y terminal (xterm) siguen el tema, y la terminal se repinta si se cambia el tema con la sesión abierta. Falta tu revisión visual para aprobar la revisión 6.
