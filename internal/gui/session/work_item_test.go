package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestTerminalWorkItemAndLegacyModes(t *testing.T) {
	const item = `{"id":"R-01","title":"Preparar entrega","mode":"ODD"}`
	project := strings.Repeat("a", 32)
	for _, tc := range []struct{ name, suffix, wantItem, wantMode string }{
		{name: "generic"},
		{name: "legacy", suffix: `,"mode":"SDD"`, wantMode: `"SDD"`},
		{name: "delivery", suffix: `,"workItem":` + item, wantItem: item},
		{name: "undecided", suffix: `,"workItem":{"id":"R-02","title":"Revisar"}`,
			wantItem: `{"id":"R-02","title":"Revisar"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			store := NewContentStore(t.TempDir())
			m := NewManager(workspaceResolver{t.TempDir()}, []Program{{ID: "fixture", Name: "Fixture", Bin: exe}}, store)
			t.Cleanup(m.Close)
			m.startProcess = func(_ string, args []string, _ string, _, _ uint16) (process, error) {
				if len(args) != 0 {
					t.Errorf("unexpected process arguments: %v", args)
				}
				return &workspaceProcess{closed: make(chan struct{})}, nil
			}
			body := `{"projectId":"` + project + `","agent":"fixture"` + tc.suffix + `}`
			reply := httptest.NewRecorder()
			m.ServeTerminals(reply, httptest.NewRequest(http.MethodPost, "/api/v1/sessions", strings.NewReader(body)))
			var payload map[string]json.RawMessage
			if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &payload) != nil {
				t.Fatalf("start: %d %s", reply.Code, reply.Body)
			}
			if got := string(payload["mode"]); got != tc.wantMode {
				t.Fatalf("mode: got %q, want %q", got, tc.wantMode)
			}
			if got := string(payload["workItem"]); got != tc.wantItem {
				t.Fatalf("work item: got %q, want %q", got, tc.wantItem)
			}
			archived := store.List(project)
			if len(archived) != 1 || !archived[0].Archived {
				t.Fatalf("archived sessions: %+v", archived)
			}
			data, err := json.Marshal(archived[0])
			clear(payload)
			if err != nil || json.Unmarshal(data, &payload) != nil || string(payload["workItem"]) != tc.wantItem || string(payload["mode"]) != tc.wantMode {
				t.Fatalf("archived metadata: %s, %v", data, err)
			}
		})
	}
}

func TestChatWorkItemAndBranch(t *testing.T) {
	policy, repo := worktreeFixture(t)
	m := NewManager(workspaceResolver{repo}, nil)
	m.workspacePolicy = policy
	t.Cleanup(m.Close)
	m.AddDriver(chatStartDriver(func(context.Context, drivers.SessionSpec) (drivers.Session, error) {
		return &approvalFixture{events: make(chan drivers.Event)}, nil
	}))
	const item = `{"id":"R-01","title":"Preparar entrega","mode":"SDD"}`
	for _, choice := range []string{"current", "isolated"} {
		t.Run(choice, func(t *testing.T) {
			reply := httptest.NewRecorder()
			body := `{"projectId":"project","agent":"opencode","directoryChoice":"` + choice + `","workItem":` + item + `}`
			m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start", strings.NewReader(body)))
			var payload struct {
				Session struct {
					Directory, Branch string
					WorkItem          json.RawMessage
				}
			}
			if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &payload) != nil {
				t.Fatalf("start: %d %s", reply.Code, reply.Body)
			}
			metadata := payload.Session
			branch := strings.TrimSpace(runFixtureGit(t, metadata.Directory, "symbolic-ref", "--short", "HEAD"))
			if metadata.Branch != branch || string(metadata.WorkItem) != item {
				t.Fatalf("metadata: %+v, work item %s", metadata, metadata.WorkItem)
			}
		})
	}
}

func TestInvalidWorkItemRejectedBeforeSessionStart(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(workspaceResolver{t.TempDir()}, []Program{{ID: "opencode", Bin: exe}})
	t.Cleanup(m.Close)
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		t.Error("invalid work item reached terminal launch")
		return nil, ErrInvalid
	}
	m.AddDriver(chatStartDriver(func(context.Context, drivers.SessionSpec) (drivers.Session, error) {
		t.Error("invalid work item reached chat launch")
		return nil, ErrInvalid
	}))
	for _, route := range []string{"/api/v1/sessions", "/api/v1/chat/start"} {
		t.Run(route, func(t *testing.T) {
			for _, item := range []string{`{}`, `{"title":"Sin ficha"}`, `{"id":"R-01","title":"Válida","mode":"foundation"}`} {
				body := `{"projectId":"project","agent":"opencode","directoryChoice":"current","workItem":` + item + `}`
				reply := httptest.NewRecorder()
				request := httptest.NewRequest(http.MethodPost, route, strings.NewReader(body))
				if route == "/api/v1/sessions" {
					m.ServeTerminals(reply, request)
				} else {
					m.ServeChat(reply, request)
				}
				if reply.Code != http.StatusBadRequest {
					t.Fatalf("accepted invalid work item %s: %d %s", item, reply.Code, reply.Body)
				}
			}
		})
	}
}
