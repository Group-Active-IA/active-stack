package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestProjectSummaryRequiresBothFactorsAndRegisteredIdentity(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "demo"), 0o700); err != nil {
		t.Fatal(err)
	}
	s, _ := newTestServer(t)
	s.projects = providers.NewProjectRegistry(home)
	session := signIn(t, s)
	create := request(s, http.MethodPost, "/api/v1/projects", `{"action":"open","path":"demo"}`)
	session.authorize(create)
	created := serve(s, create)
	var project providers.Project
	if created.Code != http.StatusCreated || json.Unmarshal(created.Body.Bytes(), &project) != nil {
		t.Fatalf("registration: %d %s", created.Code, created.Body.String())
	}
	path := "/api/v1/projects/summary?id=" + project.ID
	withoutFactor := request(s, http.MethodGet, path, "")
	withoutFactor.AddCookie(session.Cookie)
	if result := serve(s, withoutFactor); result.Code != http.StatusUnauthorized {
		t.Fatalf("summary without second factor: %d", result.Code)
	}
	read := func(path string) *httptest.ResponseRecorder {
		req := request(s, http.MethodGet, path, "")
		session.authorize(req)
		return serve(s, req)
	}
	if result := read("/api/v1/projects/summary?id=demo"); result.Code != http.StatusBadRequest {
		t.Fatalf("summary accepted a raw path: %d", result.Code)
	}
	result := read(path)
	var summary providers.ProjectSummary
	if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &summary) != nil || summary.Name != "demo" {
		t.Fatalf("summary: %d %s", result.Code, result.Body.String())
	}
}
