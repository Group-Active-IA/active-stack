# Spec Delta

## Purpose

Define cómo `active-stack gui` expone el panel en la propia máquina: dónde escucha, quién puede usarlo y qué pedidos rechaza.

## ADDED Requirements

### Requirement: El servidor escucha solo en la interfaz local

`active-stack gui` MUST escuchar únicamente en `127.0.0.1`. MUST NOT ofrecer una opción para escuchar en otra dirección.

#### Scenario: Arranque normal

- **WHEN** la persona ejecuta `active-stack gui`
- **THEN** el servidor escucha en `127.0.0.1`, en el puerto predeterminado, y muestra la dirección de acceso

#### Scenario: Puerto elegido

- **WHEN** la persona ejecuta el comando con `--port` y un número entre 1 y 65535
- **THEN** el servidor escucha en `127.0.0.1` en ese puerto

#### Scenario: Puerto inválido

- **WHEN** la persona indica un puerto fuera de rango o que no es un número
- **THEN** el comando termina con error sin abrir ningún puerto

### Requirement: Un puerto no disponible se avisa y se ofrece otro

Si no puede escuchar en el puerto pedido, el comando MUST avisarlo con el motivo y ofrecer un puerto libre. MUST NOT usarlo sin confirmación de la persona.

#### Scenario: La persona acepta

- **WHEN** el puerto está ocupado y la persona confirma el puerto ofrecido
- **THEN** el servidor arranca en ese puerto y muestra su dirección

#### Scenario: Sin confirmación

- **WHEN** el puerto está ocupado y la persona rechaza la oferta o no hay entrada disponible
- **THEN** el comando termina con error, no deja ningún puerto abierto y muestra cómo arrancar con el puerto ofrecido

### Requirement: El acceso se obtiene con un código de un solo uso

Cada arranque MUST generar un código de acceso aleatorio, válido para un solo canje y por tiempo limitado. El canje MUST entregar una cookie de sesión `HttpOnly` y `SameSite=Strict`. El código MUST viajar en una parte de la dirección que el navegador no envía al servidor.

#### Scenario: Canje correcto

- **WHEN** se envía el código vigente por primera vez
- **THEN** el servidor responde con éxito y entrega la cookie de sesión

#### Scenario: Código ya usado

- **WHEN** se envía de nuevo un código ya canjeado
- **THEN** el servidor lo rechaza y no entrega cookie

#### Scenario: Código vencido

- **WHEN** se envía el código después de su vencimiento
- **THEN** el servidor lo rechaza y no entrega cookie

#### Scenario: Código incorrecto

- **WHEN** se envía un código que no corresponde
- **THEN** el servidor lo rechaza y el código vigente sigue pudiendo canjearse

#### Scenario: Canjes simultáneos

- **WHEN** llegan al mismo tiempo varios canjes del código vigente
- **THEN** exactamente uno tiene éxito

### Requirement: La sesión dura lo que dura el proceso

La sesión MUST ser válida solo para el proceso que la creó. El servidor MUST NOT guardar el código ni la sesión en disco.

#### Scenario: Reinicio

- **WHEN** el servidor se reinicia y llega un pedido con la cookie anterior
- **THEN** el pedido se rechaza

#### Scenario: Cierre ordenado

- **WHEN** la persona interrumpe el comando
- **THEN** el servidor deja de escuchar, libera el puerto y el comando termina sin error

### Requirement: Los pedidos sin sesión se rechazan

Todo pedido MUST exigir una sesión válida, salvo los de la página de acceso, sus recursos y el canje del código. Un pedido sin sesión MUST NOT recibir datos.

#### Scenario: Sin cookie

- **WHEN** llega un pedido a `/api/v1/meta` sin cookie de sesión
- **THEN** el servidor responde 401 sin datos

#### Scenario: Cookie falsa

- **WHEN** llega un pedido con una cookie que el servidor no emitió
- **THEN** el servidor responde 401 sin datos

#### Scenario: Con sesión

- **WHEN** llega un pedido a `/api/v1/meta` con la cookie válida
- **THEN** el servidor responde con la versión de Active Stack

#### Scenario: Ruta desconocida

- **WHEN** llega un pedido sin sesión a una ruta que no existe
- **THEN** el servidor responde 401 sin revelar si la ruta existe

### Requirement: Host ajeno rechazado

