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

	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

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
