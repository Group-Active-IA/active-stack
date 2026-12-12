package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestTerminalUsesSavedModelOnlyForMatchingAgent(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	manager := NewManager(workspaceResolver{t.TempDir()}, []Program{{ID: "claude", Bin: bin}, {ID: "codex", Bin: bin}})
	t.Cleanup(manager.Close)
	t.Setenv("CLAUDE_CONFIG_DIR", "") // the saved Claude model goes to the temporary home, never the real settings
	prefs := preferences.New(t.TempDir(), []string{"claude", "codex"})
	if err := prefs.Save(preferences.Values{Agent: "claude", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	manager.ConfigurePreferences(prefs)
	captured := make(chan []string, 2)
	manager.startProcess = func(_ string, args []string, _ string, _, _ uint16) (process, error) {
		captured <- args
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	for _, test := range []struct {
		agent string
		args  []string
	}{{"claude", nil}, {"codex", nil}} { // Claude reads its default model from its own settings
		out, err := manager.Start("project", test.agent, "SDD")
		if err != nil {
			t.Fatal(err)
		}
		if args := <-captured; !slices.Equal(withoutSessionID(args), test.args) {
			t.Fatalf("args for %s = %v", test.agent, args)
		}
		if err := manager.Stop(out.ID); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSessionModelOptionsAndTerminalOverride(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(workspaceResolver{t.TempDir()}, []Program{{ID: "claude", Bin: bin}, {ID: "codex", Bin: bin}})
	t.Cleanup(m.Close)
	t.Setenv("CLAUDE_CONFIG_DIR", "") // the saved Claude model goes to the temporary home, never the real settings
	prefs := preferences.New(t.TempDir(), []string{"claude", "codex"})
	if err := prefs.Save(preferences.Values{Agent: "claude", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	m.ConfigurePreferences(prefs)
	var launchArgs []string
	m.startProcess = func(_ string, args []string, _ string, _, _ uint16) (process, error) {
		launchArgs = args
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	reply := httptest.NewRecorder()
	m.ServeTerminals(reply, httptest.NewRequest(http.MethodGet, "/api/v1/sessions?projectId=project", nil))
	var options struct {
		Models                     map[string][]string
		DefaultAgent, DefaultModel string
	}
	if err := json.Unmarshal(reply.Body.Bytes(), &options); reply.Code != http.StatusOK || err != nil ||
		options.DefaultAgent != "claude" || options.DefaultModel != "sonnet" ||
		!slices.Equal(options.Models["claude"], preferences.Models("claude")) || len(options.Models) != 1 {
		t.Fatalf("options: %d %s", reply.Code, reply.Body)
	}
	for _, tc := range []struct {
		agent, model string
		wantStatus   int
	}{
		{"claude", "--untrusted-option", http.StatusBadRequest},
		{"codex", "opus", http.StatusBadRequest},
		{"claude", "opus", http.StatusOK},
	} {
		reply := httptest.NewRecorder()
		body := `{"projectId":"project","agent":"` + tc.agent + `","model":"` + tc.model + `"}`
		m.ServeTerminals(reply, httptest.NewRequest(http.MethodPost, "/api/v1/sessions", strings.NewReader(body)))
		if reply.Code != tc.wantStatus {
			t.Fatalf("override %s %s: %d %s", tc.agent, tc.model, reply.Code, reply.Body)
		}
		if tc.wantStatus == http.StatusBadRequest && launchArgs != nil {
			t.Fatal("invalid model reached terminal launch")
		}
		if tc.wantStatus == http.StatusOK && (!strings.Contains(reply.Body.String(), `"model":"opus"`) ||
			!slices.Equal(withoutSessionID(launchArgs), []string{"--model", "opus"})) {
			t.Fatalf("terminal model %s args %v", reply.Body, launchArgs)
		}
	}
	if after, err := prefs.Load(); err != nil || after.Model != "sonnet" {
		t.Fatalf("per-session model changed preference: %+v, %v", after, err)
	}
}

type chatModelFixture func(context.Context, drivers.SessionSpec, string) (drivers.Session, error)

func (chatModelFixture) Agent() model.Agent                 { return model.AgentClaude }
func (chatModelFixture) Capabilities() drivers.Capabilities { return drivers.Capabilities{Chat: true} }
func (f chatModelFixture) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	return f(ctx, spec, "")
}
func (f chatModelFixture) StartWithModel(ctx context.Context, spec drivers.SessionSpec, model string) (drivers.Session, error) {
	return f(ctx, spec, model)
}

func TestChatExplicitModelUsesExistingCapability(t *testing.T) {
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	var launched []string
	m.AddDriver(chatModelFixture(func(_ context.Context, _ drivers.SessionSpec, model string) (drivers.Session, error) {
		launched = append(launched, model)
		return &approvalFixture{events: make(chan drivers.Event)}, nil
	}))
	for _, tc := range []struct {
		agent, model string
		wantStatus   int
	}{
		{"claude", "--untrusted-option", http.StatusBadRequest},
		{"codex", "opus", http.StatusBadRequest},
		{"claude", "opus", http.StatusOK},
	} {
		reply := httptest.NewRecorder()
		body := `{"projectId":"project","agent":"` + tc.agent + `","directoryChoice":"current","model":"` + tc.model + `"}`
		m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start", strings.NewReader(body)))
		if reply.Code != tc.wantStatus {
			t.Fatalf("override %s %s: %d %s", tc.agent, tc.model, reply.Code, reply.Body)
		}
	}
	if !slices.Equal(launched, []string{"opus"}) {
		t.Fatalf("chat model launches: %v", launched)
	}
}
