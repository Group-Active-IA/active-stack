# Diseño

## Context

GUI-02 aporta acceso local con validaciones de Host, origen y sesión. GUI-04 aporta la salida con go:embed y el enrutamiento web por fragmento.

## Goals / Non-Goals

- Reutilizar el catálogo validado y la aplicación web existente.
- Mantener una API de lectura con tipos versionados.
- El alcance excluye acciones de instalación y lecturas de credenciales.

## Decisions

1. El punto de composición carga `catalog.Load`, proyecta el snapshot y lo pasa por valor al servidor. El proveedor usa DTO explícitos para excluir configuración operativa.
2. `GET /api/v1/catalog` requiere sesión. La pantalla de acceso se conserva en `/` y, tras validar la sesión, navega al literal `/app/`. Las rutas del documento y recursos usan la misma validación de sesión. Únicamente se admite el índice y el árbol de recursos de compilación.
3. `web.Assets()` es el origen de producción de los bytes servidos. El verificador de imports permite solo la lectura del filesystem entregado por el caller.
4. Vite genera un ZIP reproducible a partir de la salida. JavaScript y CSS se comprimen. Los formatos ya comprimidos se guardan sin recomprimir. El binario embebe el ZIP y expone los bytes originales mediante archive/zip. Se conserva dist para las herramientas de Vite.
5. El frontend selecciona por tipo y ranura y usa un registro para variaciones puntuales. Las entradas sin un override usan componentes genéricos.

## Risks / Trade-offs

- Cambiar campos de la respuesta afecta a la aplicación. Se fija el JSON en pruebas y se versiona el contrato.
- Compilar sin frontend continúa siendo válido. En ese caso se mantiene la pantalla básica.
- El límite de incremento de GUI-05 se mide sobre el artefacto de release; referencia propuesta y aceptada de 300 kB por binario.

## UI Mockups

Design system revision: 2.
Decision: yes (2026-12-01).
Mockups: [Catálogo HTML y capturas](mockups/README.md).
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01, 390 × 844 y 1440 × 900).
Visual verify: differences (2026-12-01, [comparación y capturas](mockups/verify/README.md)).
