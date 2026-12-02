package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/assets"
)

type ProjectWork struct {
	Identity          json.RawMessage `json:"identity,omitempty"`
	Python            string          `json:"python"`
	GitHub            string          `json:"github"`
	Account           string          `json:"account,omitempty"`
	Reviews           []WorkReview    `json:"reviews"`
	LinkedGitMetadata bool            `json:"linkedGitMetadata,omitempty"`
}

type WorkReview struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	Number int    `json:"number"`
}

var workItemFile = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[0-9]+\.md$`)
var githubRemote = regexp.MustCompile(`^(?:https://github\.com/|git@github\.com:|ssh://git@github\.com/)([a-zA-Z0-9-]+/[a-zA-Z0-9_.-]+?)(?:\.git)?/?$`)
var githubAccount = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,38}$`)

func prepareProjectWork(root *os.Root, dir string) error {
	if err := os.Mkdir(filepath.Join(dir, ".active-stack"), 0700); err != nil {
		return err
	}
	files := []string{".active-stack/team.json", ".active-stack/team.local.json", ".active-stack/me.local.json",
		".active-stack/roadmap-state.json", ".active-orchestrator-state.json",
		"CLAUDE.md", "AGENTS.md", "CHANGES.md"}
	for _, name := range files {
		data, err := readSummaryFile(root, name, 1<<20)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			return err
		}
	}
	fichasDir := "knowledge-base/entrega"
	fichas, err := root.OpenRoot(fichasDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer fichas.Close()
	entries, err := fs.ReadDir(fichas.FS(), ".")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, fichasDir), 0700); err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !workItemFile.MatchString(entry.Name()) {
			continue
		}
		// Stage only the two explicit fields used by the trusted work view.
		data, err := readSummaryFile(fichas, entry.Name(), 64<<10)
		if err != nil {
			continue
		}
		var fields []byte
		for _, prefix := range []string{"- **Modo:**", "- **Depende de:**", "- **Dependencias:**"} {
			for _, line := range bytes.Split(data, []byte("\n")) {
				line = bytes.TrimSpace(line)
				if bytes.HasPrefix(line, []byte(prefix)) && len(line) < 1024 {
					fields = append(fields, line...)
					fields = append(fields, '\n')
					break
				}
			}
		}
		if len(fields) != 0 {
			if err := os.WriteFile(filepath.Join(dir, fichasDir, entry.Name()), fields, 0600); err != nil {
				return err
			}
		}
	}
	return nil
}

func workCommand(ctx context.Context, dir, binary string, args ...string) ([]byte, error) {
	return workCommandInput(ctx, dir, binary, nil, args...)
}

func workCommandInput(ctx context.Context, dir, binary string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
	cmd.WaitDelay = time.Second
	return cmd.Output()
}

// A regular gitfile identifies linked metadata without authorizing its target.
func projectHasLinkedReviewMetadata(root *os.Root) bool {
	gitfile, err := readSummaryFile(root, ".git", 4096)
	target, linked := strings.CutPrefix(strings.TrimRight(string(gitfile), "\r\n"), "gitdir: ")
	return err == nil && linked && target != "" && !strings.ContainsAny(target, "\r\n\x00")
}

func projectGitHub(ctx context.Context, root *os.Root, dir string, out *ProjectWork) {
	out.LinkedGitMetadata = projectHasLinkedReviewMetadata(root)
	gh, err := exec.LookPath("gh")
	if err != nil {
		out.GitHub = "missing"
		return
	}
	out.GitHub = "unavailable"
	account, err := workCommand(ctx, dir, gh, "api", "--hostname", "github.com", "user", "--jq", ".login")
	if err != nil || !githubAccount.MatchString(strings.TrimSpace(string(account))) {
		return
	}
	out.Account = strings.TrimSpace(string(account))
	if out.LinkedGitMetadata {
		out.GitHub = "linkedMetadata"
		return
	}
	out.GitHub = "noRemote"
	config, err := readSummaryFile(root, ".git/config", 128<<10)
	if err != nil {
		return
	}
	git, err := exec.LookPath("git")
	if err != nil {
		return
	}
	remote, err := workCommandInput(ctx, dir, git, config, "config", "--no-includes", "--file", "-", "--get", "remote.origin.url")
	match := githubRemote.FindStringSubmatch(strings.TrimSpace(string(remote)))
	if err != nil || len(match) != 2 {
		return
	}
	out.GitHub = "unavailable"
	reviews, err := workCommand(ctx, dir, gh, "pr", "list", "--repo", "github.com/"+match[1],
		"--state", "open", "--search", "review-requested:"+out.Account, "--limit", "100", "--json", "title,url,number")
	var items []WorkReview
	if err != nil || json.Unmarshal(reviews, &items) != nil || items == nil {
		return
	}
	out.GitHub = "available"
	for _, review := range items {
		if review.Number > 0 && strings.EqualFold(review.URL, fmt.Sprintf("https://github.com/%s/pull/%d", match[1], review.Number)) {
			out.Reviews = append(out.Reviews, review)
		}
	}
}

func projectPython(ctx context.Context, dir, confirmed string, out *ProjectWork) error {
	out.Python = "missing"
	var python string
	for _, name := range []string{"python3", "python"} {
		if binary, err := exec.LookPath(name); err == nil {
			if _, err := workCommand(ctx, dir, binary, "-I", "-B", "-c", "import sys; sys.exit(sys.version_info < (3, 8))"); err == nil {
				python = binary
				break
			}
		}
	}
	if python == "" {
		return nil
	}
	for _, name := range []string{"team.py", "delivery.py"} {
		data, err := fs.ReadFile(assets.SkillsFS, "skills/active-delivery/"+name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			return err
		}
	}
	out.Python = "unavailable"
	reply, err := workCommand(ctx, dir, python, "-I", "-B", "-c",
		"import sys; sys.path.insert(0, sys.argv.pop(1)); import team; sys.exit(team.main())", dir, "--root", dir,
		"work-json", "--github="+out.Account, "--confirm="+confirmed)
	// team.py returns a nonzero exit code for validated error results.
	if (err == nil || len(reply) > 0) && json.Valid(reply) {
		out.Python, out.Identity = "available", reply
	}
	return nil
}

func (r *ProjectRegistry) ServeProjectWork(w http.ResponseWriter, req *http.Request) {
	root, err := r.OpenProject(req.URL.Query().Get("id"))
	if err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	defer root.Close()
	dir, err := os.MkdirTemp("", "active-stack-work-")
	if err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	defer os.RemoveAll(dir)
	out := ProjectWork{Reviews: []WorkReview{}}
	if err := prepareProjectWork(root, dir); err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	ghContext, cancel := context.WithTimeout(req.Context(), 8*time.Second)
	projectGitHub(ghContext, root, dir, &out)
	cancel()
	pythonContext, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	err = projectPython(pythonContext, dir, req.URL.Query().Get("confirmed"), &out)
	writeProjectReply(w, http.StatusOK, out, err)
}
