Rama `ui37-gui-codex-chat-perfiles-UI` desde `main-UI`. Gobernanza ALTO. Antes de implementar, obtener revisión expresa del diseño de confinamiento y la mediación. Bypass del chat con sandbox y sin confirmaciones fue aprobado el 2026-12-04.

## 1. Política del chat y arranque del App Server

- [x] 1.1 Resolver el perfil al crear el chat desde el recibo de Codex, propagarlo desde el servidor y congelarlo para la sesión. Probar los tres niveles, recibo ausente, inválido o ilegible, cambio de perfil entre sesiones y rechazo de overrides del navegador o de turno.
- [x] 1.2 Configurar y verificar el sandbox por perfil, el directorio canónico, las raíces protegidas y temporales, la red deshabilitada y el tratamiento de reglas de ejecución heredadas. Probar con la versión fijada que un permiso heredado no habilita ejecución sin confinamiento y que una política incompatible cierra el arranque antes de ejecutar comandos.
- [ ] 1.3 Habilitar las herramientas de lectura y shell. Reproducir el fallo de Windows, identificar el ajuste mínimo del entorno del hijo y comprobar en ambos orígenes de arranque que la CLI lee el marcador y ejecuta `git status` con sandbox. Cubrir en prueba la causa de arranque fallido sin degradación a ejecución abierta.

## 2. Decisiones y resultados en el chat

- [x] 2.1 Adaptar los pedidos al contrato de una decisión por hilo, turno e ítem. Probar en fixtures aprobación puntual elegible, rechazo, vencimiento, repetición, cambio de comando o carpeta, Bypass sin confirmaciones y denegación de solicitudes de escalación, red, ampliación o cambio de reglas. Confirmar en el protocolo real qué pedidos son elegibles.
- [x] 2.2 Preservar el diff de Estricto mediante escritura mediada confinada y verificar en pruebas de creación y edición que se aplican exactamente los bytes mostrados. Comprobar rechazo, preimagen desactualizada, carrera de sustitución de ruta, enlaces y junctions. Probar que el shell de Estricto sigue sin poder escribir.
- [x] 2.3 Publicar eventos de comando correlacionados y mostrar perfil, directorio, aviso de escritura directa, comandos, salida acotada, retorno y motivo de bloqueo. Probar estados de ejecución, error, truncamiento y autorización con el sistema de diseño revisión 3. Comprobar que los otros drivers mantienen sus flujos.

## 3. Verificación integrada

- [ ] 3.1 Con Codex autenticado desde la GUI y un proyecto Git descartable de Windows, verificar en los tres perfiles lectura de marcador, `git status`, los resultados de escritura previstos y bloqueos de escritura exterior por ruta, enlace o junction, red y reglas heredadas. Comprobar Bypass sin avisos de aprobación, cambio de perfil entre sesiones y conservación del worktree tras un arranque fallido. Registrar versión, política observada, resultados y plataformas verificadas.
- [x] 3.2 Revisar en la GUI los estados efectivos de sesión, aprobación y resultado en tamaños móvil y escritorio, con evidencia y revisión independiente. Validar los escenarios del change contra el resultado integrado antes de declararlo terminado.

## Workflow follow-up

- Registrar tiempo y tokens desde la primera sesión de implementación. Verificar integración y revisión del PR a `main-UI` antes de cerrar. Validar la evidencia de uso requerida antes de archivar el change.
