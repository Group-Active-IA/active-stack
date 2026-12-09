package claude

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestStartPolicyFollowsTheProfile(t *testing.T) {
	previous := managedSettingsFunc
	managedSettingsFunc = func() []string { return nil }
	t.Cleanup(func() { managedSettingsFunc = previous })

	mode := func(m string) string { return `{"permissions":{"defaultMode":"` + m + `"}}` }
	cases := []struct {
		name, user, project, local, want string
	}{
		{name: "no settings", want: "manual"},
		{name: "bypass profile", user: mode("bypassPermissions"), want: "bypassPermissions"},
		{name: "accept edits", user: mode("acceptEdits"), want: "acceptEdits"},
		{name: "default is manual", user: mode("default"), want: "manual"},
		{name: "unknown mode", user: mode("dontAsk"), want: "manual"},
		{name: "unreadable settings", user: `{`, want: "manual"},
		{name: "a project cannot widen", project: mode("bypassPermissions"), want: "manual"},
		{name: "local file cannot widen", local: mode("bypassPermissions"), want: "manual"},
		{name: "a project can restrict", user: mode("bypassPermissions"), project: mode("plan"), want: "plan"},
		{name: "a project cannot loosen plan", user: mode("plan"), project: mode("default"), want: "plan"},
		{name: "a broken project file keeps plan", user: mode("plan"), project: `{`, want: "plan"},
		{name: "a broken local file keeps plan", user: mode("acceptEdits"), project: mode("plan"), local: `{`, want: "plan"},
		{name: "project can disable bypass", user: mode("bypassPermissions"),
			project: `{"permissions":{"disableBypassPermissionsMode":"disable"}}`, want: "manual"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home, dir := t.TempDir(), t.TempDir()
			if c.user != "" {
				writeSettings(t, home, "settings.json", c.user)
			}
			if c.project != "" {
				writeSettings(t, dir, "settings.json", c.project)
			}
			if c.local != "" {
				writeSettings(t, dir, "settings.local.json", c.local)
			}
			if got := startPolicy(home, dir).mode; got != c.want {
				t.Fatalf("mode = %q, want %q", got, c.want)
			}
		})
	}
}

func TestPersonalEditAskRulesKeepAsking(t *testing.T) {
	previous := managedSettingsFunc
	managedSettingsFunc = func() []string { return nil }
	t.Cleanup(func() { managedSettingsFunc = previous })
	home, dir := t.TempDir(), t.TempDir()
	writeSettings(t, home, "settings.json", `{"permissions":{"ask":["Bash(git push:*)"]}}`)
	if startPolicy(home, dir).asksForFiles {
		t.Fatal("a Bash rule must not force file prompts")
	}
	writeSettings(t, dir, "settings.json", `{"permissions":{"ask":["Edit(src/**)"]}}`)
	if !startPolicy(home, dir).asksForFiles {
		t.Fatal("the person's Edit rule must keep asking")
	}
}

func TestModeDecidesWhetherFileChangesAsk(t *testing.T) {
	cases := []struct {
		mode string
		auto bool
	}{
		{"manual", false}, {"plan", false}, {"acceptEdits", true}, {"auto", true}, {"bypassPermissions", true},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			s, p, file := fixture(t)
			s.mode = c.mode
			if !p.decode(s, editRequest(t, "one", file)) {
				t.Fatal("request ended the session")
			}
			if c.auto {
				expectDecision(t, s, drivers.Allow)
				if len(s.events) != 0 {
					t.Fatal("the person was asked")
				}
				return
			}
			if len(s.write) != 0 || (<-s.events).Type != "approval.requested" {
				t.Fatal("the person was not asked")
			}
		})
	}
}

func TestAutomaticChangesStayInsideTheProject(t *testing.T) {
	s, p, _ := fixture(t)
	s.mode = "bypassPermissions"
	outside := filepath.Join(t.TempDir(), "other.md")
	if err := os.WriteFile(outside, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	p.decode(s, editRequest(t, "outside", outside))
	expectDecision(t, s, drivers.Deny)
}

func TestProtectedPathsStillAsk(t *testing.T) {
	s, p, _ := fixture(t)
	s.mode = "bypassPermissions"
	hook := filepath.Join(s.directory, ".claude", "settings.json")
	writeSettings(t, s.directory, "settings.json", "original")
	p.decode(s, editRequest(t, "hook", hook))
	if len(s.write) != 0 || (<-s.events).Type != "approval.requested" {
		t.Fatal("the agent's own settings must not change without asking")
	}
}

func TestPersonalAskRuleWinsOverTheMode(t *testing.T) {
	s, p, file := fixture(t)
	s.mode, s.asksForFiles = "bypassPermissions", true
	p.decode(s, editRequest(t, "one", file))
	if len(s.write) != 0 || (<-s.events).Type != "approval.requested" {
		t.Fatal("the person's own rule was skipped")
	}
}

func TestLongAutomaticSessionsDoNotEnd(t *testing.T) {
	s, p, file := fixture(t)
	s.mode = "bypassPermissions"
	for i := range 400 {
		if !p.decode(s, editRequest(t, "edit-"+string(rune('a'+i%26))+filepath.Base(t.TempDir()), file)) {
			t.Fatalf("session ended at edit %d", i)
		}
		<-s.write
	}
}

// No mode approves on its own what the review refuses or must show: credentials,
// Git and agent settings, and files that run code.
func TestSensitiveFilesAreNeverApprovedAutomatically(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{".env", "api/.env.local", ".ssh/id_rsa", ".codex/config.toml",
		".vscode/tasks.json", ".github/workflows/ci.yml", ".mcp.json", ".git/config", ".claude/settings.json"} {
		if unprotectedProjectFile(dir, path) {
			t.Errorf("%s was approved automatically", path)
		}
	}
	if !unprotectedProjectFile(dir, "src/main.go") {
		t.Fatal("an ordinary project file must still go through")
	}
}
