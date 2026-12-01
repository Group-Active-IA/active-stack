package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/providers"
)

func TestProjectRoutesUseProtectedSessionAndKeepOpenedFolderIntact(t *testing.T) {
	home := t.TempDir()
	project := filepath.Join(home, "demo")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	s, _ := newTestServer(t)
	s.projects = providers.NewProjectRegistry(home)
	session := signIn(t, s)

	routes := []struct {
		method, path string
	}{
		{http.MethodGet, "/api/v1/projects"},
		{http.MethodGet, "/api/v1/projects/directories"},
		{http.MethodGet, "/api/v1/projects/inspect?path=demo"},
		{http.MethodPost, "/api/v1/projects"},
	}
	for _, route := range routes {
		req := request(s, route.method, route.path, "")
		req.AddCookie(session.Cookie)
		if result := serve(s, req); result.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s: expected unauthorized, got %d", route.method, route.path, result.Code)
		}
	}

	req := request(s, http.MethodPost, "/api/v1/projects", `{"action":"open","path":"demo"}`)
	session.authorize(req)
	if result := serve(s, req); result.Code != http.StatusCreated {
		t.Fatalf("open project: %d, %s", result.Code, result.Body.String())
	}
	files, err := os.ReadDir(project)
	if err != nil || len(files) != 0 {
		t.Fatalf("opened project contents: %v %v", files, err)
	}

	req = request(s, http.MethodGet, "/api/v1/projects", "")
	session.authorize(req)
	result := serve(s, req)
	var list []providers.Project
	if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &list) != nil ||
		len(list) != 1 || list[0].Name != "demo" {
		t.Fatalf("registered projects: %d, %s", result.Code, result.Body.String())
	}
}
