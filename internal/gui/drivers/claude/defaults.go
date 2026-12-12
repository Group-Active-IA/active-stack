package claude

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

// ConfiguredDefaults says what Claude Code will use in a chat that is not open
// yet, from the same files the chat reads: the model label ("Opus 5.5") and the
// effort level. Either is "" when it cannot be told (no models discovered yet, or
// a model that takes no effort). models is what DiscoverModels returned.
func ConfiguredDefaults(project string, local bool, models []drivers.ModelOption) (label, effort string) {
	label, effort, _ = configuredDefaults(project, local, models)
	return label, effort
}

// ConfiguredModelID is the ID, in the list, of the model a chat not yet open
// will use, or "" when it cannot be told.
func ConfiguredModelID(project string, local bool, models []drivers.ModelOption) string {
	_, _, id := configuredDefaults(project, local, models)
	return id
}

func configuredDefaults(project string, local bool, models []drivers.ModelOption) (label, effort, id string) {
	dir := claudeConfigDir()
	alias := configuredModel(dir, project, local)
	base := strings.TrimSuffix(alias, "[1m]")
	var chosen *drivers.ModelOption
	for i, m := range models {
		matches := alias != "" && (m.ID == alias || m.ID == base || (m.Resolved != "" && m.Resolved == base))
		if matches || (alias == "" && m.IsDefault) {
			chosen = &models[i]
			break
		}
	}
	resolved := ""
	switch {
	case chosen != nil:
		label = chosen.Label
		if label == "" {
			label = chosen.Name
		}
		resolved, alias, id = chosen.Resolved, chosen.ID, chosen.ID
	case strings.HasPrefix(base, "claude-"):
		// A full id the list does not know: show it as written.
		label, resolved = base, base
	default:
		// Unknown alias, or no default reported yet: nothing reliable to say.
		return "", "", ""
	}
	if chosen != nil && chosen.SupportsEffort != nil && !*chosen.SupportsEffort {
		return label, "", id
	}
	return label, configuredEffort(dir, project, resolved, alias), id
}

// configuredEffort reads, read-only, the effort the person configured for
// Claude, to show it as "Default (…)". The chat runs the CLI with
// --setting-sources user,project,local, so the three files count: the user's
// (in dir), and the project's .claude/settings.json and .claude/settings.local.json
// in project. It never returns file content: only one level, or "" when nothing
// applies. Claude decides anyway.
//
// Precedence as measured with Claude Code 2.1.319 (mock API, one request each,
// also with the project files; see verification.md of gui-pendientes-chat):
//   - sources first: local beats project, project beats user. A top-level
//     effortLevel of a stronger source beats modelSettings of a weaker one.
//   - inside one source, modelSettings[<model>].effortLevel wins over the
//     top-level effortLevel; the model is keyed by the resolved id
//     ("claude-opus-5-5") or by the alias ("opus").
//   - "max" is ignored by the CLI, so the next source (or the default) applies.
//   - the user's top-level effortLevel applied to claude-opus-4-8 but not to
//     the 5.x models; the project's and the local one apply to every model.
//   - without a value of their own, Opus, Sonnet and Haiku 5.5 sent "medium",
//     Opus 4.8 "high" and Haiku 4.5 none (also with no settings file). The CLI
//     reports no default effort, so the default comes from the official table of
//     effort_table.go, which these measurements agree with; models the table does
//     not know keep the measured "medium" when they are 5.x.
func configuredEffort(dir, project, resolved, alias string) string {
	major, versioned := modelMajor(resolved)
	fallback := ""
	if spec, known := effortForAny(resolved, alias); known {
		if spec.supports {
			fallback = spec.def
		}
	} else if versioned && major >= 5 {
		fallback = cliDefaultEffort
	}
	sources := []struct {
		path     string
		topLevel bool
	}{
		{filepath.Join(project, ".claude", "settings.local.json"), true},
		{filepath.Join(project, ".claude", "settings.json"), true},
		{filepath.Join(dir, "settings.json"), versioned && major < 5},
	}
	if project == "" {
		sources = sources[2:]
	}
	usable := func(level string) string {
		if level != "max" && slices.Contains(preferences.Efforts("claude"), level) {
			return level
		}
		return ""
	}
	for _, source := range sources {
		settings := readSettings(source.path)
		for _, key := range []string{resolved, alias} {
			if key == "" {
				continue
			}
			if level := usable(settings.ModelSettings[key].EffortLevel); level != "" {
				return level
			}
		}
		if source.topLevel {
			if level := usable(settings.EffortLevel); level != "" {
				return level
			}
		}
	}
	return fallback
}

type effortSettings struct {
	Model         string `json:"model"`
	EffortLevel   string `json:"effortLevel"`
	ModelSettings map[string]struct {
		EffortLevel string `json:"effortLevel"`
	} `json:"modelSettings"`
}

// readSettings reads one settings file with a size limit: the project's files
// are not trusted, so a device, a huge file or broken JSON counts as absent.
func readSettings(path string) (settings effortSettings) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() > maxSettingsFile {
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSettingsFile+1))
	if err != nil || len(data) > maxSettingsFile {
		return
	}
	if json.Unmarshal(data, &settings) != nil {
		return effortSettings{}
	}
	return
}

// cliDefaultEffort is what Claude Code 2.1.319 applied to 5.x models when
// nothing was configured for them.
const cliDefaultEffort = "medium"

