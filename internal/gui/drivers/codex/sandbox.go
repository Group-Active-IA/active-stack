package codex

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func (c *conversation) verifyRunner(ctx context.Context) error {
	const marker = "active-stack-runner-ready"
	command := sandboxCommand("echo " + marker)
	var result struct {
		ExitCode *int
		Stdout   string
	}
	if len(command) == 0 || c.runner.request(ctx, "command/exec", c.commandOptions(command, 5000), &result) != nil ||
		result.ExitCode == nil || *result.ExitCode != 0 || strings.TrimSpace(result.Stdout) != marker {
		return drivers.ErrSessionPolicy
	}
	return nil
}

func (c *conversation) commandOptions(command []string, timeoutMs int) map[string]any {
	null := os.DevNull
	return map[string]any{"command": command, "cwd": c.dir, "permissionProfile": c.policy.runnerProfile(),
		"timeoutMs": timeoutMs, "outputBytesCap": commandOutputLimit + 1,
		"env": map[string]string{"GIT_CONFIG_GLOBAL": null, "GIT_CONFIG_SYSTEM": null, "GIT_OPTIONAL_LOCKS": "0"}}
}

type chatPolicy struct {
	tier     model.PermissionTier
	fallback bool
}

func sessionPolicy(spec drivers.SessionSpec) chatPolicy {
	if !spec.PermissionTier.IsValid() {
		return chatPolicy{tier: model.TierEstricto, fallback: true}
	}
	return chatPolicy{tier: spec.PermissionTier, fallback: spec.PermissionFallback}
}

func (p chatPolicy) approval() string {
	if p.tier == model.TierBypass {
		return "never"
	}
	return "on-request"
}

func (p chatPolicy) writable() bool { return p.tier != model.TierEstricto }

func (p chatPolicy) runnerProfile() string {
	if p.writable() {
		return "chat-write"
	}
	return "chat-read"
}

// Limit reads as well as writes. The legacy app-server sandbox enums permit
// reads of sibling directories on Windows. :minimal supplies runtime paths.
const runnerRead = `permissions.chat-read={filesystem={":minimal"="read",":workspace_roots"={"."="read",".codex"="none",".claude"="none",".git"="read"}},network={enabled=false}}`
const runnerWrite = `permissions.chat-write={filesystem={":minimal"="read",":workspace_roots"={"."="write",".codex"="none",".claude"="none",".git"="read"}},network={enabled=false}}`

// The runner has no login or user policy. Explicit command/exec bypasses
// Codex's model-facing execution-rule engine, not the native sandbox.
func sandboxRunner(ctx, startup context.Context, binary, dir string) (*conversation, error) {
	home, err := os.MkdirTemp("", "active-stack-codex-runner-")
	if err != nil {
		return nil, drivers.ErrSessionPolicy
	}
	clean := func() { _ = os.RemoveAll(home) }
	args := []string{"app-server", "--listen", "stdio://", "--disable", "hooks",
		"--disable", "plugins", "--disable", "shell_tool", "-c", "mcp_servers={}",
		"-c", "shell_environment_policy.inherit=\"core\"", "-c", `default_permissions="chat-read"`,
		"-c", runnerRead, "-c", runnerWrite}
	if runtime.GOOS == "windows" {
		args = append(args, "-c", "windows.sandbox=\"mxc\"")
	}
	runner, err := startProcess(ctx, binary, dir, sandboxEnvironment(os.Environ(), home), args, clean)
	if err != nil {
		clean()
		return nil, drivers.ErrSessionPolicy
	}
	if err := runner.handshake(startup, true); err != nil {
		_ = runner.Close()
		return nil, drivers.ErrSessionPolicy
	}
	if runtime.GOOS == "windows" {
		var ready struct{ Status string }
		if runner.request(startup, "windowsSandbox/readiness", map[string]any{}, &ready) != nil || ready.Status != "ready" {
			_ = runner.Close()
			return nil, drivers.ErrSessionPolicy
		}
	}
	return runner, nil
}

func sandboxEnvironment(env []string, home string) []string {
	out := []string{"CODEX_HOME=" + home}
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "PATH", "PATHEXT", "SYSTEMROOT", "WINDIR", "SYSTEMDRIVE", "COMSPEC",
			"HOME", "USERPROFILE", "LOCALAPPDATA", "APPDATA", "PROGRAMDATA",
			"TMP", "TEMP", "TMPDIR", "LANG", "LC_ALL", "TERM":
			out = append(out, entry)
		}
	}
	return out
}

func sandboxCommand(script string) []string {
	if runtime.GOOS == "windows" {
		root := os.Getenv("SystemRoot")
		if !filepath.IsAbs(root) {
			return nil
		}
		return []string{filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
			"-NoProfile", "-NonInteractive", "-Command", script}
	}
	return []string{"/bin/sh", "-c", script}
}
