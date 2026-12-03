# G13 · Alineación con Figma

El responsable aprobó U-30, U-32 y ODD el 3 de diciembre de 2026. Base de la comparación: `3d359cd` (PR #151), rama `ui11-alineacion-figma-UI`.

## U-30 · Cómo se verifica

Rige `system-only`, revisión 3. Cada pantalla se contrasta con su nodo de Figma y con la app compilada a 390×844 y 1440×900. Se comparan jerarquía, navegación, estados, datos y acciones. Las diferencias se justifican con el contrato de la pantalla, las fuentes de datos y el sistema aprobado. Otra persona debe revisar y aprobar la comparación al verificar la implementación.

Las capturas de base usan Chrome, un perfil descartable y dos proyectos de prueba. El recorrido registró cero errores de consola, pedidos fallidos y desborde horizontal. Sesiones se capturó sin conversación activa y Uso sin cupo observado. Para esos estados se consultó también la evidencia previa de [chat con permiso](evidencia/g9/1440-chat-permiso.png) y [cupo observado](evidencia/g11/1440-cupo-claude.png).

## Barra

La separación global y de proyecto de Figma ya existe. En escritorio se puede plegar la barra y en móvil se abre desde Menú. La vista de Sesiones v2 gana espacio con un riel de iconos. En el riel actual, ES y EN se parten en dos líneas. Verificar el contexto al entrar y salir del proyecto, la ruta activa y el cierre con Escape y devolución de foco en móvil. La evidencia de la barra de proyecto plegada acompaña la ficha de Sesiones.

[Figma global](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-764) · [Figma de proyecto](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-706) · [390×844](evidencia/g13/barra-global-390.png) · [1440×900](evidencia/g13/barra-global-1440.png)

## Proyectos

Ya existen cuatro métricas, búsqueda, filtros, tarjetas y bandeja. Figma usa dos columnas de tarjetas en escritorio y reúne aprobaciones, identidad y revisiones de PR en «Te necesitan». La GUI muestra permisos de chat y enlaza al pedido exacto. Verificar el tablero con proyectos y sin ellos, y la salida del alta hacia el Resumen correcto. Las nuevas entradas de bandeja requieren fuentes comprobables antes de incorporarse.

[Figma](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-774) · [390×844](evidencia/g13/proyectos-390.png) · [1440×900](evidencia/g13/proyectos-1440.png)

## Fundación

La app ya muestra estados y permite revisar el pedido desde cada fase habilitada. Figma expone la variante y el archivo junto a la fila e incluye una salida al trabajo al completar la fundación. La app agrupa requisitos y variantes en un desplegable. Verificar fases completadas, diferidas y sin registro, el pedido revisable y el tratamiento especial de Roadmap.

[Figma](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-1551) · [390×844](evidencia/g13/fundacion-390.png) · [1440×900](evidencia/g13/fundacion-1440.png)

## Sesiones

Ya existen pestañas, ruta y rama, selector de chat o terminal y panel Acción/Detalles con revisión de cambios mediados. El frame de SDD también muestra progreso y próximas acciones. Esos datos dependen de la unidad de trabajo que la app pueda identificar. Verificar la sesión vacía, el chat con permiso pendiente y que la aprobación alcance exactamente al cambio presentado.

[Figma SDD](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=48-625) · [390×844](evidencia/g13/sesiones-390.png) · [1440×900](evidencia/g13/sesiones-1440.png)

## Uso

La referencia de Orca incluida en Figma muestra varios proveedores en un resumen compacto. La GUI consulta un proveedor a la vez y conserva ventanas, fecha y fuente de Claude, y evidencia por proyecto. Verificar cupo vigente, vencido y ausente. Cualquier resumen debe distinguir porcentaje restante, ventana y fecha de restablecimiento.

[Referencia en Figma](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=13-19) · [390×844](evidencia/g13/uso-390.png) · [1440×900](evidencia/g13/uso-1440.png)

## U-32 · Orden y alcance aprobados

1. **Tarjetas de ejemplo y alta modal.** Conservar la consigna editable y su borrador. Abrir el alta desde Proyectos en un diálogo con foco y cierre accesibles, acceso por URL y salida al Resumen tras registrar. Mantener las seis comprobaciones de la app. El [nodo de alta](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-907) muestra cinco.
2. **Revisá antes de aplicar.** Mejorar la presentación de la revisión que ya ofrecen las operaciones y los permisos mediados, usando la acción y el diff disponibles. El alcance aprobado conserva el modelo de permisos existente.
3. **Qué datos recibe el agente.** Mostrar antes de enviar el agente o proveedor, la carpeta y el alcance que la GUI conoce. Distinguir los datos enviados en ese momento del acceso que el agente puede ejercer durante la sesión.
4. **Aviso de cupo de Claude.** Usar la observación vigente y consentida de G11. Mostrar la ventana afectada y el restablecimiento cuando esté disponible. Umbral y frecuencia quedan por especificar en el contrato del aviso.
5. **Guía de primer uso.** Diferida a otra entrega, donde se definirá su relación con el flujo de entrada y los requisitos de inicio.

## Primera intervención · Tarjetas y alta modal

| Vista | Contraste | Capturas de la app |
|---|---|---|
| Tarjetas de ejemplo | La consigna y «Empezar» preceden a tres tarjetas, como en el [marco v2](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=62-806). La app conserva los ejemplos de G12 y muestra selección y foco. En escritorio usa tres columnas y en móvil las apila. El acceso secundario abre el formulario de alta. | [390×844](evidencia/g13/implementacion/tarjetas-390.png) · [1440×900](evidencia/g13/implementacion/tarjetas-1440.png) |
| Alta modal | Conserva los tres orígenes, la inspección de solo lectura y los controles del [marco de alta](https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-907). El formulario aparece sobre Proyectos, conserva el selector del sistema y muestra seis comprobaciones. En móvil, la inspección se puede desplazar con Cancelar y Agregar al panel visibles. | [390×844](evidencia/g13/implementacion/alta-modal-390.png) · [1440×900](evidencia/g13/implementacion/alta-modal-1440.png) |

Para el contraste se usaron los marcos de escritorio de Figma. La adaptación móvil se verificó en la app compilada. En ambos tamaños se recorrieron selección por teclado, restauración de borradores, avance con la consigna, cierre y restitución del foco con Escape, conservación de la búsqueda, selector de carpeta anidado, seis comprobaciones, registro con salida a Resumen y URL directa. No se observaron errores de consola, pedidos fallidos ni desborde horizontal. Impeccable señaló Inter en el alta, fuente de la revisión 3 aprobada. La revisión por otra persona queda pendiente.
