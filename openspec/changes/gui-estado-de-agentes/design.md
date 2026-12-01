# Diseño

## Context

GUI-06 presenta el inventario de agentes, dependencias y respaldos. GUI-07 completa dos columnas en la vista Agentes y conserva la navegación.

## Goals / Non-Goals

- Distinguir las tres fuentes de evidencia y ubicar incertidumbre en el estado correspondiente.
- Consultar la sesión sin iniciar sesión, cambiar configuración o leer archivos de credenciales desde Active Stack.
- Identificar una configuración gestionada según su registro. La comprobación de salud de cada arnés vive en una ficha posterior.

## Decisions

- Programa se deriva de la resolución de un ejecutable permitido en PATH. Su ausencia impide consultar la sesión, aunque el registro tenga un agente configurado.
- Active Stack reutiliza el lector de `installation.json` de actualización. Registros ilegibles o con versión no soportada producen estado desconocido.
- Claude consulta `claude auth status` y requiere JSON válido y código coherente. Codex consulta `codex login status` y compara la salida en el flujo con dos mensajes conocidos. Otros agentes conservan No disponible.
- La consulta tiene un plazo de dos segundos por CLI y usa una lista explícita de variables para el sistema y los directorios oficiales. Los valores de la salida del proceso nunca forman parte del DTO.
- Los estados se representan con etiquetas accesibles y aparecen en columnas o en filas con etiquetas según el ancho.

## Risks / Trade-offs

- Los mensajes de algunas versiones o respuestas con información insuficiente pueden dar No disponible. Una instalación de escritorio sin ejecutable en PATH puede aparecer como No instalado.
- El registro expresa configuración conocida por Active Stack. Cambios manuales requieren una comprobación de salud independiente.

## UI Mockups

Design system revision: 2.
Decision: yes (2026-12-01).
Mockups: [HTML y capturas](mockups/README.md).
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01, 390 × 844 y 1440 × 900).
Visual verify: differences (2026-12-01, [comparación](mockups/verify/README.md)).
