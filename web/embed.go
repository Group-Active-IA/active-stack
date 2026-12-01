// Package web entrega el frontend compilado de la interfaz visual, embebido
// como ZIP de solo lectura en el ejecutable.
package web

import (
	"archive/zip"
	"bytes"
	"embed"
	"io/fs"
)

// Un clon limpio solo tiene bundle/.gitkeep y sigue compilando sin Node.
//
//go:embed all:bundle
var embedded embed.FS

// IndexFile es el punto de entrada del frontend dentro de Assets.
const IndexFile = "index.html"

// Assets devuelve los archivos originales desde el ZIP embebido. ok es false
// cuando el ejecutable no contiene un frontend utilizable.
func Assets() (fsys fs.FS, ok bool) {
	return assetsFrom(embedded)
}

func assetsFrom(root fs.FS) (fs.FS, bool) {
	contents, err := fs.ReadFile(root, "bundle/frontend.zip")
	if err != nil {
		return nil, false
	}
	frontend, err := zip.NewReader(bytes.NewReader(contents), int64(len(contents)))
	if err != nil {
		return nil, false
	}
	if _, err := fs.Stat(frontend, IndexFile); err != nil {
		return nil, false
	}
	return frontend, true
}
