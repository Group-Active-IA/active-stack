# Propuesta de seguridad: cambiar los permisos desde el chat (F6) `[revisar]` ALTO

Estado: **niveles 1 y 2 aprobados por Juan Cruz (2026-12-07) e implementados. El nivel 3 NO está aprobado y no existe: el servidor rechaza cualquier valor distinto de `ask` y `read`.**

Los niveles dependen del agente: el servidor informa `permissionLevels` por chat y la interfaz muestra solo esos. Un agente que no puede mostrar diff no ofrece selector. «Solo leer» se aplica en el manager (rechaza cada pedido de edición sin mostrarlo), sin reiniciar el agente y sin perder el historial; solo vuelve el chat más estricto, nunca más permisivo que el perfil con el que arrancó.

## Qué se pide
Un selector junto al cuadro de texto, como el de Claude, con tres niveles:
1. **Pedir permiso para editar** (por defecto): hoy es el perfil mediado (Edit/Write con aprobación por diff).
2. **Solo leer**: sin herramientas de escritura.
3. **Permitir ediciones**: el agente edita sin preguntar.

## Riesgos
- El nivel 3 elimina la aprobación por diff, que es la protección actual (decisión C: se conserva).
- Cambiar de nivel hoy exige reiniciar el proceso del agente (los permisos se fijan al arrancar con `--permission-mode` y `--tools`). Cambiar «en vivo» puede perder el turno en curso.
- Claude y Codex/OpenCode manejan permisos distinto; no es seguro asumir que los tres niveles existen en todos.

## Propuesta
- Niveles 1 y 2 primero; reinicio de la sesión con confirmación visible, conservando el historial.
- Nivel 3 **no se implementa** salvo aprobación explícita; si se aprueba: confirmación escrita cada vez, solo dentro de la carpeta del proyecto, aviso permanente en el encabezado y vuelta automática al nivel 1 al cerrar la sesión.
- El nivel actual siempre visible en el selector. Se ofrece solo lo que el agente declare en `Capabilities`.

## A decidir
- ¿Se aprueban los niveles 1 y 2?
- ¿Se descarta o se aprueba el nivel 3, con esas condiciones?
