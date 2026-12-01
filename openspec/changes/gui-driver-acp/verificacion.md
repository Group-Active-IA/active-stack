# Verificación de GUI-23

- Inicio de implementación de rama 2026-12-01 17:45:11 UTC. Base de producto GUI-21 `b4bdd8b`. La rama incorpora la punta oficial `83b03c3` de [GUI-21 #136](https://github.com/Group-Active-IA/active-stack/pull/136). Tokens y costo de implementación pendientes de evidencia verificable.
- Perfil normal desde un proyecto temporal, ejecutando `opencode acp` sin `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN` ni `CLAUDE_CODE_OAUTH_TOKEN`. Falló antes de `initialize`. Salida: `EACCES: permission denied, open '~/.local/share/opencode/log/opencode.log'`.
- Perfil descartable con HOME/XDG temporales ejecutó el mismo comando y respondió `protocolVersion=1`, `sessionId present=True`, `model currentValue present=True`, `claude-agent model announced=False`. No se copiaron credenciales ni se realizaron llamadas a un proveedor.
- Prueba 5 con una suscripción Claude Agent **NO VERIFICADA**. El perfil accesible no anuncia ese modelo, y el perfil habitual falla antes de negociar ACP. El resultado no determina qué ocurrirá con un perfil accesible y conectado. Este proveedor usa la terminal.
- El fixture de proceso verifica el protocolo del driver, la respuesta de chat, diff, aprobación, rechazo, detección de cambios al confirmar y cancelación. La prueba simulada no sustituye la prueba 5.

## Prueba 5 con el proceso real

Instalá OpenCode v2.2.3 o superior (la versión objetivo de la corrida es 2.4.3) con Claude Code oficial 2.1.248 o superior. Iniciá sesión en Claude Code con suscripción y conectá Claude Agent desde `/connect` en OpenCode. Identificá el modelo exacto `claude-agent/<modelo>` en `opencode models claude-agent`. La prueba requiere un perfil de OpenCode sin reglas adicionales de permisos que sobreescriban el proyecto descartable.

Desde el HEAD de este PR, con el cliente oficial en PATH, ejecutá en PowerShell:

```powershell
$env:ACTIVE_STACK_TEST_CLAUDE_AGENT_ACP = '1'
$env:ACTIVE_STACK_TEST_ACP_MODEL = 'claude-agent/<modelo>'
go test -count=1 -v ./internal/gui/drivers/acp -run '^TestLiveClaudeAgentACP$'
Remove-Item Env:ACTIVE_STACK_TEST_CLAUDE_AGENT_ACP, Env:ACTIVE_STACK_TEST_ACP_MODEL
```

La prueba usa `opencode acp` y un directorio temporal con reglas explícitas de edición. Filtra las variables de API y requiere la confirmación del modelo antes de enviar el primer mensaje. Para cada turno registra el mensaje, diff, decisión, respuesta y el resultado en disco. El test falla si falta cualquiera de esas evidencias. Al fallar, registrá el paso o código RPC y las versiones, sin datos privados. La disponibilidad del modelo sigue pendiente hasta probar con una cuenta conectada. El driver normal conserva su alternativa de terminal mientras esta prueba está pendiente.

Gianfranco confirmó OpenCode v2.4.3, el modelo Claude Agent y una sesión de suscripción. Su primera corrida abortó antes de resolver permisos: la actualización `config_option_update` reaplicaba el filtro del driver normal al modelo de verificación. Ahora una sesión de verificación acepta únicamente actualizaciones que confirmen el modelo exacto seleccionado. Un cambio a otro modelo termina el turno. La regresión reproduce la actualización durante un turno y comprueba la respuesta. Resta repetir la prueba con la cuenta real. [Evidencia de la primera corrida](https://github.com/Group-Active-IA/active-stack/pull/137#issuecomment-7323921736)

En la prueba real siguiente, ACP confirmó el modelo, produjo ambos diffs y completó la aprobación. La decisión de rechazo devolvió `stopReason: "cancelled"`. La prueba trata esa cancelación como terminal sólo después de confirmar el rechazo de la solicitud esperada y comprueba que el archivo no exista. Si ACP no entrega una respuesta del asistente, la prueba informa ese criterio como incumplido después de registrar el resultado en disco. [Evidencia de la corrida](https://github.com/Group-Active-IA/active-stack/pull/137#issuecomment-7324208504)

Criterio aprobado por Matías para el turno rechazado: si ACP termina con `stopReason: "cancelled"` y sin texto después de confirmar el rechazo, la prueba registra ese resultado y cuenta como respuesta del asistente la respuesta real a un mensaje de seguimiento en la misma sesión. Ese mensaje pide una confirmación en texto sin herramientas, sin escribir archivos y sin reintentar el cambio. La prueba falla si el seguimiento solicita un permiso, no termina con normalidad, no devuelve texto o si aparece `gui23-deny.txt`. El turno rechazado sigue sin texto propio y la evidencia lo indica por separado. El criterio solo se aplica a un turno rechazado y cancelado; en el turno aprobado la respuesta del asistente sigue siendo obligatoria.
