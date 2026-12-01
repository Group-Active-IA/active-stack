package server

import (
	"io/fs"
	"net/http"
	"strings"
)

func (s *Server) serveCatalog(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(s.catalogJSON)
}

func (s *Server) serveFrontend(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/app/")
	if name == "" {
		name = "index.html"
	}
	if !fs.ValidPath(name) || (name != "index.html" && !strings.HasPrefix(name, "assets/")) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	data, err := fs.ReadFile(s.frontend, name)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", frontendContentType(name))
	_, _ = w.Write(data)
}

func frontendContentType(name string) string {
	ext := name[strings.LastIndexByte(name, '.')+1:]
	switch ext {
	case "html":
		return "text/html; charset=utf-8"
	case "js":
		return "text/javascript; charset=utf-8"
	case "css":
		return "text/css; charset=utf-8"
	case "svg":
		return "image/svg+xml"
	case "png":
		return "image/png"
	case "woff2":
		return "font/woff2"
	default:
		return "application/octet-stream"
	}
}
