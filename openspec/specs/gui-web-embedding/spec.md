# gui-web-embedding Specification

## Purpose

Define cómo el frontend de la interfaz visual se compila en el release, viaja dentro del binario único y se entrega sin red ni Node en la máquina de quien instala, sin romper las compilaciones que no lo incluyen.

## Requirements

### Requirement: El release compila el frontend antes que los binarios

El workflow de release MUST compilar el frontend antes de construir el instalador de Windows y los binarios de cada plataforma. Si esa compilación falla, el workflow SHALL fallar y no publicar ningún release.

#### Scenario: Corrida de validación sin publicar

- **WHEN** el workflow de release se dispara a mano
- **THEN** compila el frontend, construye el instalador y los binarios, sube el artifact de validación y no crea ningún release

#### Scenario: La compilación del frontend falla

- **WHEN** el frontend no compila durante un release con tag
- **THEN** el workflow termina en error antes de construir los binarios y no se publica ningún asset

### Requirement: El paquete del frontend lo lleva embebido

El paquete que entrega el frontend SHALL contener la salida compilada y exponerla como sistema de archivos de solo lectura con un `index.html` en su raíz. El workflow MUST comprobarlo antes de construir los binarios. Un binario incluye el frontend cuando lo importa el código que sirve la interfaz; esa conexión no es parte de esta capacidad.

#### Scenario: El release comprueba el embebido

- **WHEN** termina la compilación del frontend
- **THEN** una comprobación compila el paquete con esa salida, lee el `index.html` embebido y el workflow falla si no está

#### Scenario: Los cuatro binarios parten de la misma salida

- **WHEN** el release construye Windows amd64, Linux amd64, macOS amd64 y macOS arm64
- **THEN** los cuatro se compilan después de generar el frontend, a partir de la misma salida, y lo llevan en cuanto el código que sirve la interfaz importe el paquete

#### Scenario: Todavía ningún comando importa el paquete

- **WHEN** se construyen los binarios con este cambio
- **THEN** no incluyen el frontend, porque nada importa el paquete todavía, y la comprobación de que un ejecutable lo lleva (leer el `index.html` desde el binario generado) se hace en GUI-05, que conecta `web.Assets()` al comando que sirve la interfaz

### Requirement: Compilar sin frontend sigue funcionando y lo informa

Compilar, analizar y probar el código Go desde un clon limpio, sin Node ni frontend compilado, SHALL funcionar. El paquete que entrega el frontend MUST informar si el binario lo lleva, para que quien lo consuma muestre un aviso en vez de una página vacía.

#### Scenario: Clon limpio sin Node

- **WHEN** se corren `go build`, `go vet` y `go test` sobre todo el módulo en una máquina sin Node
- **THEN** terminan sin error

#### Scenario: Binario compilado sin frontend

- **WHEN** el paquete se consulta en un binario que no incluye el frontend
- **THEN** informa que no hay frontend y no devuelve un `index.html` inventado

### Requirement: La salida compilada no se versiona

La salida del frontend compilado MUST quedar fuera de Git. Un marcador vacío SHALL mantener el directorio para que el embebido compile en un clon limpio.

#### Scenario: Después de compilar el frontend

- **WHEN** se compila el frontend y se mira el estado de Git
- **THEN** ningún archivo generado aparece como nuevo ni modificado

### Requirement: El frontend compilado no depende de recursos externos

El frontend compilado SHALL funcionar sin pedir nada a otro origen y sin scripts en línea, para que el servidor pueda aplicar una política de contenido estricta. Las fuentes y los íconos MUST viajar dentro del binario.

#### Scenario: Carga sin red

- **WHEN** se abre la interfaz compilada sin conexión a internet
- **THEN** se ve completa, con sus fuentes e íconos, y el navegador no registra pedidos a otro origen

#### Scenario: Sin scripts en línea

- **WHEN** se inspecciona el `index.html` compilado
- **THEN** no contiene ningún script en línea y todo script se carga desde un archivo del mismo origen
