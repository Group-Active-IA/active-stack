package session

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

const openCodeSession = "ses_d887461edffeFZZ5hD7TxI21JM"

type openCodeFixture struct {
	m        *Manager
	project  string
	dir      string
	launched [][]string
	dirs     []string
	replies  map[string]string
}

func newOpenCodeFixture(t *testing.T) *openCodeFixture {
	t.Helper()
	bin, _ := os.Executable()
	f := &openCodeFixture{project: strings.Repeat("a", 32), dir: t.TempDir()}
	f.replies = map[string]string{
		"models":            "opencode/big-pickle\nanthropic/claude-x\nnot a model\n",
		"agent list":        "build (primary)\n  [\n  ]\nexplore (subagent)\nplan (primary)\ntitle (primary)\nroto (primary)\n",
		"debug agent build": `{"name":"build"}`,
		"debug agent plan":  `{"name":"plan"}`,
		"debug agent title": `{"name":"title","hidden":true}`,
		"session list":      "[]",
	}
	f.m = NewManager(registeredHistory{f.dir, f.project}, []Program{{ID: "opencode", Name: "OpenCode", Bin: bin}}, NewContentStore(t.TempDir()))
	t.Cleanup(f.m.Close)
	f.m.startProcess = func(_ string, args []string, dir string, _, _ uint16) (process, error) {
		f.launched, f.dirs = append(f.launched, slices.Clone(args)), append(f.dirs, dir)
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	f.m.openCodeRun = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		key := strings.Join(args, " ")
		if strings.HasPrefix(key, "session list") {
			key = "session list"
		}
		reply, ok := f.replies[key]
		if !ok {
			return nil, errors.New("unknown command")
		}
		return []byte(reply), nil
	}
	f.m.openCodeConversation = func(context.Context, string) (string, error) { return openCodeSession, nil }
	preferences.ReportModels("opencode", nil, nil)
	t.Cleanup(func() { preferences.ReportModels("opencode", nil, nil) })
	return f
}

