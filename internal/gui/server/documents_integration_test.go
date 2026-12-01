package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/providers"
)

func TestDocumentRoutesRequireProjectAndBothSessionFactors(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "README.md"), []byte("# Documentation"), 0o600); err != nil {
		t.Fatal(err)
	}
	registry := providers.NewProjectRegistry(home)
	entry, err := registry.Add(context.Background(), providers.ProjectRequest{Action: "open", Path: project})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := newTestServer(t)
	s.projects = registry
	session := signIn(t, s)
	base := "/api/v1/projects/" + entry.ID + "/documents"

	req := request(s, http.MethodGet, base, "")
	req.AddCookie(session.Cookie)
	if result := serve(s, req); result.Code != http.StatusUnauthorized {
		t.Fatalf("requires both session factors: got %d", result.Code)
	}
	req = request(s, http.MethodGet, base+"?path=README.md", "")
	session.authorize(req)
	result := serve(s, req)
	var doc providers.ProjectDocument
	if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &doc) != nil || doc.Markdown != "# Documentation" {
		t.Fatalf("valid document reply: %d, %s", result.Code, result.Body.String())
	}

	req = request(s, http.MethodGet, "/api/v1/projects/00000000000000000000000000000000/documents", "")
	session.authorize(req)
	if result := serve(s, req); result.Code != http.StatusNotFound {
		t.Fatalf("unregistered folder request: expected not found, got %d", result.Code)
	}
}
