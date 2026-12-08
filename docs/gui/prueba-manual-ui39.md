# Prueba manual de `ui39-contrato-eventos-UI` antes de cualquier push

Requisitos: Windows, Claude Code con sesión iniciada y cupo disponible, una carpeta de prueba con Git y un archivo de texto. No uses un proyecto con trabajo sin guardar.

## 1. Abrir el panel

1. `active-stack gui --detach` (o «abrí el panel» al agente). Debe abrirse el navegador sin quedar el código a la vista en la barra.
2. `active-stack gui --status` informa PID y puerto 7420.

## 2. Proyectos y Resumen

1. Agregar la carpeta de prueba con «Abrir carpeta existente». No debe modificarla.
2. En Resumen, la rama, Git y lo detectado coinciden con la carpeta.

## 3. Fundación en chat

1. En Fundación, elegir Claude y pedir la fundación o una fase. El diálogo no debe decir que se abrirá una terminal si ofrece chat.
2. «Abrir en chat»: el primer mensaje se envía solo.
3. **Pendiente de la sesión anterior:** ver llegar la primera pregunta del agente y responderla en pantalla. El recorrido marca «Pregunta pendiente».
4. Una escritura llega como permiso con diff. Aprobar y comprobar que el archivo cambió exactamente como se mostró; en otro intento, rechazar y comprobar que quedó intacto.

## 4. Sesiones

1. Alternar Calmo y Detallado; en Detallado aparece el inspector de siete pestañas.
2. Cambiar el modo de permisos; «Omitir permisos» pide confirmación.
3. Abrir una segunda sesión en la misma carpeta: debe usar un worktree separado.
4. Cerrar una terminal de Claude y reanudarla.

## 5. Esta máquina

1. Agentes: «Revisar plan» de una instalación no escribe nada.
2. Crear un backup manual y renombrarlo.
3. No aplicar Restaurar ni Desinstalar en una máquina con configuración real.

## 6. Apagar

`active-stack gui --stop` cierra el panel y todas las sesiones.

## Resultado

Anotá fecha, versión de Claude Code y qué pasó en cada punto. No se hace push ni PR de la rama hasta que esto esté verificado y las revisiones `[revisar]` estén aprobadas.
