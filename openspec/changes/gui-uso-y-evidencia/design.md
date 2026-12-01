## Medición y cálculo

Guardar en memoria el último reporte de cada una de hasta 128 sesiones del proceso. Para Codex, los contadores de hilo son acumulados. Otros drivers pueden proporcionar sólo el último reporte. No se persiste contenido, correo, ID del proveedor ni credenciales. La autenticación corresponde a la CLI oficial.

Codex consulta `account/rateLimits/read` sólo cuando el usuario lo pide. Se proyecta porcentaje restante, duración y reset de las ventanas presentes. Claude y OpenCode no ofrecen un origen de cupo en esta entrega. Los datos omitidos se muestran como No disponible.

El costo es un equivalente de API para suscripción. El modelo exacto `gpt-6.2-sol` usa tarifa Standard de contexto corto consultada el 2026-12-01. Exige entrada, salida y lectura de caché completos, con escritura de caché cero y hasta 272 000 entradas en el hilo. El agregado acota todos los pedidos al umbral de contexto corto. Si no puede comprobarse el desglose, se conserva No disponible. La fuente identifica los valores de 2, 0,10 y 10 USD por millón para entrada, lectura de caché y salida. [Fuente oficial del modelo](https://developers.openai.com/api/docs/models/gpt-6.2-sol).

## Evidencia

La persona selecciona un proyecto registrado y aporta el borrador medido con rama, intervalos, tarifas y uso en formato Active Delivery. Se verifica que el PR de GitHub corresponda al remoto origin del proyecto, esté fusionado, coincida con la rama y aparezca en la ascendencia de la rama remota actual mediante la comparación de GitHub. No se cambian las referencias Git del proyecto. Los datos de merge del borrador se reemplazan por la fuente verificada. El servidor ejecuta el `usage.py` embebido con su dependencia `team.py`, en Python aislado y en una carpeta temporal privada. La vista previa muestra el resumen validado y sólo entonces habilita la descarga explícita. La cobertura de los intervalos y de las mediciones sigue siendo responsabilidad de quien aporta el borrador.

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado](mockups/approved/index.html), SHA-256 `64fd024bf76913048ea97deb52dd948de73159ec84e889eac38d46f6626ea64d`
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, [comparación y capturas](mockups/README.md))
