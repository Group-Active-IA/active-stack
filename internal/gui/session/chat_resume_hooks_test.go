package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

const savedConversation = "0b8a2c1e-6f3d-4a5b-9c7e-123456789abc"

type claudeSpecDriver struct {
	mu     sync.Mutex
	specs  []drivers.SessionSpec
	events chan drivers.Event
}

func (*claudeSpecDriver) Agent() model.Agent { return model.AgentClaude }
func (*claudeSpecDriver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Resume: true}
}
func (d *claudeSpecDriver) Start(_ context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	d.mu.Lock()
	d.specs = append(d.specs, spec)
	d.mu.Unlock()
	return &claudeSpecSession{events: d.events}, nil
}
func (d *claudeSpecDriver) last() drivers.SessionSpec {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.specs[len(d.specs)-1]
}

type claudeSpecSession struct {
	events chan drivers.Event
	once   sync.Once
}

func (s *claudeSpecSession) Events() <-chan drivers.Event                { return s.events }
func (s *claudeSpecSession) Send(context.Context, drivers.Message) error { return nil }
func (s *claudeSpecSession) Decide(context.Context, string, drivers.Decision) error {
	return nil
}
func (s *claudeSpecSession) Interrupt(context.Context) error { return nil }
func (s *claudeSpecSession) Close() error {
	s.once.Do(func() { close(s.events) })
	return nil
}

type resumeFixture struct {
	m     *Manager
	d     *claudeSpecDriver
	home  string
	proj  string
	store *preferences.Store
}

func newResumeFixture(t *testing.T) resumeFixture {
	t.Helper()
	home, proj := t.TempDir(), t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "") // never the real Claude settings
	exe, _ := os.Executable()
	m := NewManager(chatStartProjects{"p": proj}, []Program{{ID: "claude", Name: "Claude", Bin: exe}})
	t.Cleanup(m.Close)
	store := preferences.New(home, []string{"claude"})
	m.ConfigurePreferences(store)
	d := &claudeSpecDriver{events: make(chan drivers.Event, 4)}
	m.AddDriver(d)
	return resumeFixture{m: m, d: d, home: home, proj: proj, store: store}
}

func (f resumeFixture) start(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	input := `{"projectId":"p","agent":"claude","directoryChoice":"current"` + body + `}`
	f.m.ServeChat(w, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start", strings.NewReader(input)))
	return w
}

func TestFirstChatInAProjectNeedsHooksConfirmation(t *testing.T) {
	f := newResumeFixture(t)
	w := f.start(t, "")
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "confirm_hooks") || len(f.d.specs) != 0 {
		t.Fatalf("code=%d body=%s specs=%d", w.Code, w.Body.String(), len(f.d.specs))
	}
	w = f.start(t, `,"confirmHooks":true`)
	if w.Code != http.StatusOK || !f.d.last().Hooks {
		t.Fatalf("code=%d body=%s spec=%+v", w.Code, w.Body.String(), f.d.last())
	}
	if got, _ := f.store.ProjectChat("p"); !got.HooksConfirmed || !got.HooksEnabled() {
		t.Fatalf("stored = %+v", got)
	}
}

func TestHooksSwitchOffNeedsNoConfirmationAndIsRemembered(t *testing.T) {
	f := newResumeFixture(t)
	if w := f.start(t, `,"hooks":false`); w.Code != http.StatusOK || f.d.last().Hooks {
		t.Fatalf("code=%d spec=%+v", w.Code, f.d.last())
	}
	if got, _ := f.store.ProjectChat("p"); got.HooksEnabled() {
		t.Fatalf("stored = %+v", got)
	}
}

func TestConfirmedProjectStartsWithHooksByDefault(t *testing.T) {
	f := newResumeFixture(t)
	_ = f.store.SaveProjectChat("p", preferences.ProjectChat{HooksConfirmed: true})
	if w := f.start(t, ""); w.Code != http.StatusOK || !f.d.last().Hooks || f.d.last().Persist {
		t.Fatalf("code=%d spec=%+v", w.Code, f.d.last())
	}
}

