// Package memory decides how Engram memory is tagged for the current Git
// branch ([EN] Fase 4). It is pure local logic: it runs read-only Git
// commands, reads the project marker .engram/active-stack.json and never uses
// the network or ENGRAM_* variables.
//
// The rules are ported from the prototype validated in R-01 and R-05
// (docs/research/r01-prototipo/hook.py).
package memory

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Memory modes.
const (
	ModeOff         = "off"
	ModeCloudBranch = "cloud-branch"
)

// Warning codes.
const (
	WarnMarkerInvalid       = "marker_invalid"
	WarnMarkerUnknownPolicy = "marker_unknown_policy"
)

// MarkerPath is the marker location relative to the repository root.
var MarkerPath = filepath.Join(".engram", "active-stack.json")

const (
	maxSlug      = 40
	cutSlug      = 33
	suffixHexLen = 6
	// One slow command may use most of the time that the hooks have (8 s).
	gitTimeout = 7 * time.Second
)

var (
	// ErrEmptySlug means the branch name has no letter or digit left.
	ErrEmptySlug = errors.New("branch name has no usable characters for a slug")
	// ErrNoDirectory means the requested directory does not exist.
	ErrNoDirectory = errors.New("directory does not exist")
	// ErrGitMissing means the git executable is not available.
	ErrGitMissing = errors.New("git is not installed or not in PATH")
)

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Warning reports a marker that was ignored.
type Warning struct {
	Code   string
	Path   string
	Policy string
}

// Result is what Detect decides for a directory. Branch is empty outside a
// repository; Slug is set only when Tagged.
type Result struct {
	Mode     string
	Tagged   bool
	Branch   string
	Slug     string
	Warnings []Warning
}

// Slug turns a branch name into a tag: lower case, every run of characters
// outside [a-z0-9] becomes "-", no dashes at the ends. When the slug loses
// information with respect to the branch name (it had "/", "_", capitals or
// other characters that were rewritten) or is longer than 40 characters, it
// keeps at most its first 33 characters (without a trailing dash) plus "-" and
// the first 6 hex digits of the SHA-256 of the full branch name, so "feat/una"
// and "feat-una" do not share a tag. A branch already written as a slug is
// returned as is.
func Slug(branch string) (string, error) {
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(branch), "-"), "-")
	if slug == "" {
		return "", ErrEmptySlug
	}
	if slug != branch || len(slug) > maxSlug {
		sum := sha256.Sum256([]byte(branch))
		if len(slug) > cutSlug {
			slug = strings.TrimRight(slug[:cutSlug], "-")
		}
		slug = slug + "-" + hex.EncodeToString(sum[:])[:suffixHexLen]
	}
	return slug, nil
}

// Detect decides the memory mode and tag for dir:
//   - outside a repository: mode off, no branch;
//   - without a valid marker: mode off (with a warning if the marker is
//     invalid or names an unknown policy);
//   - without remotes, or on the primary branch: not tagged;
//   - otherwise tagged with the branch slug (detached HEAD: detached-<sha7>).
//
// When Git fails in a team project (see TeamProject) it returns the error.
func Detect(dir string) (Result, error) {
	res, _, err := detectWith(dir)
	return res, err
}

// TeamProject reports whether dir is in a project with the cloud-branch marker.
// It does not run Git, so it also answers when Git fails or is too slow.
func TeamProject(dir string) bool {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return false
	}
	for {
		if mode, _ := readMarker(filepath.Join(dir, MarkerPath)); mode == ModeCloudBranch {
			return true
		}
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return false // the root of the repository
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

// detectWith is Detect plus the Git settings it read, which are nil when the mode
// is off.
func detectWith(dir string) (Result, settings, error) {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return Result{}, nil, ErrNoDirectory
	}
	g := gitRunner{dir: dir}

	top, err := g.run("rev-parse", "--show-toplevel")
	if err != nil {
		if errors.Is(err, ErrGitMissing) || (!noRepository(err) && TeamProject(dir)) {
			return Result{}, nil, err
		}
		return Result{Mode: ModeOff}, nil, nil
	}

	branch, err := currentBranch(g)
	if err != nil {
		return Result{}, nil, err
	}

	res := Result{Mode: ModeOff, Branch: branch}
	mode, warning := readMarker(filepath.Join(filepath.FromSlash(top), MarkerPath))
	if warning != nil {
		res.Warnings = append(res.Warnings, *warning)
	}
	if mode != ModeCloudBranch {
		return res, nil, nil
	}
	res.Mode = mode

	set, err := readSettings(g)
	if err != nil {
		return Result{}, nil, err
	}
	if !set.hasRemote() {
		return res, set, nil
	}
	primary, err := primaryBranch(g, set)
	if err != nil {
		return Result{}, nil, err
	}
	if branch == primary {
		return res, set, nil
	}

	slug, err := Slug(branch)
	if err != nil {
		// Keep mode and branch so the caller can name the branch in its message.
		return res, set, err
	}
	res.Tagged = true
	res.Slug = slug
	return res, set, nil
}

