# web/: frontend de la interfaz visual

Aplicación React, TypeScript y Vite que el binario `active-stack` lleva embebida con `go:embed`. Quien instala Active Stack no necesita Node: el frontend se compila en el workflow de release.

## Requisitos

- Node 26 (LTS), fijado en `.nvmrc`, y npm.
- Las versiones de las dependencias están fijadas en `package-lock.json`. Instalalas siempre con `npm ci`.

## Comandos

Desde `web/`:

| Comando | Qué hace |
|---|---|
| `npm ci` | Instala las dependencias exactas del lockfile |
| `npm run dev` | Servidor de desarrollo de Vite, con recarga en caliente |
| `npm run typecheck` | Revisa los tipos sin generar archivos |
| `npm test` | Corre las pruebas con Vitest |
| `npm run build` | Compila el frontend en `dist/` |

Desde la raíz del repositorio:

| Comando | Qué hace |
|---|---|
| `go test ./web/...` | Prueba el paquete Go del embebido; no necesita Node |
| `ACTIVE_STACK_REQUIRE_WEB=1 go test ./web/...` | Después de `npm run build`, comprueba que el frontend quedó embebido, sin scripts en línea ni referencias a otro origen |

## Estructura de `src/`

| Carpeta | Qué contiene |
|---|---|
| `shell/` | La distribución (barra lateral, menú, selector de idioma), la navegación y la tabla de rutas. |
| `ui/` | Componentes base: botón, insignia, pestañas, aviso, estado vacío y de carga, e íconos. |
| `i18n/` | Diccionarios `es.ts` y `en.ts` y el contexto de idioma. |
| `styles/` | `global.css` (importa los tokens), `fuentes.css` (fuentes empaquetadas) y la comprobación de estilos. |

Las carpetas `generic/`, `screens/`, `harnesses/` y `agents/` las crean fichas posteriores (GUI-05 en adelante).

## Reglas de estilo

- Colores, fuentes, espaciados, radios, sombras y movimiento salen solo de `design-system/tokens.css` (variables `--as-*`). Un componente no define esos valores.
- `npm test` incluye una comprobación que recorre todos los `.css` de `src/` y falla si encuentra un color, una fuente o una medida suelta (se permiten `0`, `1px` y las variables). El único lugar con nombres de fuente literales es `styles/fuentes.css`.
- Para cambiar un valor de diseño se edita `design-system/tokens.css` y se sube su `Revision:`; no se toca el componente.

## Cómo agregar una ruta

1. En `src/i18n/es.ts` agregá la clave del título, por ejemplo `"ruta.reportes": "Reportes"`, y en `src/i18n/en.ts` la misma clave en inglés. Si falta una, `npm run typecheck` y `npm test` fallan.
2. En `src/shell/rutas.ts` agregá una línea a `RUTAS`: `{ ruta: "reportes", texto: "ruta.reportes", grupo: "proyecto", icono: "lista" }`. Si no debe tener entrada en la barra lateral, usá `grupo: null`.
3. Listo: la ruta aparece en la navegación, con su ícono, y muestra la pantalla provisoria. Para darle una pantalla propia, una ficha posterior reemplaza el marcador de esa línea.
4. Sumá la ruta a la lista de `RUTAS_DEL_SPEC` en `src/shell/shell.test.tsx` si el spec la incluye.

## Cómo agregar un texto

1. Agregá la clave en `src/i18n/es.ts` y la traducción en `src/i18n/en.ts`.
2. Usala con `const { t } = useIdioma(); t("tu.clave")`. Las claves están tipadas: un error de tipeo no compila.
3. No guardes el idioma elegido en el navegador (`localStorage` y similares): la interfaz no guarda nada ahí.

## Fuentes e íconos

Inter y JetBrains Mono salen de los paquetes `@fontsource-variable/*` (solo el subconjunto latino) y quedan dentro de `dist/assets`. Los íconos son componentes SVG en `ui/Icono.tsx`. No se usa ninguna CDN ni recurso remoto. Los íconos actuales son provisorios; los definitivos se exportan de Figma `(TBD)`.

## Uso desde Go

```go
import "github.com/Group-Active-IA/active-stack/web"

fsys, ok := web.Assets()
if !ok {
	// El binario se compiló sin frontend: mostrá un aviso en vez de una página vacía.
}
// fsys tiene dist como raíz: index.html y assets/.
```

## Binario sin frontend

`dist/` no se versiona; solo `dist/.gitkeep`, que mantiene la carpeta para que `go:embed` compile en un clon limpio. Vite vacía `dist/` al compilar y vuelve a escribir el marcador, así que Git no ve cambios.

Si compilás el binario sin haber corrido antes `npm run build`, el binario funciona pero no lleva la interfaz, y `web.Assets()` devuelve `ok = false`.

`build.sh`, `build.bat` e `installer/windows/build.ps1` no compilan el frontend. Para un binario local con interfaz, corré primero en `web/`:

```sh
npm ci
npm run build
```

El workflow de release (`.github/workflows/release.yml`) ya lo hace antes de construir el instalador y los binarios.
