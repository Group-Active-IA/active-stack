## Por qué

La GUI avisa cuando Codex usa la búsqueda web. El App Server también puede informar fuentes que conviene mostrar junto a esa actividad para que la persona elija cuáles abrir.

## Qué cambia

- Mostrar enlaces y dominios que el App Server informa como fuentes de una búsqueda o como página consultada. Cuando el host omite las fuentes, mostrar ese estado.
- Distinguir las fallas reportadas por herramientas MCP de las decisiones de aprobación que el chat ya presenta.
- Registrar las capacidades observadas de búsqueda y anotaciones. La navegación integrada, Playwright MCP y las capturas se evalúan según el entorno y alcance aprobado.

## Capabilities

### Modified Capabilities

- `gui-codex-driver`: materializar resultados seguros de búsqueda del App Server dentro de la conversación.

## Impacto

Driver Go de Codex, búfer de chat, tarjeta de herramientas y enlaces externos de la GUI.

## Seguimiento después de la PR #182

El visor puede anotar un PNG que un turno ya entregó y dejar una copia en el borrador. El piloto de apertura y captura embebidas requiere una decisión separada sobre acceso de red.
