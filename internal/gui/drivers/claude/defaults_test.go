package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func userSettingsDir(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// The precedence was measured against Claude Code 2.1.319 with a mock API.
func TestConfiguredEffortFollowsWhatTheCLIApplies(t *testing.T) {
	for _, c := range []struct {
		name, settings, resolved, alias, want string
	}{
		{"modelSettings by id wins", `{"effortLevel":"high","modelSettings":{"claude-opus-5-5":{"effortLevel":"low"}}}`, "claude-opus-5-5", "", "low"},
		{"modelSettings by alias", `{"modelSettings":{"opus":{"effortLevel":"xhigh"}}}`, "claude-opus-5-5", "opus", "xhigh"},
		{"top level ignored by 5.x models", `{"effortLevel":"high"}`, "claude-opus-5-5", "", "medium"},
		{"top level applies to older models", `{"effortLevel":"low"}`, "claude-opus-4-8", "", "low"},
		{"max is ignored by the CLI", `{"modelSettings":{"claude-opus-5-5":{"effortLevel":"max"}}}`, "claude-opus-5-5", "", "medium"},
		{"another model's value is not used", `{"modelSettings":{"claude-opus-4-8":{"effortLevel":"high"}}}`, "claude-opus-5-5", "", "medium"},
		{"unknown level", `{"modelSettings":{"opus":{"effortLevel":"turbo"}}}`, "claude-opus-5-5", "opus", "medium"},
		{"broken file", `{`, "claude-opus-5-5", "", "medium"},
		{"older model without a value", `{}`, "claude-opus-4-8", "", ""},
	} {
		if got := configuredEffort(userSettingsDir(t, c.settings), c.resolved, c.alias); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	if got := configuredEffort(t.TempDir(), "claude-opus-5-5", "opus"); got != "medium" {
		t.Errorf("no file: got %q", got)
	}
}

func TestDetailsShowTheRealModelAndTheConfiguredEffort(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", userSettingsDir(t, `{"modelSettings":{"claude-opus-5-5":{"effortLevel":"medium"}}}`))
	s, p, _ := fixture(t)
	var event wireEvent
	raw := `{"type":"control_response","response":{"subtype":"success","request_id":"catalog-initialize","response":{"commands":[],"models":[
		{"value":"default","displayName":"Default (recommended)","resolvedModel":"claude-opus-5-5","description":"Opus 5.5 · Best for everyday","supportsEffort":true,"supportedEffortLevels":["low","medium"]},
		{"value":"haiku45","displayName":"Haiku","resolvedModel":"claude-haiku-4-5","description":"Haiku 4.5 · Fastest","supportsEffort":false}]}}}`
	if err := json.Unmarshal([]byte(raw), &event); err != nil {
		t.Fatal(err)
	}
	p.decode(s, event)
	models := (<-s.events).Catalog.Models
	if len(models) != 1 || models[0].ID != "haiku45" || models[0].Label != "Haiku 4.5" || models[0].Resolved != "claude-haiku-4-5" ||
		models[0].SupportsEffort == nil || *models[0].SupportsEffort || len(models[0].Efforts) != 0 {
		t.Fatalf("models = %+v", models)
	}
	// Nothing chosen: the model is the one "default" stands for, before any message.
	if got := s.Details(); got.Model != "" || got.ResolvedModel != "claude-opus-5-5" || got.DefaultEffort != "medium" || got.Effort != "" {
		t.Fatalf("details = %+v", got)
	}
	// The init message reports the model really in use.
	if err := json.Unmarshal([]byte(`{"type":"system","subtype":"init","model":"claude-sonnet-5-5"}`), &event); err != nil {
		t.Fatal(err)
	}
	p.decode(s, event)
	if got := s.Details(); got.ResolvedModel != "claude-sonnet-5-5" || got.DefaultEffort != "medium" {
		t.Fatalf("details after init = %+v", got)
	}
}

func TestEffortLevelsComeFromTheModel(t *testing.T) {
	var event wireEvent
	raw := `{"type":"control_response","response":{"subtype":"success","request_id":"catalog-initialize","response":{"commands":[],"models":[
		{"value":"sonnet","displayName":"Sonnet","description":"Sonnet 5.5 · Efficient","supportsEffort":true,"supportedEffortLevels":["low","medium","high"]}]}}}`
	if err := json.Unmarshal([]byte(raw), &event); err != nil {
		t.Fatal(err)
	}
	got := modelOptions(event.Response.Body.Models)
	if len(got) != 1 || len(got[0].Efforts) != 3 || got[0].Efforts[2].ID != "high" || got[0].Label != "Sonnet 5.5" {
		t.Fatalf("models = %+v", got)
	}
}

func TestConfigureGoesBackToTheDefault(t *testing.T) {
	s := configurable(t)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	seen := make(chan map[string]any, 4)
	answerLikeTheCLI(t, s, "success", seen)
	if err := s.Configure(context.Background(), drivers.ModelSelection{Model: drivers.DefaultChoice, Effort: drivers.DefaultChoice}); err != nil {
		t.Fatal(err)
	}
	first, second := <-seen, <-seen
	settings := first["settings"].(map[string]any)
	if value, present := settings["effortLevel"]; !present || value != nil || first["subtype"] != "apply_flag_settings" {
		t.Fatalf("effort request = %v", first)
	}
	if second["subtype"] != "set_model" || second["model"] != "default" {
		t.Fatalf("model request = %v", second)
	}
	if got := s.Details(); got.Model != "" || got.Effort != "" {
		t.Fatalf("details = %+v", got)
	}
}

func TestSetModelAnswerNamesTheModelInUse(t *testing.T) {
	s := configurable(t)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	reply := make(chan error, 1)
	s.waiters["config-1"] = reply
	var event wireEvent
	if err := json.Unmarshal([]byte(`{"type":"control_response","response":{"subtype":"success","request_id":"config-1","response":{"model":"claude-opus-5-5"}}}`), &event); err != nil {
		t.Fatal(err)
	}
	s.answered(event)
	if err := <-reply; err != nil {
		t.Fatal(err)
	}
	if got := s.Details(); got.ResolvedModel != "claude-opus-5-5" {
		t.Fatalf("details = %+v", got)
	}
}

func TestCompactionEvents(t *testing.T) {
	s, p, _ := fixture(t)
	for _, raw := range []string{
		`{"type":"system","subtype":"status","status":"compacting"}`,
		`{"type":"system","subtype":"status","status":null,"compact_result":"failed","compact_error":"Not enough messages to compact."}`,
		`{"type":"system","subtype":"status","status":null}`,
	} {
		var event wireEvent
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatal(err)
		}
		if !p.decode(s, event) {
			t.Fatal("decode failed")
		}
	}
	started, finished := <-s.events, <-s.events
	if started.Type != "compact.started" || finished.Type != "compact.finished" || finished.Reason != "failed" ||
		finished.Text != "Not enough messages to compact." {
		t.Fatalf("events = %+v, %+v", started, finished)
	}
	select {
	case extra := <-s.events:
		t.Fatalf("unexpected event %+v", extra)
	default:
	}
}

// Attachments are announced as sent to Anthropic only after the sign-in was
// verified; without that check the provider stays unknown.
func TestDetailsNameTheProviderOnlyWhenVerified(t *testing.T) {
	s, _, _ := fixture(t)
	if got := s.Details().Provider; got != "" {
		t.Fatalf("unverified provider = %q", got)
	}
	s.provider = providerAnthropic
	if got := s.Details().Provider; got != "Anthropic" {
		t.Fatalf("verified provider = %q", got)
	}
}
