package codex

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	diagnosticProfile     = "active-stack-git-diagnostic"
	diagnosticCommandPath = "/usr/bin:/bin"
	diagnosticOutputLimit = 4096
)

var ErrGitDiagnosticOutputLimit = errors.New("git diagnostic output limit exceeded")

type GitDiagnostic struct {
	Ordinary int `json:"ordinary"`
	Renamed  int `json:"renamed"`
	Unmerged int `json:"unmerged"`
	ExitCode int `json:"exitCode"`
}

func (d Driver) GitDiagnosticAvailable() bool {
	_, err := exec.LookPath(d.binary)
	return runtime.GOOS == "darwin" && err == nil
}

type diagnosticExecResult struct {
	Stdout   string
	ExitCode *int
}

func (d Driver) RunGitDiagnostic(ctx context.Context, directory, metadata string, scopeValid func() bool) (GitDiagnostic, error) {
	if !d.GitDiagnosticAvailable() {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	binary, err := exec.LookPath(d.binary)
	if err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	scratch, err := os.MkdirTemp("", "active-stack-git-diagnostic-")
	if err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	defer os.RemoveAll(scratch)
	scratch, err = filepath.EvalSymlinks(scratch)
	if err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	env := []string{"HOME=" + scratch, "CODEX_HOME=" + scratch, "TMPDIR=" + scratch}
	resolve := exec.CommandContext(ctx, "/usr/bin/xcrun", "--find", "git")
	resolve.Dir, resolve.Env = scratch, append(env, "PATH="+diagnosticCommandPath)
	output, err := resolve.Output()
	git := strings.TrimSpace(string(output))
	if err != nil || !filepath.IsAbs(git) || git == "/usr/bin/git" {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}

	config := "default_permissions = \"" + diagnosticProfile + "\"\n" +
		"[permissions." + diagnosticProfile + ".filesystem]\n\":minimal\" = \"read\"\n"
	quoted, err := json.Marshal(directory)
	if err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	config += string(quoted) + " = \"read\"\n"
	relativeMetadata, err := filepath.Rel(directory, metadata)
	if err != nil || !filepath.IsLocal(relativeMetadata) {
		quoted, err := json.Marshal(metadata)
		if err != nil {
			return GitDiagnostic{}, drivers.ErrUnavailable
		}
		config += string(quoted) + " = \"read\"\n"
	}
	readFixture := filepath.Join(scratch, "readable-fixture")
	if os.Mkdir(readFixture, 0700) != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	quoted, err = json.Marshal(readFixture)
	if err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	config += string(quoted) + " = \"read\"\n[permissions." + diagnosticProfile + ".network]\nenabled = false\n"
	if os.WriteFile(filepath.Join(scratch, "config.toml"), []byte(config), 0600) != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	probe := filepath.Join(scratch, "private-fixture")
	if os.WriteFile(probe, []byte("active stack diagnostic fixture"), 0600) != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	// npm installs Codex through a launcher with a /usr/bin/env node
	// shebang. Only the App Server gets the resolved Node directory.
	serverPath := diagnosticCommandPath
	if node, err := exec.LookPath("node"); err == nil && filepath.IsAbs(node) {
		serverPath = filepath.Dir(node) + string(os.PathListSeparator) + serverPath
	}
	client, err := startConnection(ctx, binary, scratch, append(env, "PATH="+serverPath), false)
	if err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	defer client.Close()

	var profiles struct {
		Data []struct {
			ID      string
			Allowed bool
		}
	}
	if err := client.request(ctx, "permissionProfile/list", map[string]any{}, &profiles); err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	allowed := false
	for _, profile := range profiles.Data {
		if profile.ID == diagnosticProfile && profile.Allowed {
			allowed = true
		}
	}
	if !allowed {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}

	run := func(argv []string) (diagnosticExecResult, error) {
		var result diagnosticExecResult
		err := client.request(ctx, "command/exec", map[string]any{
			"command": argv, "cwd": directory, "permissionProfile": diagnosticProfile,
			"timeoutMs": 5000, "outputBytesCap": diagnosticOutputLimit,
			"env": map[string]string{"PATH": diagnosticCommandPath, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.DevNull,
				"GIT_OPTIONAL_LOCKS": "0", "GIT_TERMINAL_PROMPT": "0", "GIT_NO_LAZY_FETCH": "1", "GIT_ALLOW_PROTOCOL": ""},
		}, &result)
		if err != nil || result.ExitCode == nil {
			return result, drivers.ErrUnavailable
		}
		return result, nil
	}
	// Verify that the configured profile actually limits reading and networking.
	// The denial probes never access data outside our disposable fixtures.
	read, err := run([]string{"/bin/cat", probe})
	if err != nil || *read.ExitCode != 1 || read.Stdout != "" {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	marker := filepath.Join(readFixture, "write-test")
	write, err := run([]string{"/usr/bin/touch", marker})
	if _, statErr := os.Lstat(marker); err != nil || *write.ExitCode != 1 || !os.IsNotExist(statErr) {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	defer listener.Close()
	network, err := run([]string{"/usr/bin/curl", "--noproxy", "*", "--connect-timeout", "1", "http://" + listener.Addr().String()})
	if err != nil || *network.ExitCode != 7 {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	if ctx.Err() != nil || !scopeValid() {
		return GitDiagnostic{}, drivers.ErrUnavailable
	}
	result, err := run([]string{git, "--no-optional-locks", "-c", "core.fsmonitor=false",
		"-c", "core.hooksPath=" + os.DevNull, "diff", "--cached", "--name-status", "-z",
		"--no-ext-diff", "--no-textconv", "--ignore-submodules=all", "--find-renames"})
	if err != nil {
		return GitDiagnostic{}, err
	}
	if *result.ExitCode != 0 {
		return GitDiagnostic{ExitCode: *result.ExitCode}, nil
	}
	return summarizeGitDiagnostic(result.Stdout)
}

func summarizeGitDiagnostic(text string) (GitDiagnostic, error) {
	var summary GitDiagnostic
	if text == "" {
		return summary, nil
	}
	// The App Server may truncate byte output. A partial record must never be counted.
	if len(text) >= diagnosticOutputLimit {
		return summary, ErrGitDiagnosticOutputLimit
	}
	if !strings.HasSuffix(text, "\x00") {
		return summary, drivers.ErrUnavailable
	}
	parts := strings.Split(strings.TrimSuffix(text, "\x00"), "\x00")
	for len(parts) != 0 {
		status := parts[0]
		if status == "" || len(parts) < 2 || parts[1] == "" {
			return GitDiagnostic{}, drivers.ErrUnavailable
		}
		switch status[0] {
		case 'R', 'C':
			if len(parts) < 3 || parts[2] == "" {
				return GitDiagnostic{}, drivers.ErrUnavailable
			}
			summary.Renamed++
			parts = parts[1:]
		case 'U':
			summary.Unmerged++
		case 'A', 'D', 'M', 'T', 'X', 'B':
			summary.Ordinary++
		default:
			return GitDiagnostic{}, drivers.ErrUnavailable
		}
		parts = parts[2:]
	}
	return summary, nil
}
