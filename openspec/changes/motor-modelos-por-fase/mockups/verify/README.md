# Verificación visual · GUI-26

2026-12-01. Chrome abrió el binario compilado desde `8d84fe8` fuera del checkout, con HOME descartable y la sesión canjeada en el panel. Desde Configuración abrió Modelos por fase, cambió Explorar a `haiku` y comprobó el contenido del diálogo. Después de confirmar, la selección siguió visible al recargar. En disco se verificó la preferencia y exactamente un respaldo anterior a la escritura. No hubo desborde horizontal ni errores de JavaScript o de red visibles.

| Estado | 390 × 844 | 1440 × 900 |
|---|---|---|
| Selección por fase | [Captura](mobile-selection.png) | [Captura](desktop-selection.png) |
| Confirmación | [Captura](mobile-confirmation.png) | [Captura](desktop-confirmation.png) |

Respecto del [mockup aprobado](../GUI-26/index.html), el panel mantiene los selectores y la confirmación. Diferencias menores: muestra las siete fases del contrato real junto con los defaults y el alcance de Claude Code. En móvil se desplaza verticalmente para alcanzar todas las filas. El diálogo detalla la selección real y ofrece guardarla.

Las pruebas de reinstalación ejercitan la entrega heredada y la administrada de Claude con HOME temporal. Conservan las instrucciones ajenas y el resultado permanece idempotente. Otra prueba restaura el respaldo de preferencias. La configuración nativa de otros agentes queda fuera del ajuste. El modelo efectivo de una sesión del agente queda NO VERIFICADO.
