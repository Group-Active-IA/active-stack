package server

import (
	_ "embed"
	"html"
	"net/http"
	"strings"
)

// The access page is plain text on purpose: the web application replaces it.

//go:embed assets/access.html
var pageTemplate string

//go:embed assets/access.js
var script []byte

// PageText holds the texts of the access page in the chosen language.
type PageText struct {
	Lang       string
	Title      string
	Connecting string
	Connected  string
	Failed     string
}

func renderPage(t PageText, frontend bool) []byte {
	var appAvailable string
	if frontend {
		appAvailable = "true"
	}
	return []byte(strings.NewReplacer(
		"{{app}}", appAvailable,
		"{{lang}}", html.EscapeString(t.Lang),
		"{{title}}", html.EscapeString(t.Title),
		"{{connecting}}", html.EscapeString(t.Connecting),
		"{{connected}}", html.EscapeString(t.Connected),
		"{{failed}}", html.EscapeString(t.Failed),
	).Replace(pageTemplate))
}

func (s *Server) servePage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(s.page)
}

func serveScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write(script)
}

// favicon is the current mark from design-system/assets/logo.svg.
//
//go:embed assets/favicon.svg
var favicon []byte

func serveFavicon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write(favicon)
}
