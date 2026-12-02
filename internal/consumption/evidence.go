package consumption

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Group-Active-IA/active-stack/assets"
)

var (
	ErrEvidence = errors.New("usage evidence incomplete or unverified")
	prPath      = regexp.MustCompile(`^/([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)/pull/([1-9][0-9]{0,12})$`)
	sha         = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

type Draft struct {
	Branch      string          `json:"branch"`
	Intervals   json.RawMessage `json:"intervals"`
	UsageStatus string          `json:"usage_status"`
	Rates       json.RawMessage `json:"rates"`
	Usage       json.RawMessage `json:"usage"`
}

type Report struct {
	Evidence json.RawMessage `json:"evidence"`
	Result   json.RawMessage `json:"result"`
}

type mergedPR struct {
	State       string `json:"state"`
	HeadRefName string `json:"headRefName"`
	BaseRefName string `json:"baseRefName"`
	MergedAt    string `json:"mergedAt"`
	MergeCommit struct {
		OID string `json:"oid"`
	} `json:"mergeCommit"`
	URL string `json:"url"`
}

func githubPath(raw string) []string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" {
		return nil
	}
	return prPath.FindStringSubmatch(u.Path)
}

// VerifyEvidence obtains actual remote merge evidence and invokes the embedded
// delivery validator. No repository refs or project files are changed.
func VerifyEvidence(ctx context.Context, directory, pullURL string, draft Draft) (Report, error) {
	parts := githubPath(pullURL)
	if len(parts) == 0 {
		return Report{}, ErrEvidence
	}
	repo := parts[1] + "/" + parts[2]
	remote, err := evidenceCommand(ctx, directory, "git", "config", "--local", "--get", "remote.origin.url")
	if err != nil || !sameGitHubRepository(strings.TrimSpace(string(remote)), repo) {
		return Report{}, ErrEvidence
	}
	output, err := evidenceCommand(ctx, directory, "gh", "pr", "view", parts[3], "--repo", "github.com/"+repo, "--json",
		"state,headRefName,baseRefName,mergedAt,mergeCommit,url")
	var pr mergedPR
	if err != nil || json.Unmarshal(output, &pr) != nil || pr.State != "MERGED" ||
		pr.HeadRefName != draft.Branch || !sha.MatchString(pr.MergeCommit.OID) || !strings.EqualFold(pr.URL, pullURL) {
		return Report{}, ErrEvidence
	}
	// GitHub compares the merge object to the current remote destination
	// directly; this also works when the local tracking branch is stale.
	endpoint := "repos/" + repo + "/compare/" + pr.MergeCommit.OID + "..." + url.PathEscape(pr.BaseRefName)
	comparison, err := evidenceCommand(ctx, directory, "gh", "api", "--hostname", "github.com", endpoint, "--jq", ".status")
	if err != nil || (strings.TrimSpace(string(comparison)) != "ahead" && strings.TrimSpace(string(comparison)) != "identical") {
		return Report{}, ErrEvidence
	}
	return validateReport(ctx, draft, pr)
}

func sameGitHubRepository(remote, repo string) bool {
	remote = strings.TrimSuffix(remote, ".git")
	return strings.EqualFold(remote, "https://github.com/"+repo) ||
		strings.EqualFold(remote, "git@github.com:"+repo) ||
		strings.EqualFold(remote, "ssh://git@github.com/"+repo)
}

func evidenceCommand(ctx context.Context, directory, binary string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = directory
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GH_PROMPT_DISABLED=1")
	return cmd.Output()
}

func validateReport(ctx context.Context, draft Draft, pr mergedPR) (Report, error) {
	type evidence struct {
		Draft
		PR mergedPR `json:"pr"`
	}
	raw, err := json.Marshal(evidence{draft, pr})
	if err != nil {
		return Report{}, ErrEvidence
	}
	// Run the embedded validator and its dependency in a private temporary
	// directory, using isolated Python and no user-provided code.
	temp, err := os.MkdirTemp("", "active-stack-evidence-*")
	if err != nil {
		return Report{}, ErrEvidence
	}
	defer os.RemoveAll(temp)
	for _, name := range []string{"usage.py", "team.py"} {
		script, err := assets.SkillsFS.ReadFile("skills/active-delivery/" + name)
		if err != nil || os.WriteFile(filepath.Join(temp, name), script, 0600) != nil {
			return Report{}, ErrEvidence
		}
	}
	input := filepath.Join(temp, "evidence.json")
	if err := os.WriteFile(input, raw, 0600); err != nil {
		return Report{}, ErrEvidence
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		python, err = exec.LookPath("python")
	}
	if err != nil {
		return Report{}, ErrEvidence
	}
	const wrapper = "import runpy, sys; sys.path.insert(0, sys.argv[1]); sys.argv = sys.argv[2:]; runpy.run_path(sys.argv[0], run_name='__main__')"
	cmd := exec.CommandContext(ctx, python, "-I", "-B", "-c", wrapper, temp, filepath.Join(temp, "usage.py"), input)
	output, err := cmd.Output()
	if err != nil || !json.Valid(output) {
		return Report{}, ErrEvidence
	}
	return Report{Evidence: raw, Result: output}, nil
}
