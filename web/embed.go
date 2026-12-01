// Package web entrega el frontend compilado de la interfaz visual, embebido
// en el binario con go:embed.
//
// La salida de Vite (web/dist) no se versiona: un clon limpio solo tiene
// dist/.gitkeep, que alcanza para que el paquete compile. En ese caso
// Assets informa que no hay frontend.
package web

import (
	"embed"
	"io/fs"
)

// El prefijo all: incluye archivos ocultos; sin él, un dist con solo
// .gitkeep no compilaría.
//
//go:embed all:dist
var embedded embed.FS

// IndexFile es el punto de entrada del frontend dentro de Assets.
const IndexFile = "index.html"

// Assets devuelve el frontend compilado como sistema de archivos de solo
// lectura, con dist como raíz. ok es false cuando el binario se compiló sin
// frontend; en ese caso fsys es nil y quien sirva la interfaz debe mostrar
// un aviso en vez de una página vacía.
func Assets() (fsys fs.FS, ok bool) {
	return assetsFrom(embedded)
}

func assetsFrom(root fs.FS) (fs.FS, bool) {
	sub, err := fs.Sub(root, "dist")
	if err != nil {
		return nil, false
	}
	if _, err := fs.Stat(sub, IndexFile); err != nil {
		return nil, false
	}
	return sub, true
}