func TestPersistIsOptIn(t *testing.T) {
	f := newResumeFixture(t)
	_ = f.store.SaveProjectChat("p", preferences.ProjectChat{HooksConfirmed: true})
	if w := f.start(t, `,"persist":true`); w.Code != http.StatusOK || !f.d.last().Persist || f.d.last().SessionID != "" {
		t.Fatalf("code=%d spec=%+v", w.Code, f.d.last())
	}
}

func saveTranscript(t *testing.T, f resumeFixture, id string) {
	t.Helper()
	dir := filepath.Join(f.home, ".claude", "projects", claudeProjectSlug(f.proj))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(`{"type":"user"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestResumeNeedsASavedConversationOfThisProject(t *testing.T) {
	f := newResumeFixture(t)
	_ = f.store.SaveProjectChat("p", preferences.ProjectChat{HooksConfirmed: true})
	if w := f.start(t, `,"resumeId":"`+savedConversation+`"`); w.Code == http.StatusOK || len(f.d.specs) != 0 {
		t.Fatalf("unknown conversation accepted: %d", w.Code)
	}
	if w := f.start(t, `,"resumeId":"../../x"`); w.Code == http.StatusOK || len(f.d.specs) != 0 {
		t.Fatalf("malformed id accepted: %d", w.Code)
	}
	saveTranscript(t, f, savedConversation)
	w := f.start(t, `,"resumeId":"`+savedConversation+`"`)
	if w.Code != http.StatusOK || f.d.last().SessionID != savedConversation || !f.d.last().Persist {
		t.Fatalf("code=%d body=%s spec=%+v", w.Code, w.Body.String(), f.d.last())
	}
}

func TestChatExposesTheAgentSessionID(t *testing.T) {
	f := newResumeFixture(t)
	_ = f.store.SaveProjectChat("p", preferences.ProjectChat{HooksConfirmed: true})
	f.d.events <- drivers.Event{Type: "session.commands", AgentSessionID: savedConversation}
	f.d.events <- drivers.Event{Type: "session.commands", AgentSessionID: "not-an-id"}
	w := f.start(t, `,"persist":true`)
	if w.Code != http.StatusOK {
		t.Fatalf("code=%d", w.Code)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		f.m.mu.Lock()
		var c *chat
		for _, item := range f.m.chats {
			c = item
		}
		f.m.mu.Unlock()
		out, _ := c.output(0)
		if out.AgentSessionID == savedConversation && out.Persisted && out.Hooks {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("output = %+v", out)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestChatWithoutPreferencesKeepsHooksOff(t *testing.T) {
	proj := t.TempDir()
	exe, _ := os.Executable()
	m := NewManager(chatStartProjects{"p": proj}, []Program{{ID: "claude", Name: "Claude", Bin: exe}})
	t.Cleanup(m.Close)
	d := &claudeSpecDriver{events: make(chan drivers.Event, 4)}
	m.AddDriver(d)
	w := httptest.NewRecorder()
	m.ServeChat(w, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start", strings.NewReader(`{"projectId":"p","agent":"claude","directoryChoice":"current"}`)))
	if w.Code != http.StatusOK || d.last().Hooks {
		t.Fatalf("code=%d spec=%+v", w.Code, d.last())
	}
}

func TestProjectChatSettingsAreReadable(t *testing.T) {
	f := newResumeFixture(t)
	read := func() string {
		w := httptest.NewRecorder()
		f.m.ServeChat(w, httptest.NewRequest(http.MethodGet, "/api/v1/chat/project?projectId=p", nil))
		return w.Body.String()
	}
	if got := read(); !strings.Contains(got, `"hooks":true`) || !strings.Contains(got, `"hooksConfirmed":false`) {
		t.Fatalf("default = %s", got)
	}
	off := false
	_ = f.store.SaveProjectChat("p", preferences.ProjectChat{Hooks: &off, HooksConfirmed: true})
	if got := read(); !strings.Contains(got, `"hooks":false`) || !strings.Contains(got, `"hooksConfirmed":true`) {
		t.Fatalf("saved = %s", got)
	}
}
