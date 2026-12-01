# Sistema de diseño de Active Stack

Mode: system-and-mockups
Revision: 1
Approval: pending

Base visual de la interfaz de Active Stack. La usan los mockups de cada cambio visual y el frontend de `web/`.

## Fuentes

- Figma, archivo "Interfaz Active Stack", sección "Fusión · Active Stack UI", pantalla "Proyecto · Sesiones · SDD": 39 colores y la fuente Inter, leídos el 2026-12-01. El enlace no se versiona (D14 de GUI-00).
- Política `system-and-mockups`: decidida en GUI-00. No hay `.active-orchestrator-state.json` en este repo, así que el modo se registra aquí.
- Marca y alcance: `docs/gui/propuesta.md`.

## Qué hay

| Archivo | Para qué |
|---|---|
| `tokens.css` | Variables `--as-*` de color, tipografía, espaciado, radios, sombras, foco y movimiento. |
| `brand.js` | Constante del nombre y enlace con `[data-brand-name]`. |
| `assets/logo.svg` | Logo provisorio. |
| `components.html` | Componentes base y sus estados. |
| `previews/` | Capturas a 390x844 y 1440x900. |

## Decisiones abiertas (TBD)

- Logo definitivo: el actual dice "LOGO PROVISORIO".
- Tema oscuro: Figma solo tiene el claro.
- Radios, sombras y escala tipográfica: derivados de las capturas, sin confirmar contra los valores de Figma.
- Familia monoespaciada: `JetBrains Mono` provisoria.
- Fuentes empaquetadas (Inter, mono): se incluyen en la tarea 5.3 de `gui-frontend-base`.

## Cómo reemplazar

- Nombre mostrado: cambiar `BRAND_NAME` en `brand.js`.
- Logo: reemplazar `assets/logo.svg` conservando la ruta.
- Colores, tipos y medidas: editar `tokens.css`. Al cambiar un valor compartido, subir `Revision:`, volver a `Approval: pending`, listar los mockups afectados y volver a renderizarlos.