func (f *openCodeFixture) get(t *testing.T, url string, out any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	f.m.ServeTerminals(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code == http.StatusOK && out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	return rec.Code
}

func (f *openCodeFixture) start(t *testing.T, extra map[string]any, status int) {
	t.Helper()
	body := map[string]any{"projectId": f.project, "agent": "opencode", "mode": "ODD"}
	for k, v := range extra {
		body[k] = v
	}
	sessionPost(t, f.m, "/api/v1/sessions", body, status)
}

func TestOpenCodeCatalogListsModelsAndVisiblePrimaryAgents(t *testing.T) {
	f := newOpenCodeFixture(t)
	var got struct {
		Models []string `json:"models"`
		Agents []string `json:"agents"`
	}
	if code := f.get(t, "/api/v1/sessions/catalog?projectId="+f.project+"&agent=opencode", &got); code != http.StatusOK {
		t.Fatal(code)
	}
	// title is hidden and roto cannot be inspected: neither is offered.
	if !slices.Equal(got.Agents, []string{"build", "plan"}) ||
		!slices.Equal(got.Models, []string{"opencode/big-pickle", "anthropic/claude-x"}) {
		t.Fatalf("catalog = %+v", got)
	}
	if !slices.Equal(preferences.Models("opencode"), got.Models) {
		t.Fatalf("models not reported: %v", preferences.Models("opencode"))
	}
}

func TestOpenCodeTerminalUsesTheChoiceAndACreatedConversation(t *testing.T) {
	f := newOpenCodeFixture(t)
	f.get(t, "/api/v1/sessions/catalog?projectId="+f.project+"&agent=opencode", nil)

	f.start(t, map[string]any{"profile": "otro"}, http.StatusBadRequest)
	f.start(t, map[string]any{"model": "otro/modelo"}, http.StatusBadRequest)
	if len(f.launched) != 0 {
		t.Fatalf("a refused choice launched %v", f.launched)
	}

	f.start(t, map[string]any{"profile": "plan", "model": "opencode/big-pickle"}, http.StatusOK)
	want := []string{"--model", "opencode/big-pickle", "--agent", "plan", "--session", openCodeSession}
	if !slices.Equal(f.launched[0], want) {
		t.Fatalf("args = %v, want %v", f.launched[0], want)
	}
	first := f.m.List(f.project)[0]
	if first.AgentSessionID != openCodeSession || first.Profile != "plan" {
		t.Fatalf("session = %+v", first)
	}

	sessionPost(t, f.m, "/api/v1/sessions/stop", map[string]any{"projectId": f.project, "id": first.ID}, http.StatusNoContent)
	sessionPost(t, f.m, "/api/v1/sessions/resume", map[string]any{"projectId": f.project, "id": first.ID, "columns": 80, "rows": 24}, http.StatusOK)
	want = []string{"--session", openCodeSession, "--model", "opencode/big-pickle", "--agent", "plan"}
	if !slices.Equal(f.launched[1], want) {
		t.Fatalf("resume args = %v, want %v", f.launched[1], want)
	}
}

func TestOpenCodeTerminalOpensWithoutIdentityWhenCreationFails(t *testing.T) {
	f := newOpenCodeFixture(t)
	f.m.openCodeConversation = func(context.Context, string) (string, error) { return "", errors.New("no acp") }
	f.start(t, nil, http.StatusOK)
	first := f.m.List(f.project)[0]
	if first.AgentSessionID != "" || slices.Contains(f.launched[0], "--session") {
		t.Fatalf("args %v, session %+v", f.launched[0], first)
	}
	sessionPost(t, f.m, "/api/v1/sessions/stop", map[string]any{"projectId": f.project, "id": first.ID}, http.StatusNoContent)
	sessionPost(t, f.m, "/api/v1/sessions/resume", map[string]any{"projectId": f.project, "id": first.ID}, http.StatusBadRequest)
}

func TestOpenCodeConversationsStayInsideTheProject(t *testing.T) {
	f := newOpenCodeFixture(t)
	sub := filepath.Join(f.dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	rows, _ := json.Marshal([]map[string]any{
		{"id": openCodeSession, "title": "mía", "directory": sub, "updated": 2},
		{"id": "ses_fueraaaaaaaaaaaaaaaaaaaaaa", "title": "ajena", "directory": outside, "updated": 3},
		{"id": "../x", "title": "rota", "directory": f.dir, "updated": 4},
	})
	f.replies["session list"] = string(rows)
	var got struct {
		Conversations []OpenCodeConversation `json:"conversations"`
		Truncated     bool                   `json:"truncated"`
	}
	if code := f.get(t, "/api/v1/sessions/conversations?projectId="+f.project+"&agent=opencode", &got); code != http.StatusOK {
		t.Fatal(code)
	}
	if len(got.Conversations) != 1 || got.Conversations[0].ID != openCodeSession || got.Truncated {
		t.Fatalf("conversations = %+v", got)
	}

	f.start(t, map[string]any{"conversation": "ses_fueraaaaaaaaaaaaaaaaaaaaaa"}, http.StatusNotFound)
	f.start(t, map[string]any{"conversation": openCodeSession, "directoryChoice": "isolated"}, http.StatusBadRequest)
	f.start(t, map[string]any{"conversation": openCodeSession}, http.StatusOK)
	if !slices.Equal(f.launched[0], []string{"--session", openCodeSession}) || !sameDirectory(f.dirs[0], sub) {
		t.Fatalf("args %v in %s", f.launched[0], f.dirs[0])
	}
	// The panel did not create it, so it does not offer to resume it by itself.
	if got := f.m.List(f.project)[0].AgentSessionID; got != "" {
		t.Fatalf("AgentSessionID = %q", got)
	}
}

func TestOpenCodeConversationsWarnWhenTheListIsCut(t *testing.T) {
	f := newOpenCodeFixture(t)
	rows := make([]map[string]any, openCodeListLimit)
	for i := range rows {
		rows[i] = map[string]any{"id": openCodeSession, "title": "t", "directory": f.dir}
	}
	raw, _ := json.Marshal(rows)
	f.replies["session list"] = string(raw)
	var got struct {
		Truncated bool `json:"truncated"`
	}
	f.get(t, "/api/v1/sessions/conversations?projectId="+f.project+"&agent=opencode", &got)
	if !got.Truncated {
		t.Fatal("a list that reached the limit must say so")
	}
}
