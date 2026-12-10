## Contexto

El App Server v2 informa `webSearch` en `item/started` y `item/completed`. La acción `search` puede omitir referencias y declarar solo las consultas. `openPage` y `findInPage` contienen la página consultada. La búsqueda autónoma admite un arreglo opcional de resultados con JSON extensible. `agentMessage` no expone anotaciones URL tipadas. MCP expresa `failed` sin una variante propia para denegación de autorización. La falla y los artefactos de una llamada MCP usan el mismo identificador de ítem y turno. Solo el estado de falla se emite para una llamada fallida.

## Decisiones

- Reutilizar eventos `tool.used` y `tool.result` vinculados por identificador derivado del turno y del ítem. Aprovechar el panel de aprobaciones existente para las decisiones que el servidor sí presenta como aprobación.
- Validar las URLs como HTTP(S) y mostrar el dominio derivado. Excluir credenciales, nombres locales y puertos no estándar. Para direcciones con parámetros o fragmentos, mostrar solo el dominio con un aviso de privacidad. Cada dirección distinta conserva su entrada, incluso si comparte dominio y ruta con otra. Limitar títulos, enlaces y cantidad de fuentes. El navegador abre los enlaces mediante el componente externo existente con `noreferrer`.
- El término de búsqueda, patrones, resultados opacos y errores libres quedan en la capa del proveedor. Un resultado sin fuentes admitidas tiene un estado distinto de una falla de herramienta.
- Mantener la proyección de búsqueda independiente de GUI-37 (artefactos válidos en el visor) y GUI-39 (descubrimiento de herramientas). La aplicación no inicia herramientas, no navega automáticamente y no añade un proxy ni cambia CSP.

## UI Mockups

Decision: no (project policy).

## Flujo de fuentes

```mermaid
flowchart LR
  A["App Server: resultado del turno"] --> B["Driver: correlación y URL validada"]
  B --> C["Tarjeta de herramienta del chat"]
  C -->|La persona abre el enlace| D["Pestaña del navegador"]
  A -->|MCP informa failed| E["Estado de falla de la herramienta"]
```
