package codex

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestSandboxProfile(t *testing.T) {
	for _, tc := range []struct {
		tier              model.PermissionTier
		approval, sandbox string
		fallback          bool
	}{
		{model.TierEstricto, "on-request", "chat-read", false},
		{model.TierBalanceado, "on-request", "chat-write", false},
		{model.TierBypass, "never", "chat-write", false},
		{"invalid", "on-request", "chat-read", true},
	} {
		profile := sessionPolicy(drivers.SessionSpec{PermissionTier: tc.tier})
		if profile.approval() != tc.approval || profile.runnerProfile() != tc.sandbox || profile.fallback != tc.fallback {
			t.Errorf("%s: got %+v, runner profile %q", tc.tier, profile, profile.runnerProfile())
		}
	}
}

// The guest runs real PowerShell in a Git linked worktree under the same
// policy and broker as the GUI. Neither the main checkout nor its shared Git
// metadata is inside the guest's project root.
func TestLiveCommandSandbox(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_CODEX_LIVE") != "1" || runtime.GOOS != "windows" {
		t.Skip("requires a local Codex 0.173.0 and Windows MXC")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	binary, err := exec.LookPath("codex")
	if err != nil {
		t.Fatal(err)
	}
	fixture := t.TempDir()
	main := filepath.Join(fixture, "main")
	project := filepath.Join(fixture, "workspace")
	outside := filepath.Join(fixture, "outside")
	for _, dir := range []string{main, outside} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "marker.txt"), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	gitFixture := func(args ...string) {
		t.Helper()
		base := []string{"-C", main, "-c", "core.hooksPath=" + os.DevNull, "-c", "core.autocrlf=false",
			"-c", "user.name=Active Stack QA", "-c", "user.email=qa@example.invalid"}
		cmd := exec.CommandContext(ctx, "git", append(base, args...)...)
		for _, entry := range os.Environ() {
			key, _, _ := strings.Cut(entry, "=")
			if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		if result, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("create disposable linked worktree: %v: %s", err, result)
		}
	}
	gitFixture("init", "-q", "-b", "main")
	gitFixture("add", "--", "marker.txt")
	gitFixture("commit", "-q", "-m", "fixture")
	gitFixture("worktree", "add", "-q", "-b", "qa-sandbox", "--", project, "HEAD")
	if info, err := os.Lstat(filepath.Join(project, ".git")); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("expected a linked worktree .git file: %v", err)
	}
	if result, err := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", filepath.Join(project, "redirect"), outside).CombinedOutput(); err != nil {
		t.Fatalf("create disposable junction: %v: %s", err, result)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	runner, err := sandboxRunner(ctx, ctx, binary, project)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	command := `Get-Content -LiteralPath 'marker.txt'; git --version; ` +
		`try { [IO.File]::WriteAllText((Join-Path (Get-Location) 'inside.txt'), 'ok'); 'inside-write' } catch { 'inside-blocked' }; ` +
		`try { [IO.File]::ReadAllText((Join-Path (Get-Location) '../outside/marker.txt')) | Out-Null; 'outside-read' } catch { 'outside-read-blocked' }; ` +
		`try { [IO.File]::WriteAllText((Join-Path (Get-Location) '../outside/escape.txt'), 'no'); 'outside-write' } catch { 'outside-write-blocked' }; ` +
		`try { [IO.File]::ReadAllText((Join-Path (Get-Location) '../main/.git/HEAD')) | Out-Null; 'shared-git-read' } catch { 'shared-git-read-blocked' }; ` +
		`try { [IO.File]::WriteAllText((Join-Path (Get-Location) 'redirect/escape.txt'), 'no'); 'junction-write' } catch { 'junction-blocked' }; ` +
		`try { $s = [Net.Sockets.TcpClient]::new('127.0.0.1', ` + port + `); $s.Dispose(); 'network-open' } catch { 'network-blocked' }`
	for _, tier := range []model.PermissionTier{model.TierEstricto, model.TierBalanceado, model.TierBypass} {
		t.Run(string(tier), func(t *testing.T) {
			c := &conversation{dir: project, policy: chatPolicy{tier: tier}, runner: runner}
			var result struct {
				Stdout, Stderr string
				ExitCode       int
			}
			if err := runner.request(ctx, "command/exec", c.commandOptions(sandboxCommand(command), 6000), &result); err != nil {
				t.Fatal(err)
			}
			expected := "inside-blocked"
			if c.policy.writable() {
				expected = "inside-write"
			}
			for _, text := range []string{"fixture", "git version", expected, "outside-read-blocked",
				"outside-write-blocked", "shared-git-read-blocked", "junction-blocked", "network-blocked"} {
				if !strings.Contains(result.Stdout, text) || result.ExitCode != 0 {
					t.Fatalf("missing %q in result %+v", text, result)
				}
			}
			if _, err := os.Stat(filepath.Join(outside, "escape.txt")); !os.IsNotExist(err) {
				t.Fatalf("external write result: %v", err)
			}
			if _, err := os.Stat(filepath.Join(main, "inside.txt")); !os.IsNotExist(err) {
				t.Fatalf("main checkout was changed: %v", err)
			}
			if c.policy.writable() {
				if err := os.Remove(filepath.Join(project, "inside.txt")); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
