package claude

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestConfiguredDefaultsFollowTheSettings(t *testing.T) {
	no := false
	models := []drivers.ModelOption{
		{ID: "opus", Resolved: "claude-opus-5-5", Label: "Opus 5.5", IsDefault: true},
		{ID: "haiku", Resolved: "claude-haiku-4-5", Label: "Haiku 4.5", SupportsEffort: &no},
	}
	user := userSettingsDir(t, `{"model":"haiku"}`)
	t.Setenv("CLAUDE_CONFIG_DIR", user)
	t.Setenv("ANTHROPIC_MODEL", "")
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(project, ".claude", "settings.local.json")
	if err := os.WriteFile(local, []byte(`{"model":"opus[1m]"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if label, effort := ConfiguredDefaults(project, false, models); label != "Haiku 4.5" || effort != "" {
		t.Errorf("user model: got %q %q", label, effort)
	}
	if label, effort := ConfiguredDefaults(project, true, models); label != "Opus 5.5" || effort != "medium" {
		t.Errorf("local model: got %q %q", label, effort)
	}
	if got := ConfiguredSource(project, false); got != SourceUser {
		t.Errorf("source without the local file = %q", got)
	}
	if got := ConfiguredSource(project, true); got != SourceLocal {
		t.Errorf("source with the local file = %q", got)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	if label, effort := ConfiguredDefaults("", false, models); label != "Opus 5.5" || effort != "medium" {
		t.Errorf("account default: got %q %q", label, effort)
	}
	if label, effort := ConfiguredDefaults("", false, nil); label != "" || effort != "" {
		t.Errorf("no models: got %q %q", label, effort)
	}
	t.Setenv("ANTHROPIC_MODEL", "claude-opus-5-5")
	if label, _ := ConfiguredDefaults("", false, models); label != "Opus 5.5" {
		t.Errorf("full id: got %q", label)
	}
	if got := ConfiguredSource(project, true); got != SourceEnv {
		t.Errorf("source with ANTHROPIC_MODEL = %q", got)
	}
	t.Setenv("ANTHROPIC_MODEL", "nonsense")
	if label, effort := ConfiguredDefaults("", false, models); label != "" || effort != "" {
		t.Errorf("unknown alias: got %q %q", label, effort)
	}
}

func TestModelOptionsMarkTheAccountDefault(t *testing.T) {
	got := modelOptions([]wireModel{
		{Value: "default", Resolved: "claude-opus-5-5"},
		{Value: "opus", Resolved: "claude-opus-5-5"},
		{Value: "haiku", Resolved: "claude-haiku-4-5"},
	})
	if len(got) != 2 || !got[0].IsDefault || got[1].IsDefault {
		t.Fatalf("options = %+v", got)
	}
}

// Each model gets its own configured default, as the person's settings give it.
func TestConfiguredEffortsPerModel(t *testing.T) {
	no := false
	models := []drivers.ModelOption{
		{ID: "sonnet", Resolved: "claude-sonnet-5-5", Label: "Sonnet 5.5", IsDefault: true},
		{ID: "claude-opus-4-8", Resolved: "claude-opus-4-8", Label: "Opus 4.8"},
		{ID: "haiku", Resolved: "claude-haiku-4-5", Label: "Haiku 4.5", SupportsEffort: &no},
	}
	t.Setenv("CLAUDE_CONFIG_DIR", userSettingsDir(t, `{"effortLevel":"medium","modelSettings":{"claude-opus-4-8":{"effortLevel":"high"}}}`))
	got := ConfiguredEfforts("", models)
	if got["sonnet"].Default != "medium" || len(got["sonnet"].Levels) != 5 {
		t.Errorf("sonnet = %+v", got["sonnet"])
	}
	if got["claude-opus-4-8"].Default != "high" {
		t.Errorf("opus 4.8 = %+v", got["claude-opus-4-8"])
	}
	if h := got["haiku"]; h.Default != "" || h.Levels == nil || len(h.Levels) != 0 {
		t.Errorf("haiku 4.5 = %+v", h)
	}
}
