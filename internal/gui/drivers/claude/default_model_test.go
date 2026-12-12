package claude

import (
	"os"
	"path/filepath"
	"testing"
)

func writeModelSettings(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// chatWith builds a conversation as if initialize had reported the aliases.
func chatWith(t *testing.T, user, project, local string, hooks bool) *conversation {
	t.Helper()
	cfg, proj := t.TempDir(), t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	t.Setenv("ANTHROPIC_MODEL", "")
	if user != "" {
		writeModelSettings(t, cfg, "settings.json", user)
	}
	if project != "" {
		writeModelSettings(t, filepath.Join(proj, ".claude"), "settings.json", project)
	}
	if local != "" {
		writeModelSettings(t, filepath.Join(proj, ".claude"), "settings.local.json", local)
	}
	return &conversation{
		directory: proj, hooks: hooks, defaultModel: "claude-opus-5-5",
		aliasOf: map[string]string{
			"opus": "claude-opus-5-5", "sonnet": "claude-sonnet-5-5", "haiku": "claude-haiku-5-5",
			"haiku45": "claude-haiku-4-5",
		},
	}
}

func TestDetailsShowTheConfiguredModelBeforeTheFirstTurn(t *testing.T) {
	for _, c := range []struct {
		name                 string
		user, project, local string
		hooks                bool
		env, want            string
	}{
		{"user model", `{"model":"sonnet"}`, "", "", false, "", "claude-sonnet-5-5"},
		{"project beats user", `{"model":"opus"}`, `{"model":"haiku"}`, "", false, "", "claude-haiku-5-5"},
		{"local ignored without hooks", "", `{"model":"sonnet"}`, `{"model":"haiku"}`, false, "", "claude-sonnet-5-5"},
		{"local beats project with hooks", "", `{"model":"sonnet"}`, `{"model":"haiku"}`, true, "", "claude-haiku-5-5"},
		{"env beats everything", `{"model":"opus"}`, `{"model":"sonnet"}`, `{"model":"sonnet"}`, true, "haiku", "claude-haiku-5-5"},
		{"1m suffix uses the alias", `{"model":"sonnet[1m]"}`, "", "", false, "", "claude-sonnet-5-5"},
		{"full id as is", `{"model":"claude-opus-4-8"}`, "", "", false, "", "claude-opus-4-8"},
		{"unknown alias falls back", `{"model":"mystery"}`, "", "", false, "", "claude-opus-5-5"},
		{"broken json falls back", `{`, "", "", false, "", "claude-opus-5-5"},
		{"nothing configured", "", "", "", false, "", "claude-opus-5-5"},
	} {
		s := chatWith(t, c.user, c.project, c.local, c.hooks)
		if c.env != "" {
			t.Setenv("ANTHROPIC_MODEL", c.env)
		}
		if got := s.Details().ResolvedModel; got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestDetailsIgnoreConfigurationWhenTheModelIsKnown(t *testing.T) {
	s := chatWith(t, `{"model":"haiku"}`, "", "", false)
	s.resolved = "claude-sonnet-5-5"
	if got := s.Details().ResolvedModel; got != "claude-sonnet-5-5" {
		t.Errorf("resolved: got %q", got)
	}
	s = chatWith(t, `{"model":"haiku"}`, "", "", false)
	s.model = "opus"
	if got := s.Details().ResolvedModel; got != "claude-opus-5-5" {
		t.Errorf("chosen: got %q", got)
	}
}

func TestDefaultEffortFollowsTheConfiguredModel(t *testing.T) {
	s := chatWith(t, `{"model":"haiku45"}`, "", "", false)
	s.aliasOf["haiku45"] = "claude-haiku-4-5"
	d := s.Details()
	if d.ResolvedModel != "claude-haiku-4-5" || d.DefaultEffort != "" {
		t.Errorf("Haiku 4.5 takes no effort: %+v", d)
	}
	s = chatWith(t, `{"model":"opus"}`, "", "", false)
	if d := s.Details(); d.DefaultEffort != "medium" {
		t.Errorf("Opus 5.5: %+v", d)
	}
}

// With a model and an effort chosen, the details still say what "Default" is.
func TestDetailsNameTheDefaultWhileAnotherIsChosen(t *testing.T) {
	s := chatWith(t, `{"model":"haiku"}`, "", "", false)
	s.model, s.effort = "opus", "high"
	d := s.Details()
	if d.DefaultModel != "claude-haiku-5-5" || d.DefaultEffort != "medium" || d.Effort != "high" {
		t.Errorf("chosen: %+v", d)
	}
	s = chatWith(t, `{"model":"haiku"}`, "", "", false)
	if d := s.Details(); d.DefaultModel != "" {
		t.Errorf("nothing chosen: %+v", d)
	}
}
