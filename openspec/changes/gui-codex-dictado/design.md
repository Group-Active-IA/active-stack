## Context

El mensaje del compositor React es un borrador controlado con un límite UTF-8 que incluye adjuntos. Codex Desktop aporta la referencia de transcribir antes de enviar. La Web Speech API de base puede reconocer remotamente y su extensión local comprueba la instalación del paquete por idioma. [Web Speech API](https://developer.mozilla.org/en-US/docs/Web/API/Web_Speech_API/Using_the_Web_Speech_API)

## Decisions

- Consultar `SpeechRecognition.available` con `processLocally: true` únicamente tras activar «Dictar». Solo se comienza con estado `available` y una instancia que soporte `processLocally`. El idioma es el seleccionado en la interfaz (`es-AR` o `en-US`).
- Mantener el texto final provisional en memoria hasta `end`. «Terminar dictado» solicita el final del navegador. Cancelar, error, pérdida de visibilidad o cambio de sesión descarta los resultados pendientes y aborta el motor.
- Insertar al terminar a continuación del borrador actual y aplicar el mismo límite UTF-8 de escritura. El compositor se puede editar mientras escucha. La acción normal de enviar queda disponible después de terminar o cancelar.
- El servidor de Active Stack no recibe ni guarda audio. Cuando el estado del paquete es distinto de `available`, enfocar el campo y mencionar la entrada de voz del teclado como alternativa del sistema operativo.

## UI Mockups

Decision: no (project policy)

Se usan los controles y los estados de texto del sistema de diseño revisión 4.
