## Verificación

El endpoint autenticado proyecta IDs y resultados de los checks del motor para los arneses registrados en el recibo. No muestra errores ni fragmentos de configuración. El check de entrega de Claude que ejecuta un proceso se marca como omitido en esta lectura. Si falta el recibo se muestra el catálogo y se marca la configuración como no disponible. La pantalla publica el JSON versionado y el historial de respaldos accesible localmente.

## Actualización y reinicio

Buscar consulta la API oficial sin tocar la caché de arranque. Guarda la versión y un identificador de vista previa en memoria durante cinco minutos. Confirmar consume el identificador, excluye operaciones de máquina en curso en ese panel y aplica únicamente si sigue disponible la versión aprobada. Reutiliza el verificador SHA-256 y el respaldo del actualizador. Si se cancela la solicitud antes de sustituir el binario, se usa la cancelación del contexto.

Tras sustituir, el comando libera su listener antes de iniciar el ejecutable confirmado en el puerto previo con las opciones de idioma y apertura originales. Comprueba dos respuestas consecutivas de la página de acceso embebida y que el candidato no haya salido. Ante un fallo o timeout, termina y espera el proceso candidato cuando corresponde, restaura el binario anterior e intenta arrancarlo. El ejecutable activo vuelve a emitir una URL de acceso. No se conservan los factores de sesión tras reiniciar.

Una instancia del panel rechaza operaciones simultáneas con su propia actualización. La API de releases y las restricciones del directorio del ejecutable pueden impedir una actualización. La captura visual de confirmación puede usar una oferta simulada sin tocar un binario real; las pruebas de proceso separadas usan ejecutables descartables y cubren Windows en CI.

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado y capturas](mockups/approved/index.html), paquete `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, mockups/verify/)
