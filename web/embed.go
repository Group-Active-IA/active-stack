// Package web entrega el frontend compilado de la interfaz visual, embebido
// como ZIP de solo lectura en el ejecutable.
package web

import (
	"archive/zip"
	"bytes"
	"embed"
	"io"
	"io/fs"
	"regexp"
	"strings"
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
	if !hasReadableEntrypoint(frontend) {
		return nil, false
	}
	return frontend, true
}

const (
	maxIndexSize = 64 << 10
	maxEntrySize = 16 << 20
)

// These patterns match the quoted attributes of the generated Vite index.
var (
	scriptTag      = regexp.MustCompile(`(?is)<script\b([^>]*)>`)
	linkTag        = regexp.MustCompile(`(?i)<link[[:space:]][^>]*>`)
	sourceAttr     = regexp.MustCompile(`(?i)[[:space:]]src[[:space:]]*=[[:space:]]*["']([^"']+)["']`)
	hrefAttr       = regexp.MustCompile(`(?i)[[:space:]]href[[:space:]]*=[[:space:]]*["']([^"']+)["']`)
	stylesheetAttr = regexp.MustCompile(`(?i)[[:space:]]rel[[:space:]]*=[[:space:]]*["']stylesheet["']`)
)

func hasReadableEntrypoint(frontend fs.FS) bool {
	index, err := frontend.Open(IndexFile)
	if err != nil {
		return false
	}
	defer index.Close()
	html, err := io.ReadAll(io.LimitReader(index, maxIndexSize+1))
	if err != nil || len(html) > maxIndexSize {
		return false
	}
	foundScript := false
	for _, tag := range scriptTag.FindAll(html, -1) {
		src := sourceAttr.FindSubmatch(tag)
		if src == nil || !readableEntry(frontend, string(src[1]), ".js") {
			return false
		}
		foundScript = true
	}
	for _, tag := range linkTag.FindAll(html, -1) {
		if stylesheetAttr.Match(tag) {
			href := hrefAttr.FindSubmatch(tag)
			if href == nil || !readableEntry(frontend, string(href[1]), ".css") {
				return false
			}
		}
	}
	return foundScript
}

func readableEntry(frontend fs.FS, url, suffix string) bool {
	name := strings.TrimPrefix(url, "./")
	if !fs.ValidPath(name) || !strings.HasPrefix(name, "assets/") || !strings.HasSuffix(name, suffix) {
		return false
	}
	file, err := frontend.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > maxEntrySize {
		return false
	}
	// Read through EOF to validate the ZIP entry, including its checksum.
	size, err := io.Copy(io.Discard, io.LimitReader(file, maxEntrySize+1))
	return err == nil && size == info.Size()
}