El servidor MUST rechazar todo pedido cuyo `Host` no sea exactamente `127.0.0.1` seguido del puerto en uso, incluso con sesión válida y en las rutas públicas.

#### Scenario: Reasignación de DNS

- **WHEN** llega un pedido con `Host` de un dominio ajeno que resuelve a `127.0.0.1`
- **THEN** el servidor responde 403

#### Scenario: Otro nombre o puerto

- **WHEN** llega un pedido con `Host` igual a `localhost` o con otro puerto
- **THEN** el servidor responde 403

### Requirement: Origin ajeno rechazado

El servidor MUST rechazar todo pedido con un `Origin` distinto del propio. Todo pedido que no sea `GET` ni `HEAD` MUST traer el `Origin` propio. MUST NOT emitir cabeceras CORS que habiliten otros orígenes.

#### Scenario: Otro sitio

- **WHEN** llega un pedido con `Origin` de otro sitio, de otro puerto local o con valor `null`
- **THEN** el servidor responde 403

#### Scenario: Escritura sin Origin

- **WHEN** llega un `POST` sin cabecera `Origin`
- **THEN** el servidor responde 403

#### Scenario: Verificación previa de otro origen

- **WHEN** llega un `OPTIONS` desde otro origen
- **THEN** el servidor responde 403 sin cabeceras `Access-Control-Allow-*`

### Requirement: Los pedidos de otra página del navegador se rechazan

Cuando el navegador declara la procedencia del pedido, el servidor MUST aceptar solo la propia página o una navegación iniciada por la persona.

#### Scenario: Otro puerto local

- **WHEN** una página servida en otro puerto de `127.0.0.1` pide un recurso con la cookie válida
- **THEN** el servidor responde 403

#### Scenario: Apertura desde el comando

- **WHEN** el navegador abre la dirección de acceso lanzada por el comando
- **THEN** el servidor entrega la página de acceso

### Requirement: Las respuestas se protegen en el navegador

Toda respuesta MUST impedir su inclusión en marcos de otras páginas, la deducción de tipos de contenido, el envío de la dirección como referente y su almacenamiento en caché, y MUST restringir los recursos a los del propio servidor.

#### Scenario: Cabeceras presentes

- **WHEN** el servidor responde cualquier pedido, aceptado o rechazado
- **THEN** la respuesta incluye esas protecciones

### Requirement: El comando abre el navegador o muestra la dirección

El comando MUST mostrar siempre la dirección de acceso. Salvo con `--no-open`, MUST intentar abrirla en el navegador predeterminado. Un fallo al abrirlo MUST NOT detener el servidor.

#### Scenario: Sin navegador disponible

- **WHEN** no se puede abrir el navegador
- **THEN** el comando lo avisa, conserva la dirección visible y sigue escuchando

#### Scenario: Apertura desactivada

- **WHEN** la persona usa `--no-open`
- **THEN** el comando no intenta abrir el navegador

### Requirement: Mensajes en español e inglés

Los mensajes del comando y de la página de acceso MUST estar disponibles en español y en inglés.

#### Scenario: Idioma elegido

- **WHEN** la persona ejecuta el comando con `--lang es` o `--lang en`
- **THEN** los mensajes se muestran en ese idioma

#### Scenario: Sin indicación

- **WHEN** no se indica idioma
- **THEN** se usa el idioma preferido guardado por Active Stack, o el predeterminado

### Requirement: El servidor no lee credenciales de agentes

El servidor de la interfaz MUST NOT leer, guardar ni transmitir credenciales de ningún agente. El proyecto MUST tener una prueba automática que falle si el servidor gana la capacidad de leer archivos de la máquina.

#### Scenario: Prueba estructural

- **WHEN** un cambio agrega al servidor acceso a archivos del disco o a los adaptadores de agentes
- **THEN** la prueba falla y nombra lo agregado

#### Scenario: Credenciales señuelo

- **WHEN** la carpeta de usuario contiene credenciales señuelo de los agentes y se recorren todas las rutas con sesión válida
- **THEN** ninguna respuesta contiene su contenido

### Requirement: El código y la sesión no se registran

El servidor y el comando MUST NOT escribir la cookie de sesión en su salida. El código MUST aparecer solo en la dirección de acceso que se le muestra a la persona.

#### Scenario: Salida del comando

- **WHEN** se canjea el código y se hacen pedidos, aceptados y rechazados
- **THEN** la salida no contiene el valor de la sesión ni repite el código
