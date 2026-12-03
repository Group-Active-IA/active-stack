# Sistema de diseño de Active Stack

Mode: system-only
Revision: 3
Approval: approved (2026-12-02, por el usuario)

Base visual de la interfaz de Active Stack. La usa el frontend de `web/`. Desde el 2026-12-02 los cambios visuales no requieren mockup por pantalla: se guían por el sistema de diseño, las reglas de estructura y un contrato corto por pantalla.

Las skills de diseño (Impeccable, emil-design-eng) proponen; este sistema decide. Si una propuesta se aparta de los tokens, se sube `Revision:` y se registra en el historial. Procedimiento en `docs/gui/Estado.md`.

## Historial

- Revisión 3 (2026-12-02, G4): monograma «AS» sin chip, barra móvil con alto definido por su contenido, jerarquía 26/15/13 px, borde de control con contraste de al menos 3:1, foco de 2 px, variantes y estados de botón y campos comunes. La revisión 2 fue la base aprobada. Se renovaron las cinco capturas del catálogo y se volvieron a renderizar a ambos tamaños las 22 referencias HTML archivadas que consumen tokens o logo. Los originales archivados se conservan por Q10–Q11.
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
| `brand.js` | Constante del nombre y enlace con `[data-brand-name]`. |
| `assets/logo.svg` | Monograma violeta «AS». El favicon embebido usa el mismo SVG. |
| `fields.css` | Estilos de campo compartidos entre la interfaz y el catálogo portable. |
| `components.html` | Componentes base y sus estados, con el menú de móvil. |
| `previews/` | Capturas a 1440x900 y 390x844 (también con el menú abierto) y de la página completa. |

## Decisiones abiertas (TBD)

- Tema oscuro: Figma solo tiene el claro.
- Radios, sombras y escala tipográfica: derivados de las capturas, sin confirmar contra los valores de Figma.
- Familia monoespaciada: `JetBrains Mono` provisoria.
- Fuentes empaquetadas (Inter, mono): se incluyen en la tarea 5.3 de `gui-frontend-base`.

## Cómo reemplazar

- Nombre mostrado: cambiar `BRAND_NAME` en `brand.js`.
- Logo: reemplazar `assets/logo.svg` conservando la ruta y sincronizar `internal/gui/server/assets/favicon.svg`.
- Colores, tipos y medidas: editar `tokens.css`. Al cambiar un valor compartido, subir `Revision:`, volver a `Approval: pending`, listar los mockups afectados y volver a renderizarlos.
