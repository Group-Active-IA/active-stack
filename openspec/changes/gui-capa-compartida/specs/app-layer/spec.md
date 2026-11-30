# Spec Delta

## Purpose

Define la capa de aplicación común del motor de Active Stack: las operaciones que los front ends (el contrato de Windows, la terminal y la interfaz visual) comparten, la garantía de que extraerlas no cambia lo que hoy ven el instalador y la TUI, y la regla de que la capa no depende de sus consumidores.

## ADDED Requirements

### Requirement: La capa expone las operaciones del motor sin transporte

La capa de aplicación SHALL ofrecer, a cualquier consumidor del mismo binario, las operaciones: detectar agentes y dependencias, armar las opciones de instalación y de desinstalación, listar starters, listar backups y accionarlos (restaurar, borrar, renombrar), y planificar y ejecutar instalación y desinstalación con avance observable. Sus resultados MUST NOT contener JSON ni texto de terminal.

#### Scenario: Dos consumidores obtienen el mismo resultado

- **WHEN** el contrato de Windows y un consumidor de prueba piden la misma operación con las mismas entradas, idioma y estado de disco
- **THEN** la respuesta del contrato de Windows y el resultado de la capa contienen los mismos datos y solo difiere la forma en que cada uno los presenta

#### Scenario: El resultado no trae presentación

- **WHEN** una operación de la capa devuelve su resultado a un consumidor
- **THEN** el resultado es un valor tipado, sin etiquetas de serialización y sin haber escrito en la salida estándar

### Requirement: Las respuestas de lectura del contrato de Windows quedan idénticas byte a byte

Después de extraer la capa, cada respuesta de `active-stack windows options|uninstall-options|starters list|backups list|backups restore|delete|rename` SHALL producir los mismos bytes que antes, salvo el valor de `timestamp` y las rutas temporales, con la misma terminación de línea, el mismo escape de caracteres y la misma distinción entre `null` y lista vacía, en inglés y en español.

#### Scenario: Respuestas de lectura sin cambio

- **WHEN** se ejecutan `options`, `uninstall-options`, `starters list` y `backups list` contra un catálogo, un registro y un disco fijos, antes y después de la extracción
- **THEN** la salida normalizada de cada comando es idéntica en `en` y en `es`

#### Scenario: Acciones de backup sin cambio

- **WHEN** se restaura, borra o renombra un backup existente, o se pide un identificador inexistente, una acción desconocida o un almacén ilegible
- **THEN** la respuesta `{success,message,id}` y el código de salida coinciden con los de antes, mensaje incluido

### Requirement: La respuesta de detect conserva su forma y su contenido

La respuesta de `active-stack windows detect` SHALL conservar el sobre (nombres y orden de claves, tipos y salto de línea final) y el contenido derivado de entradas fijas. Los valores de dependencias que provienen de la máquina real no se comparan byte a byte.

#### Scenario: Forma de la corrida real

- **WHEN** `detect` corre contra la máquina de pruebas, con los valores dependientes de la máquina enmascarados
- **THEN** las claves, su orden, los tipos y el salto de línea final coinciden con la captura previa

#### Scenario: Contenido con entradas fijas

- **WHEN** se detectan carpetas de configuración fijas (incluido un agente sin adaptador y una carpeta huérfana) y se mapea un reporte de dependencias fijo, con y sin listas vacías
- **THEN** `detected_agents` y el bloque `dependencies` coinciden con la captura previa, incluidos los campos que valen `null`

### Requirement: El flujo de instalación conserva su orden y su texto

La instalación SHALL ejecutar, en este orden: construir el plan, resolver `--dry-run` sin ejecutar nada, comprobar las dependencias requeridas antes de cualquier escritura, ejecutar el plan y recién entonces registrar la selección. El texto que la terminal imprime y que el contrato de Windows reenvía como eventos `step_output` MUST ser el mismo, en el mismo orden que antes.

#### Scenario: Flujo de eventos y texto en una instalación exitosa

- **WHEN** una instalación termina con éxito con pasos que informan avance, descarga y degradación
- **THEN** el flujo de eventos y el texto reenviado coinciden con la captura previa y el último evento es `install_finished` con `success: true`

#### Scenario: Dependencia faltante aborta antes de escribir

- **WHEN** falta una dependencia requerida por los arneses elegidos
- **THEN** la instalación termina con código 1, imprime el reporte y las pistas de instalación y no escribe ningún archivo del usuario

#### Scenario: Dry-run no modifica nada

- **WHEN** la instalación o la desinstalación se piden con `--dry-run`
- **THEN** se informan los pasos previstos, el código de salida es 0, no se ejecuta ningún paso y no se registra la selección

#### Scenario: Fallo con reversión

- **WHEN** un paso del plan falla durante la ejecución, con reversión exitosa o fallida
- **THEN** el código de salida es 1, se informa la reversión como antes y no se registra la selección

#### Scenario: Evento de descarga sin observador de descargas

