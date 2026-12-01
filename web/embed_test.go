package web

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestAssetsFromSinFrontend(t *testing.T) {
	root := fstest.MapFS{"dist/.gitkeep": &fstest.MapFile{}}

	fsys, ok := assetsFrom(root)
	if ok {
		t.Fatal("ok = true con un dist que solo tiene .gitkeep")
	}
	if fsys != nil {
		t.Fatal("devolvió un sistema de archivos sin frontend")
	}
}

func TestAssetsFromConFrontend(t *testing.T) {
	root := fstest.MapFS{
		"dist/.gitkeep":        &fstest.MapFile{},
		"dist/index.html":      &fstest.MapFile{Data: []byte("<!doctype html>")},
		"dist/assets/index.js": &fstest.MapFile{Data: []byte("console.log(1)")},
	}

	fsys, ok := assetsFrom(root)
	if !ok {
		t.Fatal("ok = false con un dist que tiene index.html")
	}
	got, err := fs.ReadFile(fsys, IndexFile)
	if err != nil {
		t.Fatalf("leer %s: %v", IndexFile, err)
	}
	if string(got) != "<!doctype html>" {
		t.Fatalf("contenido de %s = %q", IndexFile, got)
	}
	if _, err := fs.Stat(fsys, "assets/index.js"); err != nil {
		t.Fatalf("la raíz no es dist: %v", err)
	}
}

func TestAssetsCompilaEnUnClonLimpio(t *testing.T) {
	// Con o sin frontend compilado, Assets no debe fallar ni devolver un
	// sistema de archivos cuando informa que no hay frontend.
	fsys, ok := Assets()
	if !ok && fsys != nil {
		t.Fatal("ok = false pero devolvió un sistema de archivos")
	}
	if ok {
		if _, err := fs.Stat(fsys, IndexFile); err != nil {
			t.Fatalf("ok = true sin %s: %v", IndexFile, err)
		}
	}
}
