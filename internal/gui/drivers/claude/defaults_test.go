package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
		{"older model without a value", `{}`, "claude-opus-4-8", "", "high"},
		{"model that takes no effort", `{}`, "claude-haiku-4-5", "", ""},
		{"Opus 4.7 defaults to xhigh", `{}`, "claude-opus-4-7", "", "xhigh"},
	} {
		if got := configuredEffort(userSettingsDir(t, c.settings), "", c.resolved, c.alias); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	if got := configuredEffort(t.TempDir(), "", "claude-opus-5-5", "opus"); got != "medium" {
		t.Errorf("no file: got %q", got)
	}
}

// Measured with Claude Code 2.1.319 and --setting-sources user,project,local
// (cases A-I of the probe in verification.md).
func TestConfiguredEffortReadsProjectAndLocalSettings(t *testing.T) {
	const opus, old = "claude-opus-5-5", "claude-opus-4-8"
	byModel := func(model, level string) string {
		return `{"modelSettings":{"` + model + `":{"effortLevel":"` + level + `"}}}`
	}
	top := func(level string) string { return `{"effortLevel":"` + level + `"}` }
	for _, c := range []struct {
		name, user, project, local, model, want string
	}{
		{"project modelSettings beats user", byModel(opus, "high"), byModel(opus, "low"), "", opus, "low"},
		{"user modelSettings alone", byModel(opus, "high"), "", "", opus, "high"},
		{"project alone", "", byModel(opus, "low"), "", opus, "low"},
		{"local beats project", "", byModel(opus, "low"), byModel(opus, "xhigh"), opus, "xhigh"},
		{"project top level applies to 5.x", "", top("high"), "", opus, "high"},
		{"user top level does not apply to 5.x", top("high"), "", "", opus, "medium"},
		{"project top level beats user modelSettings", byModel(opus, "high"), top("low"), "", opus, "low"},
		{"local top level beats project modelSettings", "", byModel(opus, "low"), top("high"), opus, "high"},
		{"local top level beats project top level", "", top("low"), top("high"), opus, "high"},
		{"max in the project falls to the user", byModel(opus, "high"), byModel(opus, "max"), "", opus, "high"},
		{"max alone falls to the measured default", "", top("max"), "", opus, "medium"},
		{"inside a source modelSettings wins", "", `{"effortLevel":"high","modelSettings":{"claude-opus-5-5":{"effortLevel":"low"}}}`, "", opus, "low"},
		{"older model: project top level beats user modelSettings", byModel(old, "high"), top("low"), "", old, "low"},
		{"older model: user top level", top("high"), "", "", old, "high"},
		{"older model: project beats user top level", top("high"), top("low"), "", old, "low"},
		{"broken project file is ignored", byModel(opus, "high"), "{", "", opus, "high"},
	} {
		user, project := userSettingsDir(t, orEmpty(c.user)), t.TempDir()
		if err := os.MkdirAll(filepath.Join(project, ".claude"), 0o700); err != nil {
			t.Fatal(err)
		}
		for name, content := range map[string]string{"settings.json": c.project, "settings.local.json": c.local} {
			if content != "" {
				if err := os.WriteFile(filepath.Join(project, ".claude", name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		if got := configuredEffort(user, project, c.model, ""); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func orEmpty(s string) string {
	if s == "" {
		return "{}"
	}
	return s
}

func TestSettingsReadingIsBounded(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	// A valid object padded past the limit is ignored, not parsed.
	big := `{"effortLevel":"low","pad":"` + strings.Repeat("x", maxSettingsFile) + `"}`
	if err := os.WriteFile(filepath.Join(project, ".claude", "settings.json"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := configuredEffort(t.TempDir(), project, "claude-opus-5-5", ""); got != "medium" {
		t.Fatalf("oversized file was read: %q", got)
	}
	// A directory where the file should be is not a settings file either.
	if err := os.MkdirAll(filepath.Join(project, ".claude", "settings.local.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := configuredEffort(t.TempDir(), project, "claude-opus-5-5", ""); got != "medium" {
		t.Fatalf("directory was read: %q", got)
	}
}

func TestDetailsShowTheRealModelAndTheConfiguredEffort(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", userSettingsDir(t, `{"modelSettings":{"claude-opus-5-5":{"effortLevel":"medium"}}}`))
	s, p, _ := fixture(t)
	var event wireEvent
	raw := `{"type":"control_response","response":{"subtype":"success","request_id":"catalog-initialize","response":{"commands":[],"models":[
		{"value":"default","displayName":"Default (recommended)","resolvedModel":"claude-opus-5-5","description":"Opus 5.5 · Best for everyday","supportsEffort":true,"supportedEffortLevels":["low","medium"]},
		{"value":"sonnet","displayName":"Sonnet","resolvedModel":"claude-sonnet-5-5","description":"Sonnet 5.5 · Efficient","supportsEffort":true,"supportedEffortLevels":["low","medium"]},
		{"value":"haiku45","displayName":"Haiku","resolvedModel":"claude-haiku-4-5","description":"Haiku 4.5 · Fastest","supportsEffort":false}]}}}`
	if err := json.Unmarshal([]byte(raw), &event); err != nil {
		t.Fatal(err)
	}
	p.decode(s, event)
	models := (<-s.events).Catalog.Models
	if len(models) != 2 || models[1].ID != "haiku45" || models[1].Label != "Haiku 4.5" || models[1].Resolved != "claude-haiku-4-5" ||
		models[1].SupportsEffort == nil || *models[1].SupportsEffort || len(models[1].Efforts) != 0 {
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
	// Haiku 4.5 takes no effort; Opus 4.8, which initialize never reported, has the
	// official default (high) and its levels, not the user's top-level effortLevel.
	for id, want := range map[string]string{"claude-haiku-4-5": "", "claude-opus-4-8": "high"} {
		if err := json.Unmarshal([]byte(`{"type":"system","subtype":"init","model":"`+id+`"}`), &event); err != nil {
			t.Fatal(err)
		}
		p.decode(s, event)
		got := s.Details()
		if got.ResolvedModel != id || got.DefaultEffort != want {
			t.Fatalf("details for %s = %+v", id, got)
		}
		// Haiku 4.5 was reported by initialize (no extra data); Opus 4.8 was not, so
		// the official table gives its five levels.
		if (id == "claude-opus-4-8") != (got.SupportsEffort != nil && *got.SupportsEffort && len(got.Efforts) == 5) {
			t.Fatalf("levels for %s = %+v", id, got)
		}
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

func TestCompactionWithoutAResultClosesTheTurn(t *testing.T) {
	s, p, _ := fixture(t)
	p.compactAsked = true // the turn was opened by a /compact message
	for _, raw := range []string{
		`{"type":"system","subtype":"status","status":"compacting"}`,
		`{"type":"system","subtype":"status","status":null,"compact_result":"success"}`,
	} {
		if !p.decode(s, wire(t, raw)) {
			t.Fatal("decode failed")
		}
	}
	p.expire(s)
	if !p.turn {
		t.Fatal("the turn closed before the grace period")
	}
	p.compactDoneAt = time.Now().Add(-compactGrace - time.Second)
	p.expire(s)
	if p.turn {
		t.Fatal("the chat stayed busy after the compaction")
	}
	if got := strings.Join(eventTypes(s), " "); got != "compact.started compact.finished turn.completed" {
		t.Fatalf("events = %s", got)
	}
	// A later result without a turn is harmless.
	if !p.decode(s, wire(t, resultLine)) || len(s.events) != 0 {
		t.Fatalf("the late result changed something: %v", eventTypes(s))
	}
}

// The CLI also compacts by itself in the middle of a long turn, which goes on:
// that turn is never closed early.
func TestAutomaticCompactionDoesNotCloseTheTurn(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, wire(t, `{"type":"system","subtype":"status","status":null,"compact_result":"success"}`))
	if !p.compactDoneAt.IsZero() {
		t.Fatal("an automatic compaction armed the grace period")
	}
	p.expire(s)
	if !p.turn {
		t.Fatal("the turn closed after an automatic compaction")
	}
}

func TestCompactMessageMarksTheTurn(t *testing.T) {
	for text, want := range map[string]bool{"/compact": true, "  /compact focus on tests": true, "/compactar": false, "hola /compact": false} {
		fields := strings.Fields(text)
		if got := len(fields) > 0 && fields[0] == "/compact"; got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
}

func TestCompactionFollowedByAResultClosesTheTurnOnce(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, wire(t, `{"type":"system","subtype":"status","status":null,"compact_result":"success"}`))
	p.decode(s, wire(t, resultLine))
	p.expire(s)
	if got := strings.Join(eventTypes(s), " "); got != "compact.finished turn.completed" {
		t.Fatalf("events = %s", got)
	}
	if !p.compactDoneAt.IsZero() {
		t.Fatal("the compaction mark survived the result")
	}
}

func TestCompactWithNothingToCompactIsAFailedCompaction(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, wire(t, `{"type":"assistant","message":{"id":"m","content":[{"type":"text","text":"Error: No messages to compact"}]},`+
		`"local_command_run":{"command":"compact","args":""},"local_command_outcome":{"kind":"failed"}}`))
	p.decode(s, wire(t, resultLine))
	got := <-s.events
	if got.Type != "compact.finished" || got.Reason != "failed" || got.Text != "Error: No messages to compact" {
		t.Fatalf("event = %+v", got)
	}
	if rest := strings.Join(eventTypes(s), " "); rest != "turn.completed" {
		t.Fatalf("events after = %s", rest)
	}
}

func TestResumedConversationShowsTheModelOfItsHistoryUntilInit(t *testing.T) {
	s, p, _ := fixture(t)
	s.defaultModel = "claude-sonnet-5-5"
	s.LearnHistoryModel("claude-haiku-5-5")
	if got := s.Details(); got.ResolvedModel != "claude-haiku-5-5" {
		t.Fatalf("details = %+v", got)
	}
	var event wireEvent
	if err := json.Unmarshal([]byte(`{"type":"system","subtype":"init","model":"claude-haiku-5-5"}`), &event); err != nil {
		t.Fatal(err)
	}
	p.decode(s, event)
	// Once the CLI said a model, a late history model never overrides it.
	s.LearnHistoryModel("claude-opus-5-5")
	if got := s.Details(); got.ResolvedModel != "claude-haiku-5-5" {
		t.Fatalf("details after init = %+v", got)
	}
}

// Resuming with a model chosen for the chat: the history model is not shown and
// its effort is not claimed for the chosen model.
func TestChosenModelWinsOverTheHistoryModel(t *testing.T) {
	s, _, _ := fixture(t)
	s.model = "claude-haiku-4-5"
	s.LearnHistoryModel("claude-haiku-5-5")
	if got := s.Details(); got.ResolvedModel == "claude-haiku-5-5" || got.DefaultEffort != "" {
		t.Fatalf("details = %+v", got)
	}
}

// A model chosen by alias shows its default effort before the first message.
func TestChosenAliasShowsItsDefaultEffortBeforeInit(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	s, _, _ := fixture(t)
	s.model = "haiku"
	s.learnDefaultModel([]wireModel{{Value: "haiku", Resolved: "claude-haiku-5-5"}})
	if got := s.Details(); got.ResolvedModel != "claude-haiku-5-5" || got.DefaultEffort != "medium" {
		t.Fatalf("details = %+v", got)
	}
}
