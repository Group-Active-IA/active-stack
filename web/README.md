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
