package app

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// forbiddenImports devuelve el subconjunto de deps que importa (o es) un
// paquete prohibido para internal/app, según la regla de dependencia de un
// solo sentido de design.md (D1): cmd/active-stack, cmd/active-stack/headless,
// internal/tui e internal/gui, y cualquiera de sus subpaquetes.
//
// La comparación es por segmento de ruta completo: "internal/tui" y
// "internal/tui/algo" coinciden, pero "internal/tuiextra" NO, porque no hay un
// separador "/" (ni fin de cadena) justo después del prefijo.
func forbiddenImports(deps []string) []string {
	var found []string
	for _, dep := range deps {
		for _, prefix := range forbiddenImportPrefixes {
			if dep == prefix || strings.HasPrefix(dep, prefix+"/") {
				found = append(found, dep)
				break
			}
		}
	}
	return found
}

var forbiddenImportPrefixes = []string{
	"cmd/active-stack",
	"cmd/active-stack/headless",
	"internal/tui",
	"internal/gui",
}

// TestForbiddenImports_DetectsFakeList demuestra, sobre una lista FALSA (sin
// tocar el paquete real), que forbiddenImports encuentra cada import
// prohibido por segmento completo y que internal/tuiextra, que solo comparte
// el prefijo de texto con internal/tui sin ser un segmento de ruta propio, no
// se marca.
func TestForbiddenImports_DetectsFakeList(t *testing.T) {
	deps := []string{
		"internal/model",
		"internal/install",
		"cmd/active-stack",
		"cmd/active-stack/headless",
		"cmd/active-stack/headless/sub",
		"internal/tui",
		"internal/tui/uninstall_screen",
		"internal/gui",
		"internal/gui/server",
		"internal/tuiextra",
		"fmt",
	}

	got := forbiddenImports(deps)

	want := []string{
		"cmd/active-stack",
		"cmd/active-stack/headless",
		"cmd/active-stack/headless/sub",
		"internal/tui",
		"internal/tui/uninstall_screen",
		"internal/gui",
		"internal/gui/server",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("forbiddenImports(%v) = %v, want %v", deps, got, want)
	}
}

// TestForbiddenImports_EmptyOnCleanFakeList demuestra que una lista falsa sin
// imports prohibidos (incluido internal/tuiextra, el caso trampa de prefijo de
// texto) no produce ningún resultado.
func TestForbiddenImports_EmptyOnCleanFakeList(t *testing.T) {
	deps := []string{
		"internal/model",
		"internal/install",
		"internal/uninstall",
		"internal/backup",
		"internal/pipeline",
		"internal/system",
		"internal/verify",
		"internal/i18n",
		"internal/tuiextra",
		"fmt",
		"context",
	}

	got := forbiddenImports(deps)

	if len(got) != 0 {
		t.Fatalf("forbiddenImports(%v) = %v, want empty", deps, got)
	}
}

// TestAppPackageHasNoForbiddenImports es la prueba real (D1): corre
// `go list -deps -f '{{.ImportPath}}' .` (sin -test, así que ignora a
// propósito los imports de las pruebas de app) sobre el paquete
// internal/app y falla si aparece un import prohibido. Si no encuentra el
// binario de go en el PATH, se salta con un mensaje claro en vez de fallar.
func TestAppPackageHasNoForbiddenImports(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skipf("binario `go` no encontrado en PATH: no se puede correr `go list -deps` sobre internal/app (%v)", err)
	}

	cmd := exec.Command(goBin, "list", "-deps", "-f", "{{.ImportPath}}", ".")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps -f '{{.ImportPath}}' . : %v\nsalida:\n%s", err, out)
	}

	deps := strings.Split(strings.TrimRight(string(out), "\n"), "\n")

	got := forbiddenImports(deps)
	if len(got) != 0 {
		t.Fatalf("internal/app importa paquetes prohibidos (regla de dependencia de un solo sentido, design.md D1): %v", got)
	}
}
