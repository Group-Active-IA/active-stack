## Context

El mensaje del compositor React es un borrador controlado con un límite UTF-8 que incluye adjuntos. Codex Desktop aporta la referencia de transcribir antes de enviar. La Web Speech API de base puede reconocer remotamente y su extensión local comprueba la instalación del paquete por idioma. [Web Speech API](https://developer.mozilla.org/en-US/docs/Web/API/Web_Speech_API/Using_the_Web_Speech_API)

## Decisions

- Consultar `SpeechRecognition.available` con `processLocally: true` únicamente tras activar «Dictar». Solo se comienza con estado `available` y una instancia que soporte `processLocally`. El idioma es el seleccionado en la interfaz (`es-AR` o `en-US`).
- Mostrar la acción «Activar paquete de idioma» para `downloadable` o `downloading` cuando existe `SpeechRecognition.install`. Una consulta puede devolver `downloadable` por privacidad aunque el dispositivo ya tenga el paquete. El clic informado llama a `install` para ese idioma y la GUI vuelve a ofrecer «Dictar» después de preparar el paquete. [Disponibilidad por idioma](https://developer.mozilla.org/en-US/docs/Web/API/SpeechRecognition/available_static)
- Mantener el texto final provisional en memoria hasta `end` o un error del motor. «Terminar dictado» solicita el final del navegador. Cancelar, perder visibilidad o cambiar de sesión descarta los resultados pendientes y aborta el motor. Escape cancela el dictado antes de atender otros atajos de la GUI.
- Insertar al terminar a continuación del borrador actual y aplicar el mismo límite UTF-8 de escritura. El compositor se puede editar mientras escucha. La acción normal de enviar queda disponible después de terminar o cancelar.
- El servidor de Active Stack no recibe ni guarda audio. Si el navegador no ofrece reconocimiento local para ese idioma, enfocar el campo y mencionar el dictado del teclado del sistema, que puede usar la nube según su configuración.

## UI Mockups

Decision: no (project policy)

Se usan los controles y los estados de texto del sistema de diseño revisión 4.
