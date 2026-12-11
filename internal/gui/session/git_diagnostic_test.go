package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/codex"
)

type diagnosticFixture struct {
	codexHistoryFixture
	runs int
	err  error
}

func (*diagnosticFixture) GitDiagnosticAvailable() bool { return true }
func (d *diagnosticFixture) RunGitDiagnostic(context.Context, string, string, func() bool) (codex.GitDiagnostic, error) {
	d.runs++
	return codex.GitDiagnostic{Ordinary: 2}, d.err
}

func TestGitDiagnosticRequiresLiveConfirmation(t *testing.T) {
	policy, repo := worktreeFixture(t)
	repo, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(workspaceResolver{directory: repo}, nil)
	m.workspacePolicy = policy
	driver := &diagnosticFixture{}
	m.drivers[codexAgentID] = driver
	c := &chat{id: "c", project: "p", agent: codexAgentID, directory: repo, running: true, done: make(chan struct{})}
	m.chats[c.id] = c

	const path = "/api/v1/chat/git-diagnostic"
	preview := func() string {
		t.Helper()
		response := httptest.NewRecorder()
		m.ServeChat(response, httptest.NewRequest(http.MethodGet, path+"?projectId=p&id=c", nil))
		var data map[string]string
		if json.Unmarshal(response.Body.Bytes(), &data) != nil || response.Code != http.StatusOK || len(data["challenge"]) != 32 {
			t.Fatalf("preview = %d %s", response.Code, response.Body)
		}
		return data["challenge"]
	}
	execute := func(project, token string, expected int) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"projectId": project, "id": "c", "challenge": token})
		response := httptest.NewRecorder()
		m.ServeChat(response, httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(body))))
		if response.Code != expected {
			t.Fatalf("execution = %d %s, want %d", response.Code, response.Body, expected)
		}
	}
	execute("p", strings.Repeat("0", 32), http.StatusConflict)
	first := preview()
	execute("other", first, http.StatusNotFound)
	execute("p", first, http.StatusOK)
	execute("p", first, http.StatusConflict)
	expired := preview()
	c.gitDiagnostic.expires = time.Now().Add(-time.Minute)
	execute("p", expired, http.StatusConflict)
	driver.err = codex.ErrGitDiagnosticOutputLimit
	execute("p", preview(), http.StatusUnprocessableEntity)
	changed := preview()
	if err := os.Rename(filepath.Join(repo, ".git"), filepath.Join(repo, "former-git")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	execute("p", changed, http.StatusConflict)
	if driver.runs != 2 {
		t.Fatalf("diagnostic ran %d times", driver.runs)
	}
}

func TestGitDiagnosticScopeRestrictsLinkedMetadata(t *testing.T) {
	policy, repo := worktreeFixture(t)
	var err error
	repo, err = filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	policy.home, err = filepath.EvalSymlinks(policy.home)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := policy.create(repo, strings.Repeat("a1", 16))
	if err != nil {
		t.Fatal(err)
	}
	scope, err := policy.gitDiagnosticScope(repo, tree.path)
	if err != nil || scope.metadata != filepath.Join(repo, ".git") {
		t.Fatalf("linked checkout rejected: %+v %v", scope, err)
	}
	pointer := filepath.Join(tree.path, ".git")
	raw, err := os.ReadFile(pointer)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pointer, []byte(strings.TrimRight(string(raw), "\r\n")+"\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := policy.gitDiagnosticScope(repo, tree.path); err != nil {
		t.Fatalf("linked metadata with CRLF rejected: %v", err)
	}
	if err := os.WriteFile(pointer, []byte("gitdir: "+t.TempDir()+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := policy.gitDiagnosticScope(repo, tree.path); err == nil {
		t.Fatal("linked checkout escaped project metadata")
	}
}
