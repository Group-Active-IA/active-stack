package session

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	maxHandoffPaths  = 32
	maxHandoffFile   = 1 << 20
	maxHandoffStatus = 1 << 20
)

var errHandoffChanged = errors.New("handoff no longer matches its preview")

type handoffPreview struct {
	Source  string            `json:"source"`
	Targets []string          `json:"targets"`
	Files   []ChatChange      `json:"files"`
	Omitted []handoffOmission `json:"omitted,omitempty"`
	Token   string            `json:"token,omitempty"`
	Blocked bool              `json:"blocked,omitempty"`
}

type handoffOmission struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type handoffRequest struct {
	Project string   `json:"projectId"`
	ID      string   `json:"id"`
	Target  string   `json:"target"`
	Token   string   `json:"token"`
	Files   []string `json:"files"`

	source            string
	recoveryDirectory string
}

type handoffSnapshot struct {
	token          string
	source, target os.FileInfo
	expires        time.Time
}

type handoffRecovery struct{ Directory string }

func (e *handoffRecovery) Error() string { return "handoff files require recovery" }

type handoffFile struct {
	path          string
	before, after []byte
	mode          os.FileMode
	exists        bool
}

func (m *Manager) serveCodexHandoff(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		q := r.URL.Query()
		request := handoffRequest{Project: q.Get("projectId"), ID: q.Get("id"), Target: q.Get("target")}
		preview, _, err := m.handoffPlan(r.Context(), &request, nil, true)
		writeReply(w, preview, err)
		return
	}
	var request handoffRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || len(request.Token) != 64 ||
		request.Target == "" || len(request.Files) > maxHandoffPaths {
		writeReply(w, nil, ErrInvalid)
		return
	}
	preview, _, err := m.handoffPlan(r.Context(), &request, nil, false)
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	if preview.Blocked || preview.Token != request.Token {
		writeHandoffChanged(w)
		return
	}
	old, err := m.getChat(request.Project, request.ID)
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	id := old.agentSessionID
	var item *WorkItem
	if old.workItem != (WorkItem{}) {
		item = &old.workItem
	}
	next, err := m.startChatWith(r.Context(), request.Project, codexAgentID, DirectoryCurrent, false, item,
		drivers.ModelSelection{}, chatOptions{resumeID: id, handoff: &request})
	if err != nil {
		m.writeHandoffFailure(w, &request, id, err)
		return
	}
	m.mu.Lock()
	delete(m.chats, old.id)
	m.mu.Unlock()
	frame, err := next.output(0)
	info := next.metadata(true)
	frame.Session = &info
	writeReply(w, struct {
		chatOutput
		RecoveryDirectory string `json:"recoveryDirectory,omitempty"`
	}{frame, request.recoveryDirectory}, err)
}

func writeHandoffChanged(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": "handoff_changed"})
}

