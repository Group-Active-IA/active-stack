# Diseño

## Context

El registro de GUI-12 proporciona el ID seleccionado y un objeto os.Root para lecturas confinadas. La primera vista de proyecto consume una proyección autenticada de solo lectura.

## Goals / Non-Goals

- Informar rama actual, worktrees, fases registradas y disponibilidad de artefactos.
- Identificar arneses propios e heredados y usar descripciones localizadas del catálogo.
- La lectura de documentos y el lanzamiento de fases corresponden a otras fichas.

## Decisions

- Reusar la identidad de proyecto seleccionada en GUI-12. El endpoint acepta un ID en vez de parámetros con rutas.
- Leer Git mediante HEAD y metadatos de worktrees de la raíz registrada. Un archivo Git con un apuntador se identifica como metadatos enlazados sin seguir el enlace. La vista explica por qué no muestra la rama ni el conteo.
- Leer las versiones 2–5 del estado de orquestador y el esquema 1 de fundación. Proyectar campos y estados conocidos. Las versiones incompatibles se indican explícitamente.
- Los arneses propios provienen de marcadores y skills disponibles en rutas resueltas por los adaptadores. Los heredados proceden del registro de instalación y el catálogo. La evidencia local prevalece y el orden es el del catálogo.
- Las rutas del registro de fundación, memoria y worktrees se resumen; su contenido operativo se mantiene fuera del DTO.

## Risks / Trade-offs

- Los registros gestionados expresan evidencia de instalación. Una auditoría de salud es distinta.
- Cuando el proyecto usa metadatos Git enlazados, se informa el límite de lectura y no se muestran datos externos.
- La vista muestra el estado registrado de fundación. No ejecuta fases ni valida sus salidas.

## UI Mockups

Design system revision: 2.
Decision: yes (2026-12-01).
Mockups: [HTML y capturas](mockups/README.md).
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01, 390 × 844 y 1440 × 900).
Visual verify: differences (2026-12-01, [comparación](mockups/verify/README.md)).
