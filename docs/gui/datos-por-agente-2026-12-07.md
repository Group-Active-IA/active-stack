# Datos que da cada agente (F2)

Solo lo verificado en el código del driver. «No informado» = el driver no lo captura hoy; no significa que el agente no lo dé.

| Dato | Claude | Codex | OpenCode / ACP | Fuente en código |
|---|---|---|---|---|
| Mensajes usuario / agente | sí | sí | sí | `user.message`, `assistant.completed` |
| Tokens de entrada y salida | sí (si el CLI los envía) | sí | no informado | `usage.reported` (`protocol.go`) |
| Tokens en caché | sí (si el CLI los envía) | sí | no informado | `Usage.CachedInputTokens` |
| Modelo y esfuerzo | sí (selección) | sí | no informado | `DetallesChat` |
| Herramienta usada y archivo | sí | no informado | no informado | `tool.used` |
| Razonamiento (solo que ocurrió) | sí | no informado | no informado | `thinking` |
| Costo en dinero | no informado (suscripción) | no informado | no informado | no capturado |
| Permiso de edición con diff | sí | sí | sí | `approval.requested` |

(TBD) Verificar con cada agente real qué más envía su protocolo antes de ampliar la tabla.
