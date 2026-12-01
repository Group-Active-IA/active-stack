package session

import (
	"context"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const worktreeTimeout = 30 * time.Second

type DirectoryChoice string

const (
	DirectoryCurrent  DirectoryChoice = "current"
	DirectoryIsolated DirectoryChoice = "isolated"
)

var ErrSharedDirectory = errors.New("terminal already running in selected directory")

type Workspace struct {
	Directory     string `json:"directory"`
	Branch        string `json:"branch,omitempty"`
	Shared        int    `json:"shared"`
	CreateAllowed bool   `json:"createAllowed"`
}

type workspacePolicy struct{ home string }

type ownedWorktree struct {
	repo   string
	path   string
	branch string
	policy workspacePolicy
}

func (p workspacePolicy) describe(dir string) Workspace {
	result := Workspace{Directory: dir}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if !isRepositoryRoot(ctx, dir) {
		return result
	}
	if branch, err := workspaceGit(ctx, dir, "symbolic-ref", "--quiet", "--short", "HEAD"); err == nil {
		result.Branch = strings.TrimSpace(branch)
	}
	if p.home != "" {
		_, err := workspaceGit(ctx, dir, "rev-parse", "--verify", "HEAD^{commit}")
		result.CreateAllowed = err == nil
	}
	return result
}

func isRepositoryRoot(ctx context.Context, dir string) bool {
	root, err := workspaceGit(ctx, dir, "rev-parse", "--show-toplevel")
	return err == nil && sameDirectory(strings.TrimSpace(root), dir)
}

func sameDirectory(a, b string) bool {
	infoA, err := os.Stat(a)
	if err != nil {
		return false
	}
	infoB, err := os.Stat(b)
	return err == nil && os.SameFile(infoA, infoB)
}

func (p workspacePolicy) storage(create bool) (string, error) {
	if !filepath.IsAbs(p.home) {
		return "", ErrUnavailable
	}
	path := p.home
	for _, component := range []string{".active-stack", "gui", "worktrees"} {
		path = filepath.Join(path, component)
		if create {
			if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
				return "", err
			}
		}
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return "", ErrUnavailable
		}
	}
	return path, nil
}

func (p workspacePolicy) create(dir, id string) (*ownedWorktree, error) {
	if b, err := hex.DecodeString(id); err != nil || len(b) != 16 {
		return nil, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(context.Background(), worktreeTimeout)
	defer cancel()
	if !isRepositoryRoot(ctx, dir) {
		return nil, ErrUnavailable
	}
	if _, err := workspaceGit(ctx, dir, "rev-parse", "--verify", "HEAD^{commit}"); err != nil {
		return nil, ErrUnavailable
	}
	base, err := p.storage(true)
	if err != nil {
		return nil, err
	}
	tree := &ownedWorktree{
		repo: dir, path: filepath.Join(base, id), branch: "active-stack/gui-" + id, policy: p,
	}
	if _, err := os.Lstat(tree.path); !errors.Is(err, os.ErrNotExist) {
		return nil, ErrUnavailable
	}
	// A registered repository can configure checkout filters. Refuse an
	// unreadable filter configuration and disable external filters during add.
	// The selected terminal still starts normally after checkout has finished.
	filters, err := workspaceGit(ctx, dir, "config", "--name-only", "--get-regexp", `^filter\..+\.(smudge|process|required)$`)
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 || ctx.Err() != nil {
			return nil, ErrUnavailable
		}
	}
	var args []string
	for _, key := range strings.Fields(filters) {
		if !strings.HasPrefix(key, "filter.") || !slices.Contains([]string{"smudge", "process", "required"}, key[strings.LastIndexByte(key, '.')+1:]) {
			return nil, ErrUnavailable
		}
		val := key + "="
		if strings.HasSuffix(key, ".required") {
			val += "false"
		}
		args = append(args, "-c", val)
	}
	args = append(args, "-c", "submodule.recurse=false", "worktree", "add", "-b", tree.branch, "--", tree.path, "HEAD")
	if _, err := workspaceGit(ctx, dir, args...); err != nil {
		return nil, ErrUnavailable
	}
	return tree, nil
}

// removeClean returns false whenever the worktree cannot be proven clean or
// no longer belongs to the session. The non-force Git removal independently
// rejects tracked and untracked changes that appear after the status check.
func (w *ownedWorktree) removeClean() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	base, err := w.policy.storage(false)
	if err != nil || filepath.Dir(w.path) != base || !isRepositoryRoot(ctx, w.repo) {
		return false
	}
	info, err := os.Lstat(w.path)
	if err != nil || !info.IsDir() {
		return false
	}
	current, err := workspaceGit(ctx, w.path, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil || strings.TrimSpace(current) != w.branch {
		return false
	}
	// assume-unchanged and skip-worktree can hide modifications from both
	// status and worktree remove. Such a tree cannot be cleaned automatically.
	index, err := workspaceGit(ctx, w.path, "ls-files", "-v", "-z")
	if err != nil {
		return false
	}
	for _, entry := range strings.Split(index, "\x00") {
		if entry != "" && (entry[0] == 'S' || (entry[0] >= 'a' && entry[0] <= 'z')) {
			return false
		}
	}
	status, err := workspaceGit(ctx, w.path, "status", "--porcelain=v1", "--untracked-files=all", "--ignored=matching", "--ignore-submodules=none")
	if err != nil || status != "" {
		return false
	}
	_, err = workspaceGit(ctx, w.repo, "worktree", "remove", "--", w.path)
	return err == nil
}

func workspaceGit(ctx context.Context, dir string, args ...string) (string, error) {
	standard := []string{"-C", dir, "-c", "core.hooksPath=" + os.DevNull, "-c", "core.fsmonitor=false"}
	cmd := exec.CommandContext(ctx, "git", append(standard, args...)...)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir),
		"GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1",
	)
	output, err := cmd.Output()
	return string(output), err
}