func currentBranch(g gitRunner) (string, error) {
	branch, err := g.run("branch", "--show-current")
	if err != nil {
		return "", err
	}
	if branch != "" {
		return branch, nil
	}
	sha, err := g.run("rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if len(sha) < 7 {
		return "", errors.New("unexpected HEAD object name: " + sha)
	}
	return "detached-" + sha[:7], nil
}

// settings are the Git settings that Detect and the saves need, read in one
// command: each Git process is slow on a loaded computer.
type settings map[string]string

func readSettings(g gitRunner) (settings, error) {
	out, err := g.run("config", "-z", "--get-regexp", `^(init\.defaultbranch|user\.name|remote\..+\..+)$`)
	set := settings{}
	if exitCode(err) == 1 {
		return set, nil // none of them is set
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range strings.Split(out, "\x00") {
		name, value, _ := strings.Cut(entry, "\n")
		set[name] = strings.TrimSpace(value) // the last value wins, as in Git
	}
	return set, nil
}

func (s settings) hasRemote() bool {
	for name := range s {
		if strings.HasPrefix(name, "remote.") {
			return true
		}
	}
	return false
}

// primaryBranch is origin/HEAD when it exists. Otherwise it is the first of
// init.defaultBranch, main and master that exists locally or on origin; if
// none exists, the first candidate.
func primaryBranch(g gitRunner, set settings) (string, error) {
	head, err := g.run("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err == nil && head != "" {
		return strings.TrimPrefix(head, "origin/"), nil
	}
	if err != nil && exitCode(err) != 1 {
		return "", err
	}
	var candidates []string
	if def := set["init.defaultbranch"]; def != "" {
		candidates = append(candidates, def)
	}
	candidates = append(candidates, "main", "master")
	refs := func(name string) [2]string {
		return [2]string{"refs/heads/" + name, "refs/remotes/origin/" + name}
	}
	args := []string{"--format=%(refname)"}
	for _, name := range candidates {
		both := refs(name)
		args = append(args, both[:]...)
	}
	out, err := g.run("for-each-ref", args...)
	if err != nil {
		return "", err
	}
	exists := map[string]bool{}
	for _, ref := range strings.Fields(out) {
		exists[ref] = true
	}
	for _, name := range candidates {
		if both := refs(name); exists[both[0]] || exists[both[1]] {
			return name, nil
		}
	}
	return candidates[0], nil
}

// readMarker returns the policy named by the marker, or "" when the marker is
// absent or ignored. A marker written on Windows (CRLF, UTF-8 BOM) is valid.
func readMarker(path string) (string, *Warning) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", nil
	}
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	var marker struct {
		MemoryPolicy string `json:"memory_policy"`
	}
	if err := json.Unmarshal(raw, &marker); err != nil {
		return "", &Warning{Code: WarnMarkerInvalid, Path: path}
	}
	if marker.MemoryPolicy != ModeCloudBranch {
		return "", &Warning{Code: WarnMarkerUnknownPolicy, Path: path, Policy: marker.MemoryPolicy}
	}
	return ModeCloudBranch, nil
}

// gitRunner runs read-only, local Git commands in dir.
type gitRunner struct{ dir string }

// gitError is a Git command that ran and failed.
type gitError struct {
	code    int
	message string
}

func (e *gitError) Error() string { return "git: " + e.message }

// exitCode is the exit code of a failed Git command, or -1 for any other error.
func exitCode(err error) int {
	var failed *gitError
	if errors.As(err, &failed) {
		return failed.code
	}
	return -1
}

// noRepository tells "this is not a working tree" from a Git that failed.
func noRepository(err error) bool {
	var failed *gitError
	return errors.As(err, &failed) &&
		(strings.Contains(failed.message, "not a git repository") || strings.Contains(failed.message, "must be run in a work tree"))
}

func (g gitRunner) run(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", g.dir, name}, args...)...)
	cmd.Env = append(cmd.Environ(), "LC_ALL=C") // noRepository reads the message
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err == nil {
		return strings.TrimSpace(string(out)), nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "", ErrGitMissing
	}
	if ctx.Err() != nil {
		return "", fmt.Errorf("git %s: no answer in %s", name, gitTimeout)
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return "", err
	}
	message, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
	if message == "" {
		message = name + ": " + err.Error()
	}
	return "", &gitError{code: exit.ExitCode(), message: message}
}