func (m *Manager) handoffPlan(ctx context.Context, req *handoffRequest, pinned *os.Root, remember bool) (handoffPreview, []handoffFile, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out := handoffPreview{Files: []ChatChange{}, Targets: []string{}}
	if len(req.Target) > 4096 {
		return out, nil, ErrInvalid
	}
	c, err := m.getChat(req.Project, req.ID)
	if err != nil {
		return out, nil, err
	}
	c.mu.Lock()
	out.Source = c.directory
	saved := c.agent == codexAgentID && c.persisted && c.agentSessionID != ""
	c.mu.Unlock()
	if !saved {
		return out, nil, ErrNotFound
	}
	select {
	case <-c.done:
	default:
		return out, nil, ErrBusy
	}
	if req.source != "" && req.source != out.Source {
		return out, nil, ErrNotFound
	}
	req.source = out.Source
	project, err := m.resolver.OpenProject(req.Project)
	if err != nil {
		return out, nil, ErrNotFound
	}
	defer project.Close()
	dirs, err := m.workspacePolicy.codexDirectories(ctx, project)
	if err != nil || !slices.Contains(dirs, out.Source) {
		return out, nil, ErrNotFound
	}
	for _, dir := range dirs {
		if dir != out.Source && (dir == dirs[0] || out.Source == dirs[0]) {
			out.Targets = append(out.Targets, dir)
		}
	}
	if req.Target == "" {
		return out, nil, nil
	}
	if !slices.Contains(out.Targets, req.Target) {
		return out, nil, ErrNotFound
	}
	source, err := os.OpenRoot(out.Source)
	if err != nil {
		return out, nil, ErrNotFound
	}
	defer source.Close()
	target := pinned
	if target == nil {
		target, err = os.OpenRoot(req.Target)
		if err != nil {
			return out, nil, ErrNotFound
		}
		defer target.Close()
	}
	sourceInfo, sourceErr := source.Stat(".")
	targetInfo, targetErr := target.Stat(".")
	if sourceErr != nil || targetErr != nil || !rootMatchesPath(source, out.Source) || !rootMatchesPath(target, req.Target) {
		return out, nil, ErrNotFound
	}
	sourceHead, err := workspaceGit(ctx, out.Source, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return out, nil, ErrUnavailable
	}
	targetHead, err := workspaceGit(ctx, req.Target, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return out, nil, ErrUnavailable
	}
	sourceStatus, err := readHandoffStatus(ctx, out.Source, strings.TrimSpace(sourceHead))
	if err != nil {
		return out, nil, ErrUnavailable
	}
	targetStatus, err := readHandoffStatus(ctx, req.Target, strings.TrimSpace(targetHead))
	if err != nil {
		return out, nil, ErrUnavailable
	}
	parsed := parseGitStatus(sourceStatus)
	out.Blocked = parsed.Truncated || sourceHead != targetHead || targetStatus != "" || len(parsed.Changes) > maxHandoffPaths
	if out.Blocked {
		return out, nil, nil
	}
	fingerprint := sha256.New()
	encoder := json.NewEncoder(fingerprint)
	_ = encoder.Encode([]string{req.Project, req.ID, out.Source, req.Target, sourceHead, sourceStatus})
	candidates := make([]handoffFile, 0, len(parsed.Changes))
	for _, change := range parsed.Changes {
		file, reason := readHandoffFile(ctx, source, target, req.Target, change)
		if reason != "" {
			out.Omitted = append(out.Omitted, handoffOmission{Path: change.Path, Reason: reason})
			continue
		}
		out.Files = append(out.Files, change)
		_ = encoder.Encode([]any{file.path, sha256.Sum256(file.before), sha256.Sum256(file.after), file.exists, file.mode})
		candidates = append(candidates, file)
	}
	out.Token = hex.EncodeToString(fingerprint.Sum(nil))
	c.mu.Lock()
	defer c.mu.Unlock()
	if remember {
		c.handoffSnapshot = handoffSnapshot{token: out.Token, source: sourceInfo, target: targetInfo, expires: time.Now().Add(10 * time.Minute)}
	} else if saved := c.handoffSnapshot; saved.token != req.Token || time.Now().After(saved.expires) ||
		!os.SameFile(sourceInfo, saved.source) || !os.SameFile(targetInfo, saved.target) {
		out.Blocked = true
	}
	return out, candidates, nil
}

func readHandoffStatus(ctx context.Context, dir, head string) (string, error) {
	// Keep the status process away from repository config. A filter added
	// concurrently must not become an executable command during the preview.
	format, err := workspaceGit(ctx, dir, "rev-parse", "--show-object-format")
	if err != nil {
		return "", err
	}
	format = strings.TrimSpace(format)
	if _, err := hex.DecodeString(head); err != nil ||
		!((format == "sha1" && len(head) == 40) || (format == "sha256" && len(head) == 64)) {
		return "", ErrInvalid
	}
	index, err := workspaceGit(ctx, dir, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return "", err
	}
	objects, err := workspaceGit(ctx, dir, "rev-parse", "--path-format=absolute", "--git-path", "objects")
	if err != nil {
		return "", err
	}
	index, objects = strings.TrimSuffix(index, "\n"), strings.TrimSuffix(objects, "\n")
	if !filepath.IsAbs(index) || !filepath.IsAbs(objects) {
		return "", ErrInvalid
	}
	metadata, err := os.MkdirTemp("", "active-stack-handoff-status-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(metadata)
	init := workspaceGitCommand(ctx, dir, "init", "--bare", "--quiet", "--template=", "--object-format="+format, metadata)
	if err := init.Run(); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(metadata, "HEAD"), []byte(head+"\n"), 0600); err != nil {
		return "", err
	}
	cmd := workspaceGitCommand(ctx, dir, "--git-dir="+metadata, "--work-tree="+dir,
		"status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=all", "--", ".",
		":(exclude,glob).active-stack-handoff-*", ":(exclude,glob).active-stack-handoff-*/**")
	cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+index, "GIT_OBJECT_DIRECTORY="+objects, "GIT_ATTR_NOSYSTEM=1")
	data, err := readLimitedHandoffGit(cmd, maxHandoffStatus)
	return string(data), err
}

func readHandoffGit(ctx context.Context, dir string, limit int64, args ...string) ([]byte, error) {
	return readLimitedHandoffGit(workspaceGitCommand(ctx, dir, args...), limit)
}

func readLimitedHandoffGit(cmd *exec.Cmd, limit int64) ([]byte, error) {
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(pipe, limit+1))
	if int64(len(data)) > limit {
		_ = cmd.Process.Kill()
		readErr = ErrInvalid
	}
	waitErr := cmd.Wait()
	return data, errors.Join(readErr, waitErr)
}

