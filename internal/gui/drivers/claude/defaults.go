package claude

import (
	"encoding/json"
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

// configuredEffort reads, read-only, the effort the person configured in the
// user's Claude settings, to show it as "Default (…)". It never returns file
// content: only one level, or "" when nothing applies. Claude decides anyway.
//
// Precedence as measured with Claude Code 2.1.319 (mock API, one request each):
//   - modelSettings[<model>].effortLevel wins, keyed by the resolved id
//     ("claude-opus-5-5") or by the alias ("opus"); "max" is ignored by the CLI.
//   - the top-level effortLevel applied to claude-opus-4-8 but not to the 5.x
//     models, so it only counts for models before version 5.
//   - without a value of their own, Opus, Sonnet and Haiku 5.5 sent "medium"
//     (also with no settings file). The CLI reports no default effort, so this
//     measured value is shown for 5.x models; re-measure it when Claude Code
//     changes (verification.md of gui-pendientes-chat explains how).
func configuredEffort(dir, resolved, alias string) string {
	fallback := ""
	if major, ok := modelMajor(resolved); ok && major >= 5 {
		fallback = cliDefaultEffort
	}
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil || len(data) > 1<<20 {
		return fallback
	}
	var settings struct {
		EffortLevel   string `json:"effortLevel"`
		ModelSettings map[string]struct {
			EffortLevel string `json:"effortLevel"`
		} `json:"modelSettings"`
	}
	if json.Unmarshal(data, &settings) != nil {
		return fallback
	}
	usable := func(level string) string {
		if level != "max" && slices.Contains(preferences.Efforts("claude"), level) {
			return level
		}
		return ""
	}
	for _, key := range []string{resolved, alias} {
		if key == "" {
			continue
		}
		if level := usable(settings.ModelSettings[key].EffortLevel); level != "" {
			return level
		}
	}
	if major, ok := modelMajor(resolved); ok && major < 5 {
		return usable(settings.EffortLevel)
	}
	return fallback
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

func (c *effortCache) get(resolved, alias string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := resolved + "|" + alias
	if key == c.key && time.Since(c.at) < 5*time.Second {
		return c.value
	}
	dir := claudeConfigDir()
	c.value = ""
	if dir != "" {
		c.value = configuredEffort(dir, resolved, alias)
	}
	c.key, c.at = key, time.Now()
	return c.value
}
