# Proposal

## Why

La interfaz visual de Active Stack (hito A, fase F1) necesita una aplicación web que el binario único sirva sin pedir Node al usuario. Hoy no existe `web/`, `release.yml` no compila ningún frontend y no hay navegación, estilos ni componentes sobre los que construyan GUI-05 y las fichas siguientes. GUI-05 (catálogo y registro de componentes) depende de esta base junto con el servidor (GUI-02) y la capa común (GUI-03), así que cuanto antes quede fija la forma del frontend, antes pueden trabajar en paralelo.

La prueba 4 de la fase F0 sigue sin resolverse: no se sabe si el pipeline de release puede compilar y embeber el frontend. Este change la resuelve primero, porque si falla se redefine la fase antes de escribir pantallas.

## What Changes

- Nuevo paquete Go `web/` que embebe el frontend compilado con `go:embed` y lo expone como `fs.FS`, con un aviso claro cuando el binario se compiló sin frontend.
- Aplicación React, TypeScript y Vite en `web/`, con navegación (Proyectos con Agregar o crear, Catálogo, Esta máquina y las secciones de un proyecto) y una pantalla provisoria por ruta.
- Sistema de diseño del proyecto en `design-system/`, creado desde el Figma oficial (Fusión, más v2 y Documentos) y aprobado por Juan Cruz antes del primer cambio visual. Modo `system-and-mockups`, decidido en GUI-00.
- Componentes base de la interfaz (botón, insignia de estado, pestañas, aviso, estado vacío y de carga) que usan solo los tokens del sistema de diseño.
- Textos en español e inglés desde el primer día, con un chequeo de que ambos idiomas tengan las mismas claves.
- `release.yml` instala Node, instala dependencias, compila el frontend y comprueba que el paquete `web` lo lleva embebido, antes de construir el instalador y los binarios. Los binarios lo incluyen cuando el comando que sirve la interfaz importe el paquete (GUI-05).
- Resultado escrito de la prueba 4 en la ficha GUI-04.

No incluye: servidor HTTP, autenticación ni llamadas a la API (GUI-02), capa de aplicación (GUI-03), registro de componentes, genéricos de tarjeta y fila ni pantallas con datos reales (GUI-05 en adelante), PWA instalable (D14) ni terminal o chat.

## Capabilities

### New Capabilities

- `gui-web-embedding`: el frontend se compila en el pipeline de release, se embebe en el binario y se entrega como sistema de archivos de solo lectura, sin tocar la red ni exigir Node a quien instala.
- `gui-web-shell`: la aplicación web ofrece la navegación acordada, textos en español e inglés, estilos que salen del sistema de diseño aprobado y un conjunto de componentes base accesibles.

### Modified Capabilities

Ninguna. Ninguna capacidad existente cambia sus requisitos: las `windows-gui-*` describen el instalador de escritorio, que se mantiene sin cambios (D8).

## Impact

- Código nuevo: `web/` (paquete Go y aplicación) y `design-system/`.
- `.github/workflows/release.yml`: pasos de Node y verificación del embebido.
- Dependencia nueva en el pipeline: Node y npm (fijados con `.nvmrc` y `package-lock.json`). Ningún cambio en el binario para quien ya lo tiene instalado.
- Los binarios de release van a crecer unos 220 kB con esta base cuando se conecte el frontend (medido en la prueba 4). No hay tope aprobado `(TBD)`.
- Sin archivos en común con GUI-01, GUI-02 ni GUI-03, que avanzan en paralelo. GUI-05 usa `web.Assets()` y trabaja sobre `web/src/generic/` y `web/src/screens/`, ya con esta ficha integrada. Ninguna ruta de otra ficha se edita desde acá.
- Gasto: la prueba 4 usa corridas manuales del workflow en GitHub Actions. Tope: 3 corridas, aprobado por Emiliano Caceres, responsable de GUI-04, el 2026-11-30. El repositorio es público, así que esos minutos no se cobran.
