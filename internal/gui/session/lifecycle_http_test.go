package session

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sessionPost(t *testing.T, m *Manager, path string, payload map[string]any, status int) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	m.ServeTerminals(response, httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(body))))
	if response.Code != status {
		t.Fatalf("POST %s with %s = %d %s, want %d", path, body, response.Code, response.Body, status)
	}
	return response
}

func terminalLifecycleFixture(t *testing.T, store *ContentStore) (*Manager, string) {
	t.Helper()
	project := strings.Repeat("a", 32)
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(registeredHistory{t.TempDir(), project}, []Program{{ID: "fixture", Bin: bin}}, store)
	t.Cleanup(m.Close)
	return m, project
}

func TestSessionStartPassesInitialDimensionsToPTY(t *testing.T) {
	m, project := terminalLifecycleFixture(t, nil)
	var launched [][2]uint16
	m.startProcess = func(_ string, _ []string, _ string, columns, rows uint16) (process, error) {
		launched = append(launched, [2]uint16{columns, rows})
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	payload := map[string]any{"projectId": project, "agent": "fixture", "mode": "ODD", "allowShared": true}
	payload["columns"], payload["rows"] = 57, 22
	sessionPost(t, m, "/api/v1/sessions", payload, http.StatusOK)
	payload["columns"], payload["rows"] = 401, 12
	sessionPost(t, m, "/api/v1/sessions", payload, http.StatusBadRequest)
	delete(payload, "columns")
	sessionPost(t, m, "/api/v1/sessions", payload, http.StatusBadRequest)
	delete(payload, "rows")
	sessionPost(t, m, "/api/v1/sessions", payload, http.StatusOK)
	if len(launched) != 2 || launched[0] != [2]uint16{57, 22} || launched[1] != [2]uint16{100, 28} {
		t.Fatalf("initial PTY sizes: %v", launched)
	}
}

func TestCloseForgetsLiveAndArchivedSessions(t *testing.T) {
	store := NewContentStore(t.TempDir())
	m, project := terminalLifecycleFixture(t, store)
	proc := &workspaceProcess{closed: make(chan struct{})}
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) { return proc, nil }
	live, err := m.Start(project, "fixture", "ODD")
	if err != nil {
		t.Fatal(err)
	}
	archived := Session{ID: strings.Repeat("b", 32), ProjectID: project}
	other := Session{ID: archived.ID, ProjectID: strings.Repeat("c", 32)}
	if err := store.Record(archived); err != nil {
		t.Fatal(err)
	}
	if err := store.Record(other); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEnabled(project, true); err != nil {
		t.Fatal(err)
	}
	sessionPost(t, m, "/api/v1/sessions/close", map[string]any{"projectId": other.ProjectID, "id": live.ID}, http.StatusNotFound)
	select {
	case <-proc.closed:
		t.Fatal("request with another project closed the live session")
	default:
	}
	for _, id := range []string{live.ID, archived.ID} {
		if err := store.Append(project, id, []byte("captured")); err != nil {
			t.Fatal(err)
		}
		sessionPost(t, m, "/api/v1/sessions/close", map[string]any{"projectId": project, "id": id}, http.StatusNoContent)
		for _, ext := range []string{".json", ".tty"} {
			fullPath := filepath.Join(store.home, ".active-stack", "gui", "session-history", project, id+ext)
			if _, err := os.Lstat(fullPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("forgotten session artifact %s still accessible: %v", id+ext, err)
			}
		}
	}
	select {
	case <-proc.closed:
	default:
		t.Fatal("live terminal still running after close returned")
	}
	if len(m.List(project)) != 0 || len(store.List(other.ProjectID)) != 1 || !store.Enabled(project) {
		t.Fatal("close must remove only the requested sessions and preserve capture settings")
	}
	if _, err := m.outputForProject(project, archived.ID, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("forgotten output: %v", err)
	}
}

func TestStopKeepsSessionListedAndForgetRemovesIt(t *testing.T) {
	m, project := terminalLifecycleFixture(t, nil)
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	first, err := m.Start(project, "fixture", "ODD")
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.StartIn(project, "fixture", "ODD", DirectoryCurrent, true)
	if err != nil {
		t.Fatal(err)
	}
	if first.Seq != 1 || second.Seq != 2 || first.StartedAt == 0 {
		t.Fatalf("seq/startedAt = %d/%d/%d", first.Seq, second.Seq, first.StartedAt)
	}
	sessionPost(t, m, "/api/v1/sessions/stop", map[string]any{"projectId": project, "id": first.ID}, http.StatusNoContent)
	list := m.List(project)
	if len(list) != 2 || list[0].ID != first.ID || list[0].Running {
		t.Fatalf("stop must keep the session listed as stopped, in order: %+v", list)
	}
	sessionPost(t, m, "/api/v1/sessions/forget", map[string]any{"projectId": project, "id": first.ID}, http.StatusNoContent)
	if list := m.List(project); len(list) != 1 || list[0].ID != second.ID || list[0].Seq != 2 {
		t.Fatalf("forget must remove only that session: %+v", list)
	}
}

func TestSeqContinuesAfterRecordsFromEarlierRuns(t *testing.T) {
	store := NewContentStore(t.TempDir())
	m, project := terminalLifecycleFixture(t, store)
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	old := Session{ID: strings.Repeat("a", 32), ProjectID: project, StartedAt: 1, Seq: 4}
	if err := store.Record(old); err != nil {
		t.Fatal(err)
	}
	// A record written before startedAt/seq existed must still load.
	legacy := Session{ID: strings.Repeat("d", 32), ProjectID: project}
	if err := store.Record(legacy); err != nil {
		t.Fatal(err)
	}
	fresh, err := m.Start(project, "fixture", "ODD")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Seq != 5 {
		t.Fatalf("seq = %d, want 5", fresh.Seq)
	}
	list := m.List(project)
	if len(list) != 3 || list[len(list)-1].ID != fresh.ID || !list[0].Archived || list[0].Running {
		t.Fatalf("unexpected list: %+v", list)
	}
}
