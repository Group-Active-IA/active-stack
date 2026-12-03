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
		{http.MethodGet, "/api/v1/projects/dashboard"},
		{http.MethodGet, "/api/v1/projects/directories"},
		{http.MethodGet, "/api/v1/projects/inspect?path=demo"},
		{http.MethodPost, "/api/v1/projects"},
		{http.MethodPost, "/api/v1/projects/inspect"},
		{http.MethodPost, "/api/v1/projects/native-directory"},
		{http.MethodPost, "/api/v1/projects/native-directory/revoke"},
	}
	requestWithForeignOrigin := request(s, http.MethodPost, "/api/v1/projects/native-directory", `{"action":"open"}`)
	session.authorize(requestWithForeignOrigin)
	requestWithForeignOrigin.Header.Set("Origin", "http://127.0.0.1:1234")
	if result := serve(s, requestWithForeignOrigin); result.Code != http.StatusForbidden {
		t.Fatalf("foreign origin reached native picker: %d %s", result.Code, result.Body)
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
	req = request(s, http.MethodGet, "/api/v1/projects/dashboard", "")
	session.authorize(req)
	result = serve(s, req)
	var dashboard providers.ProjectDashboard
	if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &dashboard) != nil ||
		len(dashboard.Projects) != 1 || dashboard.Projects[0].ID != list[0].ID {
		t.Fatalf("project dashboard: %d, %s", result.Code, result.Body.String())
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

func TestRegisteredProjectRouteValidatesFolderAndAuthorization(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, "demo")
	if err := os.Mkdir(folder, 0o700); err != nil {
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

	path := "/api/v1/projects/" + project.ID
	withoutFactor := request(s, http.MethodGet, path, "")
	withoutFactor.AddCookie(session.Cookie)
	if w := serve(s, withoutFactor); w.Code != http.StatusUnauthorized {
		t.Fatalf("project without second factor: %d", w.Code)
	}
	read := func(path string) *httptest.ResponseRecorder {
		req := request(s, http.MethodGet, path, "")
		session.authorize(req)
		return serve(s, req)
	}
	resolved := read(path)
	var actual providers.Project
	if resolved.Code != http.StatusOK || json.Unmarshal(resolved.Body.Bytes(), &actual) != nil || actual != project {
		t.Fatalf("project lookup: %d, %s", resolved.Code, resolved.Body.String())
	}
	for path, expected := range map[string]int{
		"/api/v1/projects/demo":                             http.StatusBadRequest,
		"/api/v1/projects/00000000000000000000000000000000": http.StatusNotFound,
	} {
		if w := read(path); w.Code != expected {
			t.Errorf("%s: got %d, want %d", path, w.Code, expected)
		}
	}

	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	if w := read(path); w.Code != http.StatusNotFound {
		t.Fatalf("removed folder: got %d, want 404", w.Code)
	}
}
