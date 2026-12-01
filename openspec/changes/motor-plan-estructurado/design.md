## Context

El motor ya entrega `pipeline.StagePlan`. La capa `app` conoce el punto en que los pasos quedan construidos y aplica el preflight, los respaldos y el rollback antes o durante la operación según corresponda.

## Decisions

- `app.PrepareInstall` y `app.PrepareUninstall` devuelven un plan ejecutable y su resultado de vista previa. El transporte conserva el objeto en el servidor y muestra la proyección `stage` e `id` y los destinos locales conocidos. Puede descartar o cancelar ese objeto.
- La vista previa usa una copia de las listas ordenadas. Confirmar reclama el objeto una sola vez y llama al orquestador con las instancias capturadas. Si cambia la identidad de un paso antes de comenzar, el pipeline rechaza el plan antes de preparar. Se rechaza una confirmación repetida incluso si un preflight de la primera confirmación falló.
- Las estructuras editables de intención, starter y manifiesto de restauración se copian antes de construir el plan. Los pasos pertenecen al motor tras su construcción. La confirmación también contrasta identidad, modo y metadatos de los destinos locales observados antes de ejecutar cualquier paso. Para un destino ausente se controla el ancestro existente. Esto detecta cambios ordinarios sin leer contenido, pero no equivale a un diff byte a byte, ni inmoviliza archivos frente a procesos externos después de la comprobación. Los pasos externos pueden producir efectos adicionales que su herramienta decide en ejecución. Los destinos de una restauración se enumeran como candidatos del manifiesto y siguen sujetos a las reglas del motor.
- Los comandos existentes construyen y ejecutan por el mismo camino, y conservan sus salidas de dry-run. El resultado de preview conserva los dos grupos de pasos consumidos por headless.
- GUI-10 es responsable del contrato HTTP, los plazos, la sesión de usuario y el ciclo de confirmación en la interfaz.

## UI Mockups

Decision: no (no UI)
