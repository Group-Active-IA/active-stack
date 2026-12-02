# Comparación de GUI-25

[Mockup aprobado](approved/index.html) y vista de Uso comprobada en Chromium con la interfaz y servidor reales.

| Vista | Móvil | Escritorio |
| --- | --- | --- |
| Datos observados y vista previa de evidencia | [390 × 844](verify/mobile-uso.png) | [1440 × 900](verify/desktop-uso.png) |

- Menor, ambos tamaños. La vista presenta las tarjetas Consumo por sesión y Evidencia de uso. Con un proyecto abierto agrega selector de sesiones, consulta explícita de cupo, URL del PR y archivo de borrador. La maqueta usaba datos de ejemplo y una confirmación genérica. La vista previa quedó integrada en la tarjeta. El ancho se mantuvo dentro de la ventana.
- Una sesión descartable de Codex oficial, `codex-cli 0.171.0-alpha.13.2` con suscripción ChatGPT y sin claves API, produjo contadores reales de entrada y salida. Se registró una ventana de cupo primaria con duración y reset. El proveedor no trajo ventana secundaria. Se mostró el equivalente de API Standard de contexto corto con su tarifa fechada.
- El navegador obtuvo HTTP 200 para uso, cuota y evidencia. No se registraron errores de consola. La petición de meta se canceló al cambiar de navegación en el arranque.
- Para la exportación se usó metadata de merge real del PR #115 obtenida por GitHub CLI. La duración, uso y atribución del borrador son sintéticos y están rotulados en el [JSON de prueba descargado](../fixture-export.json). El archivo pasó nuevamente por `python3 -B assets/skills/active-delivery/usage.py` con `ok: true`. El resultado de la prueba fue 600 segundos, 1000 tokens y USD 0,002000 de equivalente de API. El archivo es evidencia de la prueba del flujo.
