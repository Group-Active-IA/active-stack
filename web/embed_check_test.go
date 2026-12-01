package web

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"testing"
)

// requireWebEnv activa la comprobación del frontend embebido. El workflow de
// release la exporta después de compilar web/, así el binario de prueba se
// compila con la salida real y se verifica lo que va a viajar en el release.
const requireWebEnv = "ACTIVE_STACK_REQUIRE_WEB"

var (
	scriptTag   = regexp.MustCompile(`(?is)<script\b([^>]*)>`)
	srcAttr     = regexp.MustCompile(`(?i)\bsrc\s*=`)
	externalRef = regexp.MustCompile(`(?i)\b(?:src|href)\s*=\s*["']?\s*(?:[a-z][a-z0-9+.-]*:)?//`)
)

// checkIndex rechaza un index.html con scripts en línea o con referencias a
// otro origen, que impedirían una política de contenido estricta o harían
// que la interfaz dependa de la red.
func checkIndex(html []byte) error {
	var errs []error
	for _, m := range scriptTag.FindAllSubmatch(html, -1) {
		if !srcAttr.Match(m[1]) {
			errs = append(errs, fmt.Errorf("script en línea: %s", m[0]))
		}
	}
	for _, m := range externalRef.FindAll(html, -1) {
		errs = append(errs, fmt.Errorf("referencia a otro origen: %s", m))
	}
	return errors.Join(errs...)
}

func TestFrontendEmbebido(t *testing.T) {
	if os.Getenv(requireWebEnv) != "1" {
		t.Skipf("se comprueba solo con %s=1, después de compilar web/", requireWebEnv)
	}
	fsys, ok := Assets()
	if !ok {
		t.Fatalf("el binario no lleva el frontend: falta dist/%s; compilá web/ antes (npm run build)", IndexFile)
	}
	html, err := fs.ReadFile(fsys, IndexFile)
	if err != nil {
		t.Fatalf("leer %s embebido: %v", IndexFile, err)
	}
	if err := checkIndex(html); err != nil {
		t.Fatalf("%s embebido no es válido:\n%v", IndexFile, err)
	}
}

func TestCheckIndex(t *testing.T) {
	casos := []struct {
		nombre string
		html   string
		valido bool
	}{
		{"salida de Vite", `<script type="module" crossorigin src="./assets/index-abc.js"></script><link rel="stylesheet" crossorigin href="./assets/index-abc.css">`, true},
		{"script en línea", `<script>alert(1)</script>`, false},
		{"script vacío sin src", `<script type="module"></script>`, false},
		{"script de una CDN", `<script src="https://cdn.example.com/x.js"></script>`, false},
		{"fuente remota", `<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter">`, false},
		{"origen relativo al protocolo", `<link rel="preconnect" href="//example.com">`, false},
		{"ruta absoluta del mismo origen", `<link rel="icon" href="/favicon.svg">`, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := checkIndex([]byte(c.html))
			if c.valido && err != nil {
				t.Fatalf("debía pasar: %v", err)
			}
			if !c.valido && err == nil {
				t.Fatal("debía fallar")
			}
		})
	}
}
