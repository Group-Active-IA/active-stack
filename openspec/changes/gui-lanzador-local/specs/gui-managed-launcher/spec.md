## Purpose

Permitir que una terminal o un agente abra, consulte y detenga la instancia administrada del panel local sin supervisar un proceso largo ni transportar credenciales de acceso.

## ADDED Requirements

### Requirement: Arranque desacoplado con confirmación de disponibilidad

`active-stack gui --detach` SHALL devolver el control una vez confirmado el arranque o informado el fallo. Con el panel listo SHALL intentar abrir el navegador predeterminado una sola vez. SHALL conservar el panel listo si falla la apertura e informar el problema y cómo volver a abrirlo explícitamente.

#### Scenario: Primer arranque
- **WHEN** hay frontend embebido y no existe instancia administrada
- **THEN** el panel escucha solo en `127.0.0.1`, el binario abre el navegador y el comando devuelve el control

#### Scenario: Navegador no disponible
- **WHEN** el panel está listo y falla la apertura del navegador
- **THEN** se informa el fallo de apertura y el panel sigue disponible para consultar o detener

#### Scenario: Binario sin interfaz
- **WHEN** se solicita arrancar un panel desde un binario sin frontend
- **THEN** se informa cómo obtener un binario con interfaz y el comando termina con error antes de abrir un puerto

### Requirement: Selección no interactiva del puerto

El arranque desacoplado SHALL funcionar con stdin cerrado. Si el puerto predeterminado está ocupado y no se indicó `--port`, SHALL elegir un puerto local libre. Un `--port` explícito SHALL usarse tal como se indicó o rechazarse con un diagnóstico.

#### Scenario: Puerto predeterminado ocupado por otro proceso
- **WHEN** se solicita `--detach` sin `--port` y el puerto predeterminado no está disponible
- **THEN** el panel arranca en un puerto libre sin pedir entrada ni intervenir sobre el otro proceso

#### Scenario: Puerto explícito ocupado
- **WHEN** se solicita `--detach` con un `--port` explícito que está ocupado y no hay instancia administrada
- **THEN** el comando informa el conflicto sin arrancar el panel en otro puerto

### Requirement: La instancia administrada sobrevive a invocaciones repetidas

El lanzador SHALL coordinar una sola instancia administrada por perfil. Si ya existe, SHALL informar que está activa sin reabrir el código usado, reiniciar el servidor ni cerrar sesiones. La recuperación por reinicio SHALL requerir una orden expresa de la persona.

#### Scenario: Panel con chats o terminales abiertos
- **WHEN** se ejecuta `--detach` con un panel administrado activo
- **THEN** se informa la instancia existente y las sesiones continúan

#### Scenario: Arranque concurrente
- **WHEN** dos invocaciones desacopladas intentan arrancar para el mismo perfil
- **THEN** solo se inicia un servidor administrado y el código se usa en una sola apertura del navegador

### Requirement: Estado y apagado local de la instancia administrada

`gui --status` SHALL informar la disponibilidad sin abrir el navegador. `gui --stop` SHALL detener ordenadamente solo una instancia administrada cuya identidad pueda comprobar. Ambos SHALL tratar con seguridad el estado ausente, obsoleto o con identidad incompatible.

#### Scenario: Apagado normal
- **WHEN** se solicita `--stop` y se comprueba la identidad del panel
- **THEN** se cierran sus sesiones, se libera el puerto y se retira el estado de esa instancia

#### Scenario: PID reutilizado o estado obsoleto
- **WHEN** el estado apunta a una instancia que ya no existe o a un proceso distinto
- **THEN** el comando no actúa sobre ese proceso e informa que no hay un panel administrado verificable

### Requirement: La salida para automatización excluye credenciales

Con `--json` el lanzador SHALL emitir un solo objeto con el resultado y los metadatos operativos disponibles. El JSON, el registro de estado y los diagnósticos del lanzador SHALL excluir el código de acceso, la cookie y el token del panel. La aplicación SHALL conservar las verificaciones de acceso al servidor local.

#### Scenario: Arranque desde un agente
- **WHEN** se ejecuta `--detach --json` y el panel queda listo
- **THEN** stdout contiene un único objeto con el resultado y el puerto y el propio binario entrega la URL de acceso al navegador

#### Scenario: Código vencido o reutilizado
- **WHEN** el servidor recibe un código vencido o un código ya consumido
- **THEN** aplica las reglas de vencimiento y revocación del servidor actual y el lanzador no reintenta el canje
