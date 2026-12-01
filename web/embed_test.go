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
	const index = `<!doctype html><script type="module" crossorigin src="./assets/index.js"></script><link rel="stylesheet" href="./assets/index.css">`
	root := bundleFixture(t, map[string]string{
		IndexFile: index, "assets/index.js": "console.log(1)", "assets/index.css": "body{}",
	})

	fsys, ok := assetsFrom(root)
	if !ok {
		t.Fatal("ok = false con un ZIP que tiene index.html")
	}
	got, err := fs.ReadFile(fsys, IndexFile)
	if err != nil {
		t.Fatalf("leer %s: %v", IndexFile, err)
	}
	if string(got) != index {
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

func bundleFixture(t *testing.T, files map[string]string) fstest.MapFS {
	t.Helper()
	var contents bytes.Buffer
	writer := zip.NewWriter(&contents)
	for name, data := range files {
		entry, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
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
	return fstest.MapFS{"bundle/frontend.zip": {Data: contents.Bytes()}}
}

func TestAssetsFromRejectsUnreadableEntrypoint(t *testing.T) {
	const index = `<script type="module" src="./assets/index.js"></script>`
	tests := map[string]map[string]string{
		"html alone":                {IndexFile: "<!doctype html>"},
		"missing referenced script": {IndexFile: index, "assets/other.js": "console.log(1)"},
		"empty script":              {IndexFile: index, "assets/index.js": ""},
		"missing stylesheet":        {IndexFile: index + `<link href="./assets/index.css" rel="stylesheet">`, "assets/index.js": "console.log(1)"},
	}
	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			if fsys, ok := assetsFrom(bundleFixture(t, files)); ok || fsys != nil {
				t.Fatal("invalid entrypoint accepted")
			}
		})
	}
}

func TestAssetsFromRejectsCorruptScript(t *testing.T) {
	const payload = "fixture-script-payload"
	root := bundleFixture(t, map[string]string{
		IndexFile:         `<script type="module" src="./assets/index.js"></script>`,
		"assets/index.js": payload,
	})
	archive := root["bundle/frontend.zip"]
	corrupt := bytes.Replace(archive.Data, []byte(payload), []byte("fixture-script-payloae"), 1)
	if bytes.Equal(corrupt, archive.Data) {
		t.Fatal("fixture did not corrupt the ZIP entry")
	}
	archive.Data = corrupt
	if fsys, ok := assetsFrom(root); ok || fsys != nil {
		t.Fatal("accepted script with invalid checksum")
	}
}
