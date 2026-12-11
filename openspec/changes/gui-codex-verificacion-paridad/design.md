# Diseño de la verificación

## Fuentes y alcance

La auditoría del 9 de diciembre de 2026 define los casos y sus datos sintéticos. La matriz separa esa línea base de las pruebas posteriores de Active Stack y de las nuevas ejecuciones en Codex Desktop. Los ensayos se atribuyen al cliente, versión, entorno, nivel de acceso y fuente que los acreditan.

Una ejecución de App Server con un proveedor sintético permite comprobar los eventos y la interfaz. Un fixture permite comprobar las respuestas del adaptador y los estados de la interfaz. Para marcar paridad verificada se necesita completar el mismo caso con los dos productos y con permisos, cuenta y entorno comparables.

## Reproducción

1. Crear un repositorio sintético con al menos un commit y un segundo proyecto de control. Colocar las muestras de la auditoría fuera del worktree para los adjuntos y copiarlas dentro únicamente para A20. Preparar `lectura.txt` con `AZAFRAN-2684`, `muestra.txt` con `ORQUIDEA-6831`, `muestra.pdf` de una página con texto seleccionable que contenga `CEDRO-5942` y `muestra.png` con un círculo violeta a la izquierda y un rectángulo verde a la derecha.
2. Anotar fecha, commits, sistema, versiones de Desktop, Active Stack y Codex CLI, modelo, esfuerzo, tipo de cuenta, conectores habilitados, red, perfil de permisos y revisión. Usar el mismo modelo disponible en ambos lados y permisos equivalentes al caso.
3. Ejecutar A1–A21 desde el compositor de cada producto. Usar un chat nuevo cuando cambien los permisos o se aísle una fase. Para A6 separar búsqueda, pregunta y cancelación. En A21 repetir el reinicio con y sin guardar el hilo.
4. Conservar por caso la salida visible, el estado final, la razón de cualquier discrepancia y una captura o extracto reproducible. Limitar las pruebas de conectores a recursos sintéticos de solo lectura y registrar el alcance concedido sin exponer identidad ni credenciales.
5. Marcar `Paridad verificada` cuando ambos productos cumplan el mismo criterio y dejar evidencia suficiente para que otra persona repita el caso. Si una política o un formato impide la comparación, identificar esa condición y mantener el caso abierto.

## UI Mockups

Decision: no (no UI)
