package session

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const codexAgentID = "codex"

// codexDirectories uses Git's worktree registry and verifies each worktree
// belongs to this repository. Only Active Stack's managed paths are eligible.
func (p workspacePolicy) codexDirectories(ctx context.Context, project *os.Root) ([]string, error) {
	root, err := canonicalCodexProject(project)
	if err != nil {
		return nil, ErrNotFound
	}
	dirs := []string{root}
	managed := filepath.Join(p.home, ".active-stack", "gui", "worktrees")
	if !filepath.IsAbs(managed) {
		return dirs, nil
	}
	home, err := filepath.EvalSymlinks(p.home)
	if err != nil {
		return dirs, nil
	}
	managed = filepath.Join(home, ".active-stack", "gui", "worktrees")
	if actual, err := filepath.EvalSymlinks(managed); err != nil || actual != managed {
		return dirs, nil
	}

	gitCtx, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	if !isRepositoryRoot(gitCtx, root) {
		return dirs, nil
	}
	list, err := workspaceGit(gitCtx, root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return dirs, nil
	}
	commonDir, err := workspaceGit(gitCtx, root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return dirs, nil
	}
	for entry := range strings.SplitSeq(list, "\x00") {
		path, ok := strings.CutPrefix(entry, "worktree ")
		if !ok || !historyID(filepath.Base(path)) {
			continue
		}
		canonical, err := filepath.EvalSymlinks(path)
		if err != nil || canonical != filepath.Join(managed, filepath.Base(path)) || !isRepositoryRoot(gitCtx, canonical) {
			continue
		}
		other, err := workspaceGit(gitCtx, canonical, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err == nil && sameDirectory(strings.TrimSpace(commonDir), strings.TrimSpace(other)) && !slices.Contains(dirs, canonical) {
			dirs = append(dirs, canonical)
		}
	}
	return dirs, nil
}

func (m *Manager) openCodexThreads(ctx context.Context, directory, projectID string) (drivers.SavedThreads, func(), error) {
	m.mu.Lock()
	driver, ok := m.drivers[codexAgentID].(drivers.SavedThreadDriver)
	closed := m.closed
	m.mu.Unlock()
	if !ok || closed {
		return nil, nil, ErrUnavailable
	}
	select {
	case m.savedThreadReads <- struct{}{}:
	default:
		return nil, nil, ErrBusy
	}
	reader, err := driver.OpenSavedThreads(ctx, directory, projectID)
	if err != nil {
		<-m.savedThreadReads
		return nil, nil, err
	}
	return reader, func() {
		_ = reader.Close()
		<-m.savedThreadReads
	}, nil
}

func scopedSavedThread(ctx context.Context, reader drivers.SavedThreads, dirs []string, id string) (drivers.SavedThread, error) {
	thread, err := reader.Get(ctx, id)
	if errors.Is(err, drivers.ErrSavedThreadNotFound) || (err == nil && (thread.ID != id || !slices.Contains(dirs, thread.Directory))) {
		return drivers.SavedThread{}, ErrNotFound
	}
	return thread, err
}

func (m *Manager) codexResumeDirectory(ctx context.Context, root *os.Root, projectID, id string) (string, error) {
	ctx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	dirs, err := m.workspacePolicy.codexDirectories(ctx, root)
	if err != nil {
		return "", err
	}
	reader, closeReader, err := m.openCodexThreads(ctx, dirs[0], projectID)
	if err != nil {
		return "", err
	}
	defer closeReader()
	thread, err := scopedSavedThread(ctx, reader, dirs, id)
	if err == nil {
		_, err = canonicalCodexProject(root)
	}
	return thread.Directory, err
}

func (m *Manager) serveCodexTranscripts(w http.ResponseWriter, r *http.Request, root *os.Root) {
	q := r.URL.Query()
	id, term := q.Get("id"), strings.TrimSpace(q.Get("query"))
	if len(id) > 96 || len(term) > 1024 || !utf8.ValidString(term) || utf8.RuneCountInString(term) > 256 || (id != "" && term != "") {
		writeReply(w, nil, ErrInvalid)
		return
	}
	term = strings.ToLower(term)
	cursor, err := decodeCodexSavedCursor(q.Get("cursor"), q.Get("projectId"), term, id)
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	ctx, stop := context.WithTimeout(r.Context(), 12*time.Second)
	defer stop()
	dirs, err := m.workspacePolicy.codexDirectories(ctx, root)
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	reader, closeReader, err := m.openCodexThreads(ctx, dirs[0], q.Get("projectId"))
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	defer closeReader()
	if id != "" {
		if _, err := scopedSavedThread(ctx, reader, dirs, id); err != nil {
			writeReply(w, nil, err)
			return
		}
		page, err := reader.History(ctx, id, cursor.Items)
		if err == nil && page.Cursor != "" && page.Cursor == cursor.Items {
			err = ErrUnavailable
		}
		if errors.Is(err, drivers.ErrSavedThreadNotFound) {
			err = ErrNotFound
		}
		view := TranscriptView{
			ID: id, Messages: make([]TranscriptMessage, 0, len(page.Events)), Truncated: page.Cursor != "",
			NextCursor: (codexSavedCursor{Scope: cursor.Scope, Items: page.Cursor}).encode(),
		}
		for i := len(page.Events) - 1; i >= 0; i-- {
			event := page.Events[i]
			switch event.Type {
			case "user.message":
				view.Messages = append(view.Messages, TranscriptMessage{Role: "user", Text: event.Text, HistoryImage: event.HistoryImage})
			case "assistant.completed":
				view.Messages = append(view.Messages, TranscriptMessage{Role: "assistant", Text: event.Text})
			}
		}
		if err == nil {
			_, err = canonicalCodexProject(root)
		}
		writeReply(w, view, err)
		return
	}
	matches, next, err := searchCodexSavedPage(ctx, reader, dirs, term, cursor)
	result := struct {
		Transcripts []TranscriptInfo `json:"transcripts"`
		NextCursor  string           `json:"nextCursor,omitempty"`
	}{Transcripts: make([]TranscriptInfo, 0, len(matches)), NextCursor: next.encode()}
	for _, thread := range matches {
		result.Transcripts = append(result.Transcripts, TranscriptInfo{
			ID: thread.ID, Modified: thread.Modified, Preview: clipText(thread.Preview, 120),
			Directory: thread.Directory, Branch: thread.Branch,
		})
	}
	if err == nil {
		_, err = canonicalCodexProject(root)
	}
	writeReply(w, result, err)
}
