package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type liveSession struct {
	*approvalFixture
	changes []drivers.ModelSelection
}

func (s *liveSession) Configure(_ context.Context, selection drivers.ModelSelection) error {
	s.changes = append(s.changes, selection)
	return nil
}

type liveConfigDriver struct {
	codexCatalogFixture
	session *liveSession
}

func (d *liveConfigDriver) StartWithSelection(_ context.Context, _ drivers.SessionSpec, selection drivers.ModelSelection) (drivers.Session, error) {
	d.selections = append(d.selections, selection)
	d.session = &liveSession{approvalFixture: &approvalFixture{events: make(chan drivers.Event)}}
	return d.session, nil
}

func TestChatConfigChangesModelOnlyWithAValidPairAndAnOpenChat(t *testing.T) {
	d := &liveConfigDriver{}
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	m.AddDriver(d)
	start := httptest.NewRecorder()
	m.ServeChat(start, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start",
		strings.NewReader(`{"projectId":"project","agent":"codex","directoryChoice":"current","model":"first","effort":"high"}`)))
	var started struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &started); err != nil || started.ID == "" {
		t.Fatalf("start = %d %s", start.Code, start.Body)
	}
	for _, tc := range []struct {
		body string
		want int
	}{
		{`"model":"second"`, http.StatusNoContent},
		{`"model":"first","effort":"high"`, http.StatusNoContent},
		{`"model":"second","effort":"high"`, http.StatusBadRequest},
		{`"model":"missing"`, http.StatusBadRequest},
		{`"effort":"high"`, http.StatusBadRequest},
		{`"model":"first","effort":"default"`, http.StatusBadRequest},
		{`"model":"default"`, http.StatusBadRequest},
		{``, http.StatusBadRequest},
	} {
		reply := httptest.NewRecorder()
		body := `{"projectId":"project","id":"` + started.ID + `"`
		if tc.body != "" {
			body += "," + tc.body
		}
		m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/config", strings.NewReader(body+"}")))
		if reply.Code != tc.want {
			t.Fatalf("%s: reply = %d %s", tc.body, reply.Code, reply.Body)
		}
	}
	if len(d.session.changes) != 2 || d.session.changes[0] != (drivers.ModelSelection{Model: "second"}) {
		t.Fatalf("changes = %v", d.session.changes)
	}
	gone := httptest.NewRecorder()
	m.ServeChat(gone, httptest.NewRequest(http.MethodPost, "/api/v1/chat/config",
		strings.NewReader(`{"projectId":"project","id":"desconocido","model":"first"}`)))
	if gone.Code != http.StatusNotFound {
		t.Fatalf("unknown chat = %d", gone.Code)
	}
}

func TestChatConfigIsRefusedWhenTheDriverCannotKeepTheHistory(t *testing.T) {
	f := &codexCatalogFixture{}
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	m.AddDriver(f)
	start := httptest.NewRecorder()
	m.ServeChat(start, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start",
		strings.NewReader(`{"projectId":"project","agent":"codex","directoryChoice":"current"}`)))
	var started struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(start.Body.Bytes(), &started)
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/config",
		strings.NewReader(`{"projectId":"project","id":"`+started.ID+`","model":"first"}`)))
	if reply.Code != http.StatusConflict || len(f.selections) != 1 {
		t.Fatalf("reply = %d %s", reply.Code, reply.Body)
	}
}

func TestOnlyClaudeCanGoBackToTheDefault(t *testing.T) {
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	for _, selection := range []drivers.ModelSelection{{Effort: drivers.DefaultChoice}, {Model: drivers.DefaultChoice}} {
		if err := m.validateChatModel(context.Background(), "claude", selection); err != nil {
			t.Errorf("claude %+v: %v", selection, err)
		}
	}
	if err := m.validateChatModel(context.Background(), "claude", drivers.ModelSelection{Effort: "turbo"}); err == nil {
		t.Error("an unknown effort was accepted")
	}
}