func handoffSafePath(name string) bool {
	return name != "" && name != "." && filepath.IsLocal(name) &&
		!strings.ContainsAny(name, "/\\:\r\n") && !strings.HasPrefix(name, ".active-stack-handoff-") &&
		!drivers.NeedsReview(name)
}

func handoffBytes(root *os.Root, name string) ([]byte, os.FileMode, error) {
	before, err := root.Lstat(name)
	if err != nil {
		return nil, 0, err
	}
	if !before.Mode().IsRegular() || before.Size() > maxHandoffFile {
		return nil, 0, ErrInvalid
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !os.SameFile(before, info) {
		return nil, 0, errHandoffChanged
	}
	data, err := io.ReadAll(io.LimitReader(file, maxHandoffFile+1))
	if len(data) > maxHandoffFile {
		return nil, 0, ErrInvalid
	}
	return data, info.Mode().Perm(), err
}

func readHandoffFile(ctx context.Context, source, target *os.Root, targetDir string, change ChatChange) (handoffFile, string) {
	switch {
	case strings.Contains(change.Path, "/"):
		return handoffFile{}, "nested"
	case change.Status != "modified" && change.Status != "added" && change.Status != "untracked":
		return handoffFile{}, "change"
	case !handoffSafePath(change.Path):
		return handoffFile{}, "protected"
	}
	after, mode, err := handoffBytes(source, change.Path)
	if err != nil {
		return handoffFile{}, "source"
	}
	before, oldMode, err := handoffBytes(target, change.Path)
	if err != nil && !os.IsNotExist(err) {
		return handoffFile{}, "destination"
	}
	file := handoffFile{path: change.Path, before: before, after: after, mode: mode, exists: err == nil}
	if file.exists && (mode != oldMode || change.Status != "modified" || !handoffBaseline(ctx, targetDir, file)) {
		return handoffFile{}, "destination"
	}
	return file, ""
}

// The backup directory remains if recovery cannot safely restore the previous
// file. Restore and publish via hard links so neither overwrites a new file.
func applyHandoffFiles(target *os.Root, files []handoffFile) (func(bool) error, string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, "", err
	}
	dir := ".active-stack-handoff-" + hex.EncodeToString(random[:])
	if err := target.Mkdir(dir, 0700); err != nil {
		return nil, "", err
	}
	// A private ignore file keeps every recovery file, including itself, out
	// of ordinary Git staging without changing the repository configuration.
	ignorePath := filepath.Join(dir, ".gitignore")
	ignore, err := target.OpenFile(ignorePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		_ = target.Remove(dir)
		return nil, "", err
	}
	_, writeErr := io.WriteString(ignore, "*\n")
	if err := errors.Join(writeErr, ignore.Close()); err != nil {
		_ = target.Remove(ignorePath)
		_ = target.Remove(dir)
		return nil, "", err
	}
	applied := make([]handoffFile, 0, len(files))
	recoveryDir := filepath.Join(target.Name(), dir)
	retain := slices.ContainsFunc(files, func(f handoffFile) bool { return f.exists })
	finishPath := ""
	if retain {
		finishPath = filepath.Join(recoveryDir, "before")
	}
	clean := true
	finish := func(success bool) error {
		if success && retain {
			// An editor may still hold the original inode and finish a late write.
			// Leave that inode linked for recovery, even after a successful handoff.
			_ = target.RemoveAll(filepath.Join(dir, "new"))
			_ = target.RemoveAll(filepath.Join(dir, "rollback"))
			return nil
		}
		if !success {
			for _, f := range slices.Backward(applied) {
				ready := filepath.Join(dir, "new", f.path)
				backup := filepath.Join(dir, "before", f.path)
				captured := filepath.Join(dir, "rollback", f.path)
				if !handoffSafePath(f.path) || !undoHandoffFile(target, f, ready, backup, captured) {
					clean = false
				}
			}
		}
		if clean {
			if err := target.RemoveAll(dir); err == nil {
				return nil
			}
		}
		return &handoffRecovery{Directory: recoveryDir}
	}
	fail := func(cause error) (func(bool) error, string, error) {
		return nil, "", errors.Join(cause, finish(false))
	}
	for _, f := range files {
		if !handoffSafePath(f.path) {
			return fail(errHandoffChanged)
		}
		ready, backup := filepath.Join(dir, "new", f.path), filepath.Join(dir, "before", f.path)
		for _, name := range []string{ready, backup, filepath.Join(dir, "rollback", f.path)} {
			if err := target.MkdirAll(filepath.Dir(name), 0700); err != nil {
				return fail(err)
			}
		}
		file, err := target.OpenFile(ready, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return fail(err)
		}
		_, writeErr := file.Write(f.after)
		modeErr := file.Chmod(f.mode)
		syncErr := file.Sync()
		if err := errors.Join(writeErr, modeErr, syncErr, file.Close()); err != nil {
			return fail(err)
		}
		if f.exists {
			if err := target.Rename(f.path, backup); err != nil {
				return fail(errHandoffChanged)
			}
			got, mode, err := handoffBytes(target, backup)
			if err != nil || mode != f.mode || !bytes.Equal(got, f.before) {
				clean = target.Link(backup, f.path) == nil
				return fail(errHandoffChanged)
			}
		}
		if err := target.Link(ready, f.path); err != nil {
			if f.exists {
				clean = target.Link(backup, f.path) == nil
			}
			return fail(errHandoffChanged)
		}
		applied = append(applied, f)
	}
	return finish, finishPath, nil
}

