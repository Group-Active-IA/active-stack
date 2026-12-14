package preferences

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
)

func claudeHome(t *testing.T, settings string) (home, path string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "") // never the real Claude settings
	path = filepath.Join(home, ".claude", "settings.json")
	if settings != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(settings), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return home, path
}

func read(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestSavingClaudeDefaultChangesOnlyTheModelOfClaudeSettings(t *testing.T) {
	original := "{\n  \"permissions\": {\n    \"allow\": [\"Bash(git status)\"]\n  },\n  \"model\": \"opus\",\n  \"theme\": \"dark\"\n}\n"
	home, path := claudeHome(t, original)
	ReportModels("claude", []string{"opus", "sonnet", "haiku"}, nil)
	t.Cleanup(func() { ReportModels("claude", nil, nil) })
	s := New(home, []string{"claude", "codex"})
	if got, err := s.Load(); err != nil || got.Model != "" {
		t.Fatalf("without an agent chosen the model is not Claude's: %+v, %v", got, err)
	}
	if err := s.Save(Values{Agent: "claude", Model: "haiku"}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != strings.Replace(original, `"opus"`, `"haiku"`, 1) {
		t.Fatalf("settings changed more than the model:\n%s", got)
	}
	if got, err := s.Load(); err != nil || got != (Values{Agent: "claude", Model: "haiku"}) {
		t.Fatalf("the screen does not show Claude's model: %+v, %v", got, err)
	}
	if stored := read(t, filepath.Join(home, ".active-stack", "gui-preferences.json")); strings.Contains(stored, "haiku") {
		t.Fatalf("the panel kept its own copy of the model: %s", stored)
	}
	points, err := backup.NewOperations(home).List()
	if err != nil || len(points) == 0 {
		t.Fatalf("no backup before changing Claude settings: %d, %v", len(points), err)
	}
}

func TestClaudeSettingsChangedOutsideThePanelShowInTheScreen(t *testing.T) {
	home, path := claudeHome(t, "{\n  \"model\": \"opus\"\n}\n")
	ReportModels("claude", []string{"opus", "sonnet"}, nil)
	t.Cleanup(func() { ReportModels("claude", nil, nil) })
	s := New(home, []string{"claude"})
	if err := s.Save(Values{Agent: "claude", Model: "opus"}); err != nil {
		t.Fatal(err)
	}
	// /model in Claude Code changes the same file.
	if err := os.WriteFile(path, []byte("{\n  \"model\": \"sonnet\"\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Load(); got.Model != "sonnet" {
		t.Fatalf("model = %q", got.Model)
	}
}

func TestClaudeDefaultIsAddedRemovedOrCreated(t *testing.T) {
	ReportModels("claude", []string{"opus", "sonnet"}, nil)
	t.Cleanup(func() { ReportModels("claude", nil, nil) })

	home, path := claudeHome(t, "{\n  \"theme\": \"dark\"\n}\n")
	s := New(home, []string{"claude"})
	if err := s.Save(Values{Agent: "claude", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "{\n  \"theme\": \"dark\",\n  \"model\": \"sonnet\"\n}\n" {
		t.Fatalf("added:\n%s", got)
	}
	// «Predeterminado» leaves the choice to Claude: the member goes away.
	if err := s.Save(Values{Agent: "claude"}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "{\n  \"theme\": \"dark\"\n}\n" {
		t.Fatalf("removed:\n%s", got)
	}

	empty, created := claudeHome(t, "")
	if err := New(empty, []string{"claude"}).Save(Values{Agent: "claude", Model: "opus"}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, created); got != "{\n  \"model\": \"opus\"\n}\n" {
		t.Fatalf("created:\n%s", got)
	}
}

func TestSwitchingToClaudeKeepsItsModelUntilThePersonChoosesDefault(t *testing.T) {
	ReportModels("claude", []string{"opus", "opusplan", "sonnet"}, nil)
	ReportModels("codex", []string{"gpt-5"}, nil)
	t.Cleanup(func() { ReportModels("claude", nil, nil); ReportModels("codex", nil, nil) })
	for _, model := range []string{"opus", "opusplan"} {
		original := "{\n  \"model\": \"" + model + "\"\n}\n"
		for _, from := range []Values{{}, {Agent: "codex"}} {
			home, path := claudeHome(t, original)
			s := New(home, []string{"claude", "codex"})
			if from != (Values{}) {
				if err := s.Save(from); err != nil {
					t.Fatal(err)
				}
			}
			// The screen shows no model when the agent changes: it sends "".
			if err := s.Save(Values{Agent: "claude"}); err != nil {
				t.Fatal(err)
			}
			if got := read(t, path); got != original {
				t.Fatalf("%s from %+v: saving removed the model:\n%s", model, from, got)
			}
			// Now the screen does show it, and «Predeterminado» is a real choice.
			if got, _ := s.Load(); got.Model != model {
				t.Fatalf("the screen does not show %s: %+v", model, got)
			}
			if err := s.Save(Values{Agent: "claude"}); err != nil {
				t.Fatal(err)
			}
			if got := read(t, path); got != "{}\n" && strings.Contains(got, "model") {
				t.Fatalf("«Predeterminado» did not remove the model:\n%s", got)
			}
		}
	}
}

func TestBrokenClaudeSettingsAreNotOverwritten(t *testing.T) {
	broken := "{ \"model\": \"opus\", oops }"
	home, path := claudeHome(t, broken)
	ReportModels("claude", []string{"opus", "sonnet"}, nil)
	t.Cleanup(func() { ReportModels("claude", nil, nil) })
	if err := New(home, []string{"claude"}).Save(Values{Agent: "claude", Model: "sonnet"}); err == nil {
		t.Fatal("a broken settings file was rewritten")
	}
	if got := read(t, path); got != broken {
		t.Fatalf("broken file changed: %s", got)
	}
}