var modelVersion = regexp.MustCompile(`^claude-[a-z]+-(\d+)(?:-\d+)?`)

// modelMajor is the major version of an id such as "claude-opus-4-8".
func modelMajor(id string) (int, bool) {
	match := modelVersion.FindStringSubmatch(strings.TrimSuffix(id, "[1m]"))
	if match == nil {
		return 0, false
	}
	n, err := strconv.Atoi(match[1])
	return n, err == nil
}

// claudeConfigDir is where the CLI keeps the user's settings.
func claudeConfigDir() string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude")
}

// effortCache avoids reading the file on every poll of the chat.
type effortCache struct {
	mu    sync.Mutex
	at    time.Time
	key   string
	value string
}

func (c *effortCache) get(project, resolved, alias string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := project + "|" + resolved + "|" + alias
	if key == c.key && time.Since(c.at) < 5*time.Second {
		return c.value
	}
	dir := claudeConfigDir()
	c.value = ""
	if dir != "" {
		c.value = configuredEffort(dir, project, resolved, alias)
	}
	c.key, c.at = key, time.Now()
	return c.value
}

// configuredModel is the model Claude Code will use at the first turn when the
// person did not pick one in the chat: ANTHROPIC_MODEL, then the local, project
// and user settings, as the CLI resolves them. The local file counts only when
// the session loads it (hooks), like --setting-sources in buildArguments. The
// "default" alias of initialize ignores all of this, so it is not enough.
// It returns "" when nothing valid is configured.
func configuredModel(dir, project string, local bool) string {
	model, _ := configuredModelSource(dir, project, local)
	return model
}

// Where the configured model comes from: the environment variable, the
// project's local or shared settings, or the person's user settings.
const (
	SourceEnv     = "env"
	SourceLocal   = "local"
	SourceProject = "project"
	SourceUser    = "user"
)

// configuredModelSource is configuredModel plus where the value came from.
func configuredModelSource(dir, project string, local bool) (string, string) {
	valid := func(model string) string {
		model = strings.TrimSpace(model)
		if model == "" || len(model) > 64 || !modelValue.MatchString(strings.TrimSuffix(model, "[1m]")) {
			return ""
		}
		return model
	}
	if model := valid(os.Getenv("ANTHROPIC_MODEL")); model != "" {
		return model, SourceEnv
	}
	type place struct{ path, source string }
	var places []place
	if project != "" {
		if local {
			places = append(places, place{filepath.Join(project, ".claude", "settings.local.json"), SourceLocal})
		}
		places = append(places, place{filepath.Join(project, ".claude", "settings.json"), SourceProject})
	}
	if dir != "" {
		places = append(places, place{filepath.Join(dir, "settings.json"), SourceUser})
	}
	for _, p := range places {
		if model := valid(readSettings(p.path).Model); model != "" {
			return model, p.source
		}
	}
	return "", ""
}

// ConfiguredSource says where the model Claude will use comes from (Source*),
// or "" when nothing is configured and the account's default applies.
func ConfiguredSource(project string, local bool) string {
	_, source := configuredModelSource(claudeConfigDir(), project, local)
	return source
}

// modelCache avoids reading the settings files on every poll of the chat.
type modelCache struct {
	mu    sync.Mutex
	at    time.Time
	key   string
	value string
}

// configuredModels is shared by the conversations: its key holds everything
// the answer depends on.
var configuredModels modelCache

func (c *modelCache) get(project string, local bool) string {
	dir := claudeConfigDir()
	key := project + "|" + strconv.FormatBool(local) + "|" + dir + "|" + os.Getenv("ANTHROPIC_MODEL")
	c.mu.Lock()
	if key == c.key && time.Since(c.at) < 5*time.Second {
		value := c.value
		c.mu.Unlock()
		return value
	}
	c.mu.Unlock()
	// Files are read outside the lock.
	value := configuredModel(dir, project, local)
	c.mu.Lock()
	c.key, c.value, c.at = key, value, time.Now()
	c.mu.Unlock()
	return value
}

// ModelEffort is, for one model of the list, the levels it takes (none when it
// takes no effort) and the one the person's settings give it ("" when none).
type ModelEffort struct {
	Default string   `json:"default,omitempty"`
	Levels  []string `json:"levels"`
}

// ConfiguredEfforts is ModelEffort for every model of the list, keyed by its ID,
// so a form can show the right "Default (…)" for the model the person picks.
func ConfiguredEfforts(project string, models []drivers.ModelOption) map[string]ModelEffort {
	dir := claudeConfigDir()
	out := make(map[string]ModelEffort, len(models))
	for _, m := range models {
		levels := preferences.Efforts("claude")
		switch {
		case m.SupportsEffort != nil && !*m.SupportsEffort:
			levels = nil
		case len(m.Efforts) > 0:
			levels = make([]string, 0, len(m.Efforts))
			for _, e := range m.Efforts {
				levels = append(levels, e.ID)
			}
		case m.SupportsEffort == nil:
			if spec, known := effortForAny(m.Resolved, m.ID); known {
				levels = nil
				if spec.supports {
					levels = slices.Clone(spec.levels)
				}
			}
		}
		entry := ModelEffort{Levels: levels}
		if entry.Levels == nil {
			entry.Levels = []string{}
		} else {
			entry.Default = configuredEffort(dir, project, m.Resolved, m.ID)
		}
		out[m.ID] = entry
	}
	return out
}
