package web

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestAssetsFromSinFrontend(t *testing.T) {
	root := fstest.MapFS{"bundle/.gitkeep": &fstest.MapFile{}}

	fsys, ok := assetsFrom(root)
	if ok {
		t.Fatal("ok = true con un bundle con solo .gitkeep")
	}
	if fsys != nil {
		t.Fatal("devolvió un sistema de archivos sin frontend")
	}
}

func TestAssetsFromConFrontend(t *testing.T) {
	var contents bytes.Buffer
	writer := zip.NewWriter(&contents)
	for name, data := range map[string]string{
		"index.html":      "<!doctype html>",
		"assets/index.js": "console.log(1)",
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	root := fstest.MapFS{"bundle/frontend.zip": {Data: contents.Bytes()}}

	fsys, ok := assetsFrom(root)
	if !ok {
		t.Fatal("ok = false con un ZIP que tiene index.html")
	}
	got, err := fs.ReadFile(fsys, IndexFile)
	if err != nil {
		t.Fatalf("leer %s: %v", IndexFile, err)
	}
	if string(got) != "<!doctype html>" {
		t.Fatalf("contenido de %s = %q", IndexFile, got)
	}
	if _, err := fs.Stat(fsys, "assets/index.js"); err != nil {
		t.Fatalf("la ruta de recursos no es relativa al índice: %v", err)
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

func TestAssetsFromConBundleInvalido(t *testing.T) {
	root := fstest.MapFS{
		"bundle/frontend.zip": {Data: []byte("not a ZIP")},
	}
	if fsys, ok := assetsFrom(root); ok || fsys != nil {
		t.Fatal("un bundle inválido se trató como frontend disponible")
	}
}
