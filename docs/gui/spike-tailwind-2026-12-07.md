# Spike Tailwind v4 (F0)

Resultado: **funciona** con Vite 8.3.8 y vitest 5.1.0.

- Paquetes: `tailwindcss` y `@tailwindcss/vite` 4.3.5 (peer: vite hasta ^8).
- Plugin agregado en `web/vite.config.ts`; entrada `web/src/styles/tailwind.css` (solo tema y utilidades, **sin preflight**, para no pisar los estilos actuales).
- Los colores salen de `design-system/tokens.css` con `@theme inline`. Verificado en la salida de `vite build`: `bg-fondo`, `text-acento` y `p-4` generan CSS con `var(--as-…)`.
- `vitest run`: 245 pruebas pasan, incluida la que prohíbe colores y medidas sueltas.
- No verificado: capturas visuales ni rendimiento del build en CI. Las utilidades todavía no se usan en ninguna pantalla.
- Si más adelante molesta, se retira quitando el plugin y `tailwind.css`; los CSS Modules existentes no dependen de él.
