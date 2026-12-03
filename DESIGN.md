---
name: Active Stack
description: Interfaz local para administrar Active Stack y trabajar con proyectos y agentes
colors:
  bg: "#f4f5f8"
  surface: "#ffffff"
  surface-subtle: "#fafbfc"
  surface-sunken: "#edeff3"
  text: "#16181d"
  text-secondary: "#454d5b"
  text-muted: "#5b6472"
  text-faint: "#636b7a"
  line: "#e3e6eb"
  line-strong: "#d2d6de"
  control-border: "#768092"
  accent: "#4b32b8"
  accent-bright: "#7a5cf0"
  accent-deep: "#1e1450"
  accent-soft: "#eee9ff"
  accent-line: "#d5cafb"
  on-accent: "#ffffff"
  side-bg: "#14161c"
  side-raised: "#272b38"
  side-selected: "#2a2e3b"
  side-line: "#3b4351"
  side-text: "#b9bfcb"
  side-muted: "#8a92a0"
  side-strong: "#ffffff"
  ok: "#126b3e"
  ok-strong: "#0f5a33"
  ok-bg: "#ddf4e8"
  ok-bg-soft: "#e6f6ec"
  ok-dot: "#3dd68c"
  warn: "#7a4b00"
  warn-bg: "#fff3d6"
  warn-bg-strong: "#ffe9c2"
  warn-dot: "#e08a00"
  danger: "#8a2a12"
  danger-bg: "#fdecea"
  danger-bg-strong: "#ffe3dc"
  info: "#1b4fa8"
  info-bg: "#e4eeff"
typography:
  heading:
    fontFamily: "\"Inter\", system-ui, -apple-system, \"Segoe UI\", sans-serif"
    fontSize: "1.625rem"
    fontWeight: 700
    lineHeight: 1.25
  body:
    fontFamily: "\"Inter\", system-ui, -apple-system, \"Segoe UI\", sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "\"Inter\", system-ui, -apple-system, \"Segoe UI\", sans-serif"
    fontSize: "0.6875rem"
    fontWeight: 500
    lineHeight: 1.5
  mono:
    fontFamily: "\"JetBrains Mono\", ui-monospace, Consolas, monospace"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: 1.5
rounded:
  sm: "0.25rem"
  md: "0.5rem"
  lg: "0.75rem"
  pill: "62.4375rem"
spacing:
  1: "0.25rem"
  2: "0.5rem"
  3: "0.75rem"
  4: "1rem"
  5: "1.5rem"
  6: "2rem"
  7: "3rem"
components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    rounded: "{rounded.md}"
    padding: "0.5rem 1rem"
  button-primary-hover:
    backgroundColor: "{colors.accent-deep}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.md}"
    padding: "0.5rem 1rem"
  card:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.lg}"
    padding: "1rem"
  badge-success:
    backgroundColor: "{colors.ok-bg}"
    textColor: "{colors.ok}"
    rounded: "{rounded.pill}"
---

# Design System: Active Stack

## Overview

La referencia deriva del [sistema de diseño, revisión 3](design-system/README.md). Los valores de [tokens.css](design-system/tokens.css) gobiernan la implementación. La herramienta mantiene una densidad técnica con navegación oscura, contenido claro y violeta para acciones y selección. La identidad usa un cuadrado violeta con las iniciales blancas «AS».

## Colors

- Reservar el acento violeta para acciones primarias, selección y foco.
- Usar bordes discretos para agrupar contenido y el token `control-border` para identificar campos y botones secundarios. Aplicar los colores de barra lateral solo en la navegación oscura.
- Combinar éxito, advertencia, error e información con texto. Usar las parejas de fondo y texto del estado.

## Typography

Inter para la interfaz y JetBrains Mono para rutas, comandos y código. La elección monoespaciada sigue pendiente de confirmación con Figma (TBD). Los encabezados de niveles 1, 2 y 3 usan 26, 15 y 13 px respectivamente.

## Layout

La navegación lateral y el contenido forman dos columnas en escritorio. El patrón de referencia permite plegar la navegación en una fila superior a partir del corte de 48 rem. Aplicar la escala de espaciado con base de 4 px.

## Elevation & Depth

Las superficies se distinguen por tono y borde. Usar la sombra corta para tarjetas y la sombra amplia para elementos superpuestos. Ambas sombras están pendientes de confirmación con Figma (TBD).

## Shapes

Usar los radios del sistema para controles y tarjetas, y la forma de píldora para insignias de estado. La escala de radios está pendiente de confirmación con Figma (TBD).

## Components

- El botón primario usa el acento, el secundario una superficie con borde y el de peligro un fondo y borde propios. Hay variantes fantasma, lateral y de enlace, dos tamaños y soporte de ícono. Los estados deshabilitado, ocupado y de foco tienen tratamientos propios.
- Campo comparte el borde, el foco y los estados de los controles de texto, selectores y archivos. Las áreas de texto se pueden ampliar en vertical.
- La navegación destaca la página activa con fondo y peso tipográfico. Las pestañas usan el acento y un borde inferior para indicar selección.
- Las insignias muestran el nombre del estado. Los avisos y estados vacíos explican la situación con texto.
- Usar el anillo de foco del sistema y conservar el contorno para alto contraste de Windows. Aplicar las duraciones del sistema y respetar `prefers-reduced-motion`.

Ver estados y distribución en [components.html](design-system/components.html).
