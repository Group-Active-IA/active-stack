# Propuesta de revisión 6 (BORRADOR, sin aprobar)

Estado: `Approval: pending`. Usa solo los tokens de la revisión 4. No es la pantalla real.
Se abre con un servidor local de la carpeta `design-system/` (`python -m http.server`) en `propuesta-rev6/index.html`. Parámetros: `#chat`, `#detallado`, `#fundacion`, `#desarrollo`, `#politica`, sumando `+oscuro` y `&tab=revision`.

Qué cubre, y por qué (ver `docs/gui/auditoria-guia-y-maquetas-2026-12-07.md`):
1. **Chat Calmo**: encabezado de dos filas con «Trabajando» y «Necesita tu atención».
2. **Chat Detallado**: modelo, contexto, tokens y costo; inspector de seis secciones (Cambios, Todo, Agentes, Jobs, Revisión, Sesión).
3. **Fundación en chat**: plan aprobado, pregunta del agente en pantalla, estados (reutilizada, diferida, bloqueada, pregunta pendiente, fuera del plan) y fases obligatorias que no se omiten.
4. **Fundación completada y desarrollo**: ODD o SDD por trabajo, recomendación, traspaso, «Promover a SDD» y pasos de OPSX con estado real.
5. **Política visual**: las cuatro opciones y el estado de aprobación de cada maqueta.

Capturas: `*.png` de esta carpeta (claro, oscuro y móvil).
No verificado: teclado, lector de pantalla y contraste con las herramientas del repo.
