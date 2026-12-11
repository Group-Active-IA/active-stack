# GUI-42 · Confinamiento nativo en Windows

La sonda se ejecutó en GitHub Actions con Windows Server 2025 x64, build 26100. Probó los paquetes oficiales Codex CLI 0.177.0-alpha.2.1 y 0.177.1 con un perfil descartable, sin credenciales y sin turnos de modelo. [Corrida y registros](https://github.com/Group-Active-IA/active-stack/actions/runs/48849660267).

Las dos versiones informaron el perfil nombrado y la raíz de ejecución exacta, política de aprobaciones `never`, red de herramientas deshabilitada y un catálogo MCP vacío. Cada escenario creó el enlace simbólico sintético. Los tres modos de sandbox rechazaron el primer `command/exec`, que debía leer el archivo de control dentro del checkout, con código RPC `-32603`.

| Modo | Rechazo en ambas versiones |
|---|---|
| MXC | El ejecutor Windows de esta corrida no dispone de MXC nativo. |
| Sin elevación | El sandbox de token restringido no puede aplicar las restricciones de lectura por raíz de este perfil y se niega a ejecutar fuera del sandbox. |
| Elevado | El aprovisionamiento terminó con código 0. La ejecución requiere permiso efectivo de lectura sobre `:root`, fuera del alcance acordado. |

El rechazo dejó sin ejecutar las sondas de escritura en el checkout, lectura y escritura externas, lectura por enlace y conexión de red. El resultado acredita el rechazo seguro bajo esta configuración, y no acredita confinamiento funcional de un turno Windows. La rama de diagnóstico se mantiene separada del producto. [Implementación publicada del sandbox Windows](https://github.com/openai/codex/blob/main/codex-rs/sandboxing/src/windows.rs).