func undoHandoffFile(root *os.Root, f handoffFile, ready, backup, captured string) bool {
	// Never unlink a file supplied by another process. To capture the current
	// directory entry use a vacant backup and restore it on mismatch.
	if err := root.Rename(f.path, captured); err != nil {
		return false
	}
	original, errA := root.Lstat(ready)
	current, errB := root.Lstat(captured)
	got, mode, errC := handoffBytes(root, captured)
	if errA != nil || errB != nil || !os.SameFile(original, current) || errC != nil || mode != f.mode || !bytes.Equal(got, f.after) {
		_ = root.Link(captured, f.path)
		return false
	}
	return !f.exists || root.Link(backup, f.path) == nil
}

func rootMatchesPath(root *os.Root, path string) bool {
	opened, openErr := root.Stat(".")
	current, pathErr := os.Lstat(path)
	return openErr == nil && pathErr == nil && os.SameFile(opened, current) && current.IsDir()
}

func (m *Manager) prepareHandoff(ctx context.Context, request *handoffRequest) (func(bool) error, error) {
	target, err := os.OpenRoot(request.Target)
	if err != nil {
		return nil, ErrNotFound
	}
	preview, candidates, err := m.handoffPlan(ctx, request, target, false)
	if err != nil || preview.Blocked || preview.Token != request.Token {
		target.Close()
		return nil, errors.Join(err, errHandoffChanged)
	}
	selected := make([]handoffFile, 0, len(request.Files))
	for _, path := range request.Files {
		index := slices.IndexFunc(candidates, func(f handoffFile) bool { return f.path == path })
		if index < 0 {
			target.Close()
			return nil, ErrInvalid
		}
		selected = append(selected, candidates[index])
		candidates = slices.Delete(candidates, index, index+1)
	}
	if len(selected) == 0 {
		target.Close()
		return nil, nil
	}
	if !rootMatchesPath(target, request.Target) {
		target.Close()
		return nil, errHandoffChanged
	}
	finish, recoveryDir, err := applyHandoffFiles(target, selected)
	if err != nil {
		target.Close()
		return nil, err
	}
	return func(ok bool) error {
		defer target.Close()
		if ok {
			request.recoveryDirectory = recoveryDir
		}
		return finish(ok)
	}, nil
}

func handoffBaseline(ctx context.Context, target string, file handoffFile) bool {
	name := filepath.ToSlash(file.path)
	baseline, err := readHandoffGit(ctx, target, maxHandoffFile, "cat-file", "blob", "HEAD:"+name)
	if err != nil || !bytes.Equal(baseline, file.before) {
		return false
	}
	mode := "100644"
	if file.mode&0111 != 0 {
		mode = "100755"
	}
	tree, err := readHandoffGit(ctx, target, 64<<10, "--literal-pathspecs", "ls-tree", "-z", "HEAD", "--", name)
	if err != nil || !bytes.HasPrefix(tree, []byte(mode+" blob ")) {
		return false
	}
	index, err := readHandoffGit(ctx, target, 64<<10, "--literal-pathspecs", "ls-files", "-v", "-z", "--", name)
	return err == nil && bytes.Equal(index, []byte("H "+name+"\x00"))
}

func (m *Manager) writeHandoffFailure(w http.ResponseWriter, request *handoffRequest, threadID string, err error) {
	result := map[string]string{"code": "handoff_failed"}
	var recovery *handoffRecovery
	if errors.As(err, &recovery) {
		result["recoveryDirectory"] = recovery.Directory
	}
	if !errors.Is(err, errHandoffChanged) {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		if root, openErr := m.resolver.OpenProject(request.Project); openErr == nil {
			defer root.Close()
			if current, readErr := m.codexResumeDirectory(ctx, root, request.Project, threadID); readErr == nil && current != request.source {
				result["currentDirectory"] = current
			}
		}
	} else {
		result["code"] = "handoff_changed"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(result)
}
