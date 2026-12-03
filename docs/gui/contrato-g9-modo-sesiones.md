# G9 · Modo de trabajo y Sesiones

Paso 7 del [informe unificado](informe-unificado-ui-2026-12-02.md), fichas 9 y 5 de la auditoría. Base `1df609d` de `main-UI`. Sistema de diseño revisión 3 aprobada, modo `system-only`. El alcance cubre SES-10, SES-12, SES-13 y M-06.

## Decisiones

| Decisión | Contrato |
|---|---|
| U-5 · Modo de trabajo | La variante genérica de «Nueva sesión» abre el agente sin modo de entrega. El enlace de Trabajo lleva el ID de ficha y Sesiones lo vuelve a resolver mediante la consulta de Trabajo para la identidad de esa pestaña. El modo se muestra únicamente cuando Active Delivery informa ODD o SDD. El navegador trata el contexto como metadatos de sesión y la autoridad sobre entregas sigue en Active Delivery. |
| U-12 · Marco de Sesiones | Se toma «Sesiones v2» como referencia para pestañas, contexto de carpeta y rama y panel lateral, conservando la barra del shell que se puede plegar desde G7 y el orden de lectura en móvil. |
| U-19 · Acción y Detalles | La autorización de chat usa los eventos y las decisiones vigentes del driver. Detalles muestra la ficha si se vinculó, el agente y los datos disponibles del proceso. El estado de OpenSpec requiere un vínculo confiable a un change, ausente de la consulta de Trabajo. |

## Flujo

```mermaid
flowchart LR
    A[Trabajo: ficha asignada] --> B[Sesiones: resolver ID en el proyecto]
    B --> C[Preparar terminal o chat]
    D[Nueva sesión] --> C
    C --> E[Seleccionar agente y carpeta]
    E --> F{Confirmación de apertura}
    F -->|Terminal| G[Sesión y contexto disponible]
    F -->|Chat| H[Sesión y borrador editable]
    H --> I[Autorizar cambios mediante el flujo de permisos del chat]
```

## Criterios de aceptación

- La ficha, su título y el modo, si está declarado, corresponden a la identidad y al proyecto actuales. Un enlace viejo, una ficha ausente o una consulta fallida mantiene disponible el alta genérica y explica por qué no se pudo vincular el trabajo.
- El alta genérica permite seleccionar un agente detectado, la interfaz cuando el agente soporta chat y la carpeta según las reglas vigentes. El modelo efectivo del chat se muestra cuando lo publica el driver. Para Claude se puede elegir un alias del catálogo existente por sesión. El esfuerzo permanece a cargo del agente mientras su driver no ofrezca el selector. El catálogo de modelos de Codex queda en el paso 8.
- Terminal y chat aceptan el contexto opcional de ficha. Las sesiones genéricas y las sesiones guardadas con un modo histórico se pueden abrir y consultar. Abrir un chat desde una ficha prepara un borrador para que la persona lo revise y envíe.
- Cada pestaña identifica agente, ficha si existe, tipo y estado. La sesión seleccionada indica la carpeta y la rama observadas. Cerrar una pestaña conserva el comportamiento de confirmación, selección y foco.
- El panel muestra el pedido de autorización real, con revisión de diff y decisión por el flujo vigente. Detalles usa información devuelta por la sesión. Las operaciones de permisos, el aislamiento y la configuración mantienen sus controles actuales.
- Verificar los flujos nuevos y las regresiones con Go y web. Guardar capturas de 390×844 y 1440×900 de la app compilada y registrar el entorno y los resultados en Estado.md.
