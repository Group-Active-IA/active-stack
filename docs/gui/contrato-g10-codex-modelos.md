# G10 · Codex y modelos

Paso 8 del [informe unificado](informe-unificado-ui-2026-12-02.md), ficha 13, SES-17, SES-20, M-08, U-8 y U-18. Base `9f05159` de `main-UI`. Sistema de diseño revisión 3 aprobada, modo `system-only`.

## Fuentes y alcance

- **Modelos y esfuerzo.** Con Codex y Chat seleccionados, Sesiones consulta `model/list` por medio del driver. Usa el identificador de arranque y las opciones publicadas, recorre las páginas y omite los modelos ocultos. El esquema generado por Codex CLI `0.171.0-alpha.13.2` documenta `data`, `nextCursor`, `model`, `displayName`, `supportedReasoningEfforts` y `defaultReasoningEffort`.
- **Inicio.** Omitir modelo y esfuerzo delega la decisión a Codex. Elegir esfuerzo requiere un modelo explícito para validar la combinación. El servidor valida contra el catálogo antes de iniciar una sesión con opciones. Enviar el modelo y esfuerzo mediante `thread/start` y `turn/start`, según el esquema. Detalles indica el modelo efectivo comunicado por Codex y el esfuerzo efectivo cuando se puede confirmar.
- **Cupo.** Uso conserva `account/rateLimits/read` como fuente de las ventanas de suscripción. Distingue la consulta en curso, la ausencia de datos y el diagnóstico cuando falla. Cada ventana informada muestra porcentaje restante, duración y restablecimiento cuando esos datos están presentes.
- **Configuración.** El modelo y esfuerzo del chat se eligen por sesión. Los valores globales de Codex se administran desde Codex. «Modelos por fase» corresponde a Claude Code. Se conservan el selector de alias de Claude, la preferencia de agente y el arranque de terminal.

## Flujo

```mermaid
flowchart LR
    A[Nueva sesión] --> B[Codex en Chat]
    B --> C[Catálogo de app-server]
    C --> D[Opciones disponibles por modelo]
    D --> E[Validación y apertura de chat]
    E --> F[Detalles del modelo efectivo]
    G[Consultar cupo] --> H[API de límites de Codex]
    H --> I[Ventanas reportadas o diagnóstico]
```

## Criterios de aceptación

- Catálogo con datos, vacío, cancelación y error con reintento. El agente puede iniciar con su configuración aun cuando el catálogo no esté disponible. Cambiar modelo restablece la elección de esfuerzo; cambiar agente o interfaz evita reutilizar opciones de Codex.
- Los campos elegidos se aplican solo al chat correspondiente, mientras que el arranque genérico y el resto de los agentes conservan su comportamiento. La consulta mantiene los controles existentes de autenticación local y del proceso de Codex. Los datos de suscripción siguen viniendo del agente.
- Cupo con dos ventanas, una ventana, cero restante real, ausencia y recuperación tras error. Las pruebas comprueban los campos opcionales y que las ventanas ausentes no se presenten como cero.
- Verificar la app compilada en Windows a 390×844 y 1440×900 y guardar las capturas y los resultados en Estado.md.
