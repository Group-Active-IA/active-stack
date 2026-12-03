# Abrir el panel de Active Stack

El binario oficial incluye el panel. Desde una terminal, `active-stack gui --detach` lo abre en el navegador predeterminado y devuelve el control. Si el panel administrado ya está activo, el comando informa su estado y conserva sus sesiones.

```sh
active-stack gui --detach
active-stack gui --status
active-stack gui --stop
```

Usá `--stop` cuando quieras cerrar el panel y sus chats y terminales. Para restablecer el acceso a un panel activo, detenelo y volvé a abrirlo. Las tres acciones también admiten `--json` para automatización.

## Desde un agente

| Cliente | Acceso |
|---|---|
| Claude Code | Decí «abrí el panel» con `active-ui` instalada o escribí `/active:ui`. |
| Codex | Decí «abrí la interfaz» con `active-ui` instalada. |
| OpenCode | Escribí `/active-ui`. |

En Claude Code y Codex, la skill también reconoce pedidos explícitos de consulta y apagado. La apertura y el código de acceso los gestiona el binario local.

## Incorporar los accesos a una instalación existente

Con un binario que incluya el lanzador y los accesos, elegí en `active-stack install` el agente y los componentes correspondientes. En la instalación personalizada, elegí `active-ui` y `ui-command` para Claude Code, solo `active-ui` para Codex o solo `ui-command` para OpenCode. Revisá el plan de instalación antes de confirmar y conservá el nivel de permisos que ya usa cada agente.

Si usás la CLI no interactiva, los mismos componentes se seleccionan con `--mode custom`, `--agent` y `--custom`. Para incorporar solo los accesos, `--no-self-install` deja el ejecutable instalado donde está. `--dry-run` permite inspeccionar el plan. `update --skills-only` actualiza skills gestionadas que ya están instaladas.

Si ya creaste un acceso con el mismo nombre, revisá la ruta que informa el instalador. Renombrá o mové tu acceso si querés que Active Stack instale el suyo y volvé a ejecutar el plan.
