package session

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type workspaceResolver struct{ directory string }

func (r workspaceResolver) OpenProject(string) (*os.Root, error) { return os.OpenRoot(r.directory) }

type workspaceProcess struct {
	closed chan struct{}
	once   sync.Once
}

func (p *workspaceProcess) Read([]byte) (int, error)       { <-p.closed; return 0, io.EOF }
func (p *workspaceProcess) Write(data []byte) (int, error) { return len(data), nil }
func (p *workspaceProcess) Close() error                   { p.once.Do(func() { close(p.closed) }); return nil }
func (p *workspaceProcess) Wait() error                    { <-p.closed; return nil }
func (p *workspaceProcess) Resize(uint16, uint16) error    { return nil }

func TestSessionWorkspaceRequiresAcknowledgedSharingAndKeepsDirtyIsolation(t *testing.T) {
	policy, repo := worktreeFixture(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(workspaceResolver{repo}, []Program{{ID: "fixture", Name: "Fixture", Bin: exe}})
	m.workspacePolicy = policy
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	t.Cleanup(m.Close)

	if _, err := m.Start("project", "fixture", "SDD"); err != nil {
		t.Fatal(err)
	}
	workspace := m.describeWorkspace(repo)
	if workspace.Shared != 1 {
		t.Fatalf("shared count = %d", workspace.Shared)
	}
	rr := httptest.NewRecorder()
	m.ServeTerminals(rr, httptest.NewRequest(http.MethodPost, "/api/v1/sessions",
		strings.NewReader(`{"projectId":"project","agent":"fixture","mode":"ODD","directoryChoice":"current"}`)))
	var rejection map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &rejection); err != nil || rr.Code != http.StatusConflict || rejection["code"] != "shared_directory" {
		t.Fatalf("shared HTTP response %d %s", rr.Code, rr.Body)
	}
	if _, err := m.StartIn("project", "fixture", "ODD", DirectoryCurrent, true); err != nil {
		t.Fatalf("acknowledged sharing: %v", err)
	}
	if shared := m.describeWorkspace(repo).Shared; shared != 2 {
		t.Fatalf("shared count = %d, want 2", shared)
	}
	if _, err := m.Start("project", "fixture", "ODD"); !errors.Is(err, ErrSharedDirectory) {
		t.Fatalf("third session unexpectedly started: %v", err)
	}
	isolated, err := m.StartIn("project", "fixture", "ODD", DirectoryIsolated, false)
	if err != nil || !isolated.Isolated || sameDirectory(isolated.Directory, repo) || isolated.Branch == workspace.Branch {
		t.Fatalf("isolated session: %+v, %v", isolated, err)
	}
	dirty := filepath.Join(isolated.Directory, "pending.txt")
	if err := os.WriteFile(dirty, []byte("local change"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.Stop(isolated.ID); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(dirty); err != nil || string(data) != "local change" {
		t.Fatalf("session shutdown lost local work: %v", err)
	}
}

func TestWorktreeAndBranchPersistAfterTerminalStops(t *testing.T) {
	for _, test := range []struct{ name, file, flag string }{
		{name: "clean"},
		{name: "edited", file: "checked.txt"},
		{name: "untracked", file: "new.txt"},
		{name: "ignored", file: "ignored.txt"},
		{name: "assume unchanged", file: "checked.txt", flag: "--assume-unchanged"},
		{name: "skip worktree", file: "checked.txt", flag: "--skip-worktree"},
	} {
		t.Run(test.name, func(t *testing.T) {
			policy, repo := worktreeFixture(t)
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			m := NewManager(workspaceResolver{repo}, []Program{{ID: "fixture", Bin: exe}})
			m.workspacePolicy = policy
			m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
				return &workspaceProcess{closed: make(chan struct{})}, nil
			}
			t.Cleanup(m.Close)
			if err := os.WriteFile(filepath.Join(repo, ".git", "info", "exclude"), []byte("ignored.txt\n"), 0600); err != nil {
				t.Fatal(err)
			}
			s, err := m.StartIn("project", "fixture", "SDD", DirectoryIsolated, false)
			if err != nil {
				t.Fatal(err)
			}
			if test.flag != "" {
				runFixtureGit(t, s.Directory, "update-index", test.flag, "--", test.file)
			}
			file := filepath.Join(s.Directory, test.file)
			if test.file != "" {
				if err := os.WriteFile(file, []byte("preserve"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := m.Stop(s.ID); err != nil {
				t.Fatal(err)
			}
			if branch := strings.TrimSpace(runFixtureGit(t, s.Directory, "branch", "--show-current")); branch != s.Branch {
				t.Fatalf("retained worktree points at %q, want %q", branch, s.Branch)
			}
			runFixtureGit(t, repo, "show-ref", "--verify", "refs/heads/"+s.Branch)
			if test.file != "" {
				if data, err := os.ReadFile(file); err != nil || string(data) != "preserve" {
					t.Fatalf("session shutdown changed worktree file: %q, %v", data, err)
				}
			}
		})
	}
}

func TestCreatedWorktreePersistsWhenTerminalCannotStart(t *testing.T) {
	policy, repo := worktreeFixture(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(workspaceResolver{repo}, []Program{{ID: "fixture", Name: "Fixture", Bin: exe}})
	m.workspacePolicy = policy
	var directory string
	m.startProcess = func(_ string, _ []string, cwd string, _, _ uint16) (process, error) {
		directory = cwd
		return nil, ErrUnavailable
	}
	t.Cleanup(m.Close)
	if _, err := m.StartIn("project", "fixture", "SDD", DirectoryIsolated, false); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected start failure, got %v", err)
	}
	data, err := os.ReadFile(filepath.Join(directory, "checked.txt"))
	if err != nil || string(data) != "original" {
		t.Fatalf("failed start must keep its worktree, got %q, %v", data, err)
	}
}

type codexPolicyFailureFixture struct{ chatStartDriver }

func (codexPolicyFailureFixture) Agent() model.Agent { return model.AgentCodex }

func TestCodexPolicyFailureRetainsLinkedWorktree(t *testing.T) {
	policy, repo := worktreeFixture(t)
	m := NewManager(workspaceResolver{repo}, nil)
	m.workspacePolicy = policy
	t.Cleanup(m.Close)

	var directory string
	m.AddDriver(codexPolicyFailureFixture{func(_ context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
		directory = spec.Directory
		return nil, drivers.ErrSessionPolicy
	}})
	_, err := m.startChat(t.Context(), "project", string(model.AgentCodex), DirectoryIsolated, false, nil, drivers.ModelSelection{})
	if err != chatStartFailure("agent_policy") {
		t.Fatalf("start error = %v, want sandbox policy failure", err)
	}
	if directory == "" || sameDirectory(directory, repo) {
		t.Fatalf("driver directory was not a distinct worktree: %q", directory)
	}
	branch := strings.TrimSpace(runFixtureGit(t, directory, "branch", "--show-current"))
	if !strings.HasPrefix(branch, "active-stack/gui-") {
		t.Fatalf("retained branch = %q", branch)
	}
	runFixtureGit(t, repo, "show-ref", "--verify", "refs/heads/"+branch)
	data, err := os.ReadFile(filepath.Join(directory, "checked.txt"))
	if err != nil || string(data) != "original" {
		t.Fatalf("failed start lost its checkout: %q, %v", data, err)
	}
}
