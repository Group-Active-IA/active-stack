# gui-web-shell Specification

## Purpose

Define la estructura de la aplicación web de Active Stack: navegación, idiomas, estilos que salen del sistema de diseño aprobado y componentes base accesibles sobre los que las demás pantallas se construyen.

## Requirements

### Requirement: Navegación acordada con una pantalla provisoria por ruta

La aplicación SHALL ofrecer la navegación de la propuesta: Proyectos (con Agregar o crear), Catálogo y Esta máquina; dentro de un proyecto, Resumen, Trabajo, Sesiones, Fundación, Arneses y Documentos; dentro de Esta máquina, Agentes, Actualizaciones, Backups, Configuración y Uso. Mientras una pantalla no exista, su ruta MUST mostrar un aviso de que todavía no está disponible.

#### Scenario: Recorrer cada entrada

- **WHEN** la persona abre cada entrada de la navegación
- **THEN** ve el título de esa sección, la entrada queda marcada como actual y aparece el aviso de pantalla pendiente

#### Scenario: Ruta inexistente

- **WHEN** la persona abre una ruta que no existe
- **THEN** ve un aviso de que no se encontró la página y un enlace para volver al inicio

### Requirement: Recargar conserva la pantalla

Abrir una ruta directamente o recargar la página SHALL mostrar la misma pantalla, sin que el servidor deba conocer las rutas de la aplicación.

#### Scenario: Recarga en una ruta interna

- **WHEN** la persona recarga la página estando en Esta máquina, Backups
- **THEN** vuelve a ver Esta máquina, Backups

### Requirement: Español e inglés completos

Todo texto visible SHALL existir en español y en inglés, con las mismas claves en ambos idiomas y ningún valor vacío. La persona MUST poder cambiar de idioma sin recargar. Mientras el idioma del motor no esté disponible para la interfaz, el inicial sale del navegador y, si no es uno de los dos, es español.

#### Scenario: Cambiar de idioma

- **WHEN** la persona elige inglés
- **THEN** todos los textos visibles pasan a inglés sin recargar

#### Scenario: Paridad de claves

- **WHEN** corre la prueba de textos
- **THEN** falla si una clave existe en un idioma y falta en el otro, o si algún valor está vacío

### Requirement: Los estilos salen solo del sistema de diseño aprobado

Colores, tipografía, espaciados, radios, sombras y movimiento SHALL tomarse de los tokens del sistema de diseño del proyecto. Los componentes MUST NOT definir esos valores por su cuenta.

#### Scenario: Cambiar un token

- **WHEN** se cambia el valor de un token de color en el sistema de diseño y se vuelve a compilar
- **THEN** todos los componentes que lo usan muestran el color nuevo sin tocar el código de los componentes

#### Scenario: Valor suelto en un componente

- **WHEN** corre la comprobación de estilos y un componente trae un color o una medida literal fuera de los tokens
- **THEN** la comprobación falla y nombra el archivo

### Requirement: Componentes base accesibles

Los componentes base (botón, insignia de estado, pestañas, aviso, estado vacío y estado de carga) SHALL poder usarse solo con teclado, mostrar el foco con claridad y tener nombre accesible. El botón MUST distinguir los estados normal, foco, deshabilitado y en curso.

#### Scenario: Uso solo con teclado

- **WHEN** la persona recorre la navegación y los componentes con Tab, Mayús+Tab, Enter y Espacio
- **THEN** alcanza y activa cada control, el foco siempre se ve y el orden sigue el del contenido

#### Scenario: Botón en curso

- **WHEN** un botón está en curso
- **THEN** no acepta otra activación y lo comunica también a los lectores de pantalla

### Requirement: Usable en móvil y en escritorio

La aplicación SHALL poder usarse con 390 píxeles de ancho y con 1440, sin scroll horizontal de la página. En el ancho chico, la navegación MUST plegarse sin perder ninguna entrada.

#### Scenario: Ancho de móvil

- **WHEN** la ventana mide 390 por 844
- **THEN** la navegación está plegada, se abre con un control y da acceso a todas las entradas, y la página no desborda

#### Scenario: Movimiento reducido

- **WHEN** el sistema operativo pide movimiento reducido
- **THEN** las animaciones se eliminan o se reducen a un cambio sin desplazamiento

### Requirement: No guarda credenciales ni datos sensibles

La aplicación MUST NOT leer ni guardar credenciales de ningún agente, y SHALL NOT guardar datos en el almacenamiento del navegador.

#### Scenario: Almacenamiento bloqueado

- **WHEN** el navegador bloquea el almacenamiento local
- **THEN** la aplicación se muestra completa, usa el idioma del navegador y no muestra errores
