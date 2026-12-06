package session

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// withoutSessionID drops the conversation id that every Claude terminal now
// receives, so tests can keep asserting the rest of the command line.
func withoutSessionID(args []string) []string {
	if i := slices.Index(args, "--session-id"); i >= 0 && i+1 < len(args) {
		return slices.Concat(args[:i], args[i+2:])
	}
	return args
}

func TestClaudeTerminalGetsSessionIDAndResumesInPlace(t *testing.T) {
	store := NewContentStore(t.TempDir())
	project := strings.Repeat("a", 32)
	bin, _ := os.Executable()
	dir := t.TempDir()
	m := NewManager(registeredHistory{dir, project}, []Program{{ID: "claude", Name: "Claude", Bin: bin}}, store)
	t.Cleanup(m.Close)
	var launched [][]string
	m.startProcess = func(_ string, args []string, _ string, _, _ uint16) (process, error) {
		launched = append(launched, slices.Clone(args))
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	first, err := m.Start(project, "claude", "ODD")
	if err != nil {
		t.Fatal(err)
	}
	if !agentSessionPattern.MatchString(first.AgentSessionID) || !slices.Contains(launched[0], "--session-id") ||
		!slices.Contains(launched[0], first.AgentSessionID) {
		t.Fatalf("first launch args %v, session %+v", launched[0], first)
	}
	sessionPost(t, m, "/api/v1/sessions/resume", map[string]any{"projectId": project, "id": first.ID, "columns": 80, "rows": 24}, http.StatusConflict)
	sessionPost(t, m, "/api/v1/sessions/stop", map[string]any{"projectId": project, "id": first.ID}, http.StatusNoContent)
	sessionPost(t, m, "/api/v1/sessions/resume", map[string]any{"projectId": project, "id": first.ID, "columns": 80, "rows": 24}, http.StatusOK)
	if len(launched) != 2 || launched[1][0] != "--resume" || launched[1][1] != first.AgentSessionID {
		t.Fatalf("resume args: %v", launched)
	}
	list := m.List(project)
	var live []Session
	for _, s := range list {
		if !s.Archived || s.Running {
			live = append(live, s)
		}
	}
	if len(live) != 1 || live[0].ID == first.ID || live[0].Seq != first.Seq || live[0].AgentSessionID != first.AgentSessionID || !live[0].Running {
		t.Fatalf("resumed tab must replace the old one and keep its number: %+v", list)
	}
}

func TestResumeRefusesWhatIsNotAClaudeTerminalWithAnID(t *testing.T) {
	m, project := terminalLifecycleFixture(t, nil)
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	s, _ := m.Start(project, "fixture", "")
	sessionPost(t, m, "/api/v1/sessions/stop", map[string]any{"projectId": project, "id": s.ID}, http.StatusNoContent)
	sessionPost(t, m, "/api/v1/sessions/resume", map[string]any{"projectId": project, "id": s.ID}, http.StatusBadRequest)
	sessionPost(t, m, "/api/v1/sessions/resume", map[string]any{"projectId": project, "id": strings.Repeat("e", 32)}, http.StatusNotFound)
}

func TestResumeDirectoryOnlyAcceptsProjectOrOwnedWorktree(t *testing.T) {
	m, project := terminalLifecycleFixture(t, nil)
	other := t.TempDir()
	if _, err := m.resumeDirectory(project, Session{ID: strings.Repeat("b", 32), Directory: other}); err == nil {
		t.Fatal("a folder outside the project must be refused")
	}
	if _, err := m.resumeDirectory(project, Session{ID: strings.Repeat("b", 32), Directory: other, Isolated: true}); err == nil {
		t.Fatal("an isolated record pointing outside the managed worktrees must be refused")
	}
}

func TestOpenClaudeTerminalChangesModelAndEffortByRelaunchingTheSameConversation(t *testing.T) {
	store := NewContentStore(t.TempDir())
	project := strings.Repeat("a", 32)
	bin, _ := os.Executable()
	m := NewManager(registeredHistory{t.TempDir(), project}, []Program{{ID: "claude", Name: "Claude", Bin: bin}}, store)
	t.Cleanup(m.Close)
	var launched [][]string
	m.startProcess = func(_ string, args []string, _ string, _, _ uint16) (process, error) {
		launched = append(launched, slices.Clone(args))
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	saved := false
	m.hasConversation = func(string) bool { return saved }
	first, err := m.start(project, "claude", "ODD", nil, DirectoryCurrent, false, Size{}, nil, "", false,
		func(o *startOptions) { o.effort = "low" })
	if err != nil || first.Effort != "low" || !slices.Contains(launched[0], "--effort") {
		t.Fatalf("start = %+v, %v, args %v", first, err, launched)
	}
	// A refusal must leave the open tab alone.
	sessionPost(t, m, "/api/v1/sessions/resume", map[string]any{"projectId": project, "id": first.ID, "effort": "enorme"}, http.StatusBadRequest)
	if live := m.get(first.ID); live == nil || !live.info.Running || len(launched) != 1 {
		t.Fatalf("a refused change closed the tab: launches %v", launched)
	}
	// Nothing written yet: Claude has no conversation to resume, so the tab stays.
	sessionPost(t, m, "/api/v1/sessions/resume", map[string]any{"projectId": project, "id": first.ID, "model": "sonnet"}, http.StatusConflict)
	if live := m.get(first.ID); live == nil || !live.info.Running || len(launched) != 1 {
		t.Fatalf("a conversation without history closed the tab: launches %v", launched)
	}
	saved = true
	sessionPost(t, m, "/api/v1/sessions/resume", map[string]any{"projectId": project, "id": first.ID, "model": "sonnet", "effort": "max", "columns": 80, "rows": 24}, http.StatusOK)
	got := launched[len(launched)-1]
	if len(launched) != 2 || got[0] != "--resume" || got[1] != first.AgentSessionID ||
		!slices.Contains(got, "sonnet") || !slices.Contains(got, "max") {
		t.Fatalf("relaunch args: %v", launched)
	}
	var running []Session
	for _, s := range m.List(project) {
		if s.Running {
			running = append(running, s)
		}
	}
	if len(running) != 1 || running[0].Model != "sonnet" || running[0].Effort != "max" || running[0].Seq != first.Seq {
		t.Fatalf("tabs after the change: %+v", running)
	}
}

func TestIsolatedTerminalCanBeResumedTwiceInARow(t *testing.T) {
	m, project := terminalLifecycleFixture(t, nil)
	base, err := m.workspacePolicy.storage()
	if err != nil {
		t.Fatal(err)
	}
	first := Session{ID: strings.Repeat("b", 32), Isolated: true, Directory: filepath.Join(base, strings.Repeat("b", 32))}
	if err := os.MkdirAll(first.Directory, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(first.Directory) })
	// First relaunch: new session id, same worktree.
	second := Session{ID: strings.Repeat("c", 32), Isolated: true, Directory: first.Directory, WorktreeID: first.ID}
	for _, record := range []Session{first, second} {
		if dir, err := m.resumeDirectory(project, record); err != nil || dir != first.Directory {
			t.Fatalf("%+v: dir %q, err %v", record, dir, err)
		}
	}
	// A record may not borrow the worktree of another session.
	if _, err := m.resumeDirectory(project, Session{ID: strings.Repeat("d", 32), Isolated: true, Directory: first.Directory}); err == nil {
		t.Fatal("a session without that worktree identity must be refused")
	}
}