- **WHEN** un arnés externo informa una descarga y el consumidor no registró observador de descargas
- **THEN** la instalación termina como antes y no falla por la falta de observador

#### Scenario: El registro de la selección conserva su lugar en el texto

- **WHEN** una instalación termina con éxito y la devolución de llamada de éxito inspecciona el texto ya escrito
- **THEN** ve el reporte de verify y el resumen de degradados, igual que antes

#### Scenario: Flujo de starters

- **WHEN** `windows starters install` completa, falla o se pide con `--dry-run`
- **THEN** el flujo de eventos coincide con el de `windows install` y su evento final es `starter_finished`

### Requirement: Las dos rutas de desinstalación conservan sus diferencias actuales

La desinstalación por contrato de Windows y la desinstalación por terminal SHALL seguir comportándose como hoy, sin unificarse: la ruta de terminal lee el manifiesto de `--restore-manifest` y respeta `--overwrite-edited`; la ruta de Windows no lo hace, de modo que la estrategia `restore` termina con un plan fallido. Este comportamiento se deriva a un change propio en `main` y no se corrige acá.

#### Scenario: Estrategia restore por el contrato de Windows con manifiesto

- **WHEN** `windows uninstall --strategy restore --restore-manifest <ruta válida>` se interpreta con `ParseUninstallFlags` y se ejecuta
- **THEN** la ruta se ignora, el flujo emite `step_failed` con la fase `uninstall` y termina con `uninstall_finished` con `success: false` y código de salida 1, como antes

#### Scenario: Estrategia restore por el contrato de Windows sin manifiesto

- **WHEN** `windows uninstall --strategy restore` se ejecuta sin `--restore-manifest`
- **THEN** el resultado es el mismo que con manifiesto, de modo que se distingue «ruta ignorada» de «ruta ausente»

#### Scenario: Estrategia restore por la terminal

- **WHEN** `uninstall --strategy restore --restore-manifest <ruta>` se ejecuta con un manifiesto válido
- **THEN** el manifiesto se lee y se pasa al plan, como antes

#### Scenario: Flujos de desinstalación de Windows

- **WHEN** `windows uninstall` completa, se pide con `--dry-run`, falla al armar el plan, o un paso falla durante la ejecución con reversión exitosa o fallida
- **THEN** los eventos y el código de salida coinciden con los de antes, y la devolución de llamada de éxito solo se invoca tras un éxito

#### Scenario: Fallo de ejecución por la terminal

- **WHEN** un paso de `uninstall` falla durante la ejecución con reversión exitosa o fallida
- **THEN** el texto `Uninstall failed` y el estado de la reversión coinciden con los de antes y el código de salida es 1

### Requirement: Los backups visibles son solo las dos ranuras del instalador

La lista de backups de la capa SHALL contener únicamente las ranuras `install` y `uninstall` bajo `<home>/.active-stack/backups`, omitiendo las ranuras que no existen y los directorios internos de reversión por arnés.

#### Scenario: Directorios internos no aparecen

- **WHEN** el almacén contiene `install`, `uninstall` y un directorio interno de un arnés
- **THEN** la lista solo trae los backups de `install` y de `uninstall`

#### Scenario: Almacén vacío o ausente

- **WHEN** no existe ninguna ranura
- **THEN** el resultado es una lista vacía y no un error

### Requirement: La capa no depende de sus consumidores

Ningún paquete de la capa de aplicación MUST importar, directa ni transitivamente, a `cmd/active-stack/...`, `cmd/active-stack/headless`, `internal/tui` ni `internal/gui`. La dependencia SHALL ser de un solo sentido: los consumidores dependen de la capa y la capa depende del motor.

#### Scenario: Comprobación automática de imports

- **WHEN** la suite de pruebas recorre las dependencias de `internal/app`
- **THEN** ninguna ruta de import pertenece a los paquetes prohibidos y la prueba falla si aparece una

### Requirement: Las dependencias del motor llegan inyectadas

La capa SHALL recibir del consumidor el catálogo, el registro de agentes, la función que construye el plan, el detector de dependencias, el gancho de verificación y las devoluciones de llamada de éxito, y MUST NOT leer flags ni variables de proceso, ni tomar `os.Stdout` por su cuenta, ni guardar estado global modificable.

#### Scenario: Prueba con dependencias falsas

- **WHEN** una prueba de la capa inyecta un catálogo, un registro y un detector de dependencias falsos
- **THEN** la operación se ejecuta sin tocar la máquina real ni la salida estándar

### Requirement: Las superficies existentes no cambian

Los puntos de entrada exportados de `headless` usados por la TUI, por `starter add`, por `uninstall`, por `install` y por el contrato de Windows SHALL conservar su firma y su comportamiento, y las suites de la TUI, de `headless`, del despacho de Windows y del cliente del instalador MUST seguir en verde sin modificar sus aserciones.

#### Scenario: Suites previas en verde

- **WHEN** se ejecutan `go test ./...` y las pruebas del cliente del instalador de Windows tras el cambio
- **THEN** todas pasan y ninguna aserción preexistente fue editada para que pase
