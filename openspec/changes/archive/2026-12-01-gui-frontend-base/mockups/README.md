# Mockups de GUI-04: navegación y componentes base

Approval: approved (2026-12-01, by Emiliano Caceres)
Design system revision: 2

## Pantallas

| Archivo | Qué muestra |
|---|---|
| `navegacion.html` | Navegación completa con rutas por `#`, pantalla provisoria, ruta inexistente y cambio de idioma ES/EN sin recargar. |
| `estados.html` | Estados de botón (normal, foco, deshabilitado, en curso), insignia, pestañas, aviso, estado vacío y de carga. |
| `mockup.css` | Estilos compartidos. Solo usan variables de `design-system/tokens.css`. |

## Cómo se ven

Los HTML importan `../../../../../design-system/tokens.css`, `brand.js` y `assets/logo.svg`. Abrilos con doble clic o serví la raíz del repositorio y entrá a `/openspec/changes/archive/2026-12-01-gui-frontend-base/mockups/navegacion.html`.

Anchos: 1440 (íconos con texto), unos 1024 (solo íconos) y 390 (menú plegable), según D13.

## Fuentes

- Sistema de diseño revisión 2 (`design-system/README.md`).
- Navegación y rutas: spec `gui-web-shell` y propuesta (`docs/gui/propuesta.md`).
- Datos y nombres de proyecto: de ejemplo, marcados como tales.

## Capturas

En `previews/`: navegación a 1440x900, 1024x768, 390x844 (cerrada y con menú abierto), en inglés y ruta inexistente; estados a 1440 y 390.

## Pendiente (TBD)

- Logo definitivo (hoy provisorio).
- Íconos de la barra lateral: provisorios, dibujados para el mockup; los definitivos se exportan de Figma (tarea 5.3).
