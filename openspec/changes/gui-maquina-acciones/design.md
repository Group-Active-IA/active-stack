## Sesión local

M2: el intercambio conserva HTTP 204 y devuelve, además de la cookie HttpOnly, un valor aleatorio independiente por la cabecera `X-Active-Stack-Session`. La página de acceso retira el código del fragmento y guarda solo la segunda credencial en `sessionStorage`. El cliente de la API restringe su uso a rutas API del propio origen y deshabilita redirecciones. La carga del frontend conserva la cookie. La API, salvo el intercambio inicial, requiere ambos factores. El HTML y los assets no entregan ninguno de ellos.

M3: el servidor conserva el código gastado en memoria. Un nuevo intento con ese código revoca ambos factores; el terminal informa tanto el primer canje como la revocación con textos sin secretos. La revocación impide nuevas operaciones. Si ya había una escritura aceptada, el motor la termina o revierte.

Evidencia compartible: commit `c9d6dfa5bda77b9bdc1ea6d42d78bc0ae5ffdb52`, pruebas M2 de ambas credenciales e informe M3 en pruebas del servidor y la CLI. GUI-12 reutiliza el middleware y `fetchAPI`.

## Operaciones

El proveedor de máquina incluye los respaldos manuales y previos a restaurar del motor de GUI-09. Cada vista previa queda en memoria durante cinco minutos, muestra pasos y destinos conocidos y emite un ID aleatorio de un solo uso. La confirmación consume el plan guardado. Cancelar y expirar nunca invocan el motor. Se admite una sola operación en curso por servidor.

El motor prepara respaldos antes de escribir la configuración. GUI-10 incluye la ruta del recibo de instalación en el conjunto de destinos y guarda ese recibo con el mismo escritor de la TUI en el último paso. El modo GUI administra configuraciones y no intenta sustituir el ejecutable que está sirviendo la sesión. Los gestores externos conservan sus comportamientos y pueden producir efectos fuera de los destinos locales conocidos. Se muestran los límites del plan en el diálogo.

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado y capturas](mockups/approved/index.html), paquete `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, mockups/verify/)
