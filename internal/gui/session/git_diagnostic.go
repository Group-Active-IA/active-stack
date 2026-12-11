package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/codex"
)

type gitDiagnosticDriver interface {
	GitDiagnosticAvailable() bool
	RunGitDiagnostic(context.Context, string, string, func() bool) (codex.GitDiagnostic, error)
}

type gitDiagnosticScope struct {
	directory string
	metadata  string
	checkout  os.FileInfo
	gitDir    os.FileInfo
	commonDir os.FileInfo
}

func (s gitDiagnosticScope) same(other gitDiagnosticScope) bool {
	return s.directory == other.directory && s.metadata == other.metadata &&
		os.SameFile(s.checkout, other.checkout) && os.SameFile(s.gitDir, other.gitDir) &&
		os.SameFile(s.commonDir, other.commonDir)
}

type gitDiagnosticChallenge struct {
	value   string
	expires time.Time
	scope   gitDiagnosticScope
}

func (m *Manager) serveGitDiagnostic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var in struct {
		Project   string `json:"projectId"`
		ID        string `json:"id"`
		Challenge string `json:"challenge"`
	}
	switch r.Method {
	case http.MethodGet:
		in.Project, in.ID = r.URL.Query().Get("projectId"), r.URL.Query().Get("id")
	case http.MethodPost:
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&in) != nil || decoder.Decode(new(any)) != io.EOF || len(in.Challenge) != 32 {
			writeReply(w, nil, ErrInvalid)
			return
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	c, err := m.getChat(in.Project, in.ID)
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	m.mu.Lock()
	driver, supported := m.drivers[codexAgentID].(gitDiagnosticDriver)
	closed := m.closed
	m.mu.Unlock()
	if closed || c.agent != codexAgentID || !supported || !driver.GitDiagnosticAvailable() {
		writeReply(w, nil, ErrUnavailable)
		return
	}
	root, err := m.resolver.OpenProject(in.Project)
	if err != nil {
		writeReply(w, nil, ErrNotFound)
		return
	}
	defer root.Close()
	project, err := canonicalCodexProject(root)
	if err != nil {
		writeReply(w, nil, ErrUnavailable)
		return
	}
	scope, err := m.workspacePolicy.gitDiagnosticScope(project, c.directory)
	if err != nil {
		writeReply(w, nil, err)
		return
	}

	c.mu.Lock()
	if !c.running || c.gitDiagnosticRunning {
		c.mu.Unlock()
		writeReply(w, nil, ErrBusy)
		return
	}
	if r.Method == http.MethodGet {
		var token [16]byte
		rand.Read(token[:])
		key := hex.EncodeToString(token[:])
		c.gitDiagnostic = &gitDiagnosticChallenge{value: key, expires: time.Now().Add(time.Minute), scope: scope}
		c.mu.Unlock()
		writeReply(w, map[string]string{"challenge": key}, nil)
		return
	}

	approval := c.gitDiagnostic
	if approval == nil || approval.value != in.Challenge {
		c.mu.Unlock()
		writeReply(w, nil, ErrBusy)
		return
	}
	c.gitDiagnostic = nil
	if time.Now().After(approval.expires) || !approval.scope.same(scope) {
		c.mu.Unlock()
		writeReply(w, nil, ErrBusy)
		return
	}
	c.gitDiagnosticRunning = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.gitDiagnosticRunning = false
		c.mu.Unlock()
	}()

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	go func() {
		select {
		case <-c.done:
			cancel()
		case <-ctx.Done():
		}
	}()
	result, err := driver.RunGitDiagnostic(ctx, scope.directory, scope.metadata, func() bool {
		if _, err := canonicalCodexProject(root); err != nil {
			return false
		}
		current, err := m.workspacePolicy.gitDiagnosticScope(project, c.directory)
		return err == nil && scope.same(current)
	})
	if ctx.Err() == nil && errors.Is(err, codex.ErrGitDiagnosticOutputLimit) {
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}
	if err != nil || ctx.Err() != nil {
		writeReply(w, nil, ErrUnavailable)
		return
	}
	writeReply(w, result, nil)
}

func (p workspacePolicy) gitDiagnosticScope(project, checkout string) (gitDiagnosticScope, error) {
	canonicalInfo := func(path string) (os.FileInfo, error) {
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil || resolved != path {
			return nil, ErrUnavailable
		}
		dir, err := os.Open(path)
		if err != nil {
			return nil, ErrUnavailable
		}
		defer dir.Close()
		// Stat through the handle so Windows records the identity now. A
		// path-based FileInfo may only resolve its identity in os.SameFile.
		info, err := dir.Stat()
		if err != nil || !info.IsDir() {
			return nil, ErrUnavailable
		}
		return info, nil
	}

	common := filepath.Join(project, ".git")
	commonInfo, err := canonicalInfo(common)
	if err != nil {
		return gitDiagnosticScope{}, err
	}
	checkoutInfo, err := canonicalInfo(checkout)
	if err != nil {
		return gitDiagnosticScope{}, err
	}
	scope := gitDiagnosticScope{directory: checkout, metadata: common, checkout: checkoutInfo, gitDir: commonInfo, commonDir: commonInfo}
	if checkout == project {
		return scope, nil
	}

	home, err := filepath.EvalSymlinks(p.home)
	if err != nil || !filepath.IsAbs(home) {
		return gitDiagnosticScope{}, ErrUnavailable
	}
	managed := filepath.Join(home, ".active-stack", "gui", "worktrees", filepath.Base(checkout))
	if checkout != managed || !historyID(filepath.Base(checkout)) {
		return gitDiagnosticScope{}, ErrUnavailable
	}
	gitFile, err := readGitPointer(checkout, ".git")
	path, ok := strings.CutPrefix(gitFile, "gitdir: ")
	path = filepath.FromSlash(path)
	if err != nil || !ok || !filepath.IsAbs(path) || filepath.Dir(path) != filepath.Join(common, "worktrees") {
		return gitDiagnosticScope{}, ErrUnavailable
	}
	gitDir, err := canonicalInfo(path)
	if err != nil {
		return gitDiagnosticScope{}, err
	}
	backlink, err := readGitPointer(path, "gitdir")
	if err != nil || filepath.FromSlash(backlink) != filepath.Join(checkout, ".git") {
		return gitDiagnosticScope{}, ErrUnavailable
	}
	commonPointer, err := readGitPointer(path, "commondir")
	if err != nil || commonPointer != "../.." {
		return gitDiagnosticScope{}, ErrUnavailable
	}
	scope.gitDir = gitDir
	return scope, nil
}

func readGitPointer(directory, name string) (string, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return "", ErrUnavailable
	}
	defer root.Close()
	if _, err := canonicalCodexProject(root); err != nil {
		return "", ErrUnavailable
	}
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return "", ErrUnavailable
	}
	file, err := root.Open(name)
	if err != nil {
		return "", ErrUnavailable
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return "", ErrUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(file, 4097))
	line := string(body)
	if value, hasNewline := strings.CutSuffix(line, "\n"); hasNewline {
		line = strings.TrimSuffix(value, "\r")
	}
	if err != nil || len(body) > 4096 || line == "" || strings.ContainsAny(line, "\x00\r\n") {
		return "", ErrUnavailable
	}
	return line, nil
}
