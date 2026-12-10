package claude

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The panel starts Claude Code with --setting-sources "user,project", plus "local"
// when the project's hooks switch is on (the default, as in Claude desktop). Local
// settings are never trusted for the starting permission mode (startPolicy), and
// the fixed secret deny rules are passed inline, so they win over any "allow"
// rule loaded from a settings file. Read is available only so Claude can satisfy
// its read-before-edit rule, which means the person's own Read deny rules must
// still apply. Those rules are copied as inline deny rules too, so the chat keeps
// honouring them even when a source is switched off.

const maxSettingsFile = 1 << 20

// readDenyRules returns the Read deny rules found in the person's user,
// project and local settings and in the managed policy files, rewritten so they
// keep their meaning when passed inline. ok is false when a settings file
// exists but cannot be understood. The caller must then not offer Read.
func readDenyRules(home, dir string) (rules []string, ok bool) {
	seen := map[string]bool{}
	add := func(rule string) {
		if !seen[rule] {
			seen[rule] = true
			rules = append(rules, rule)
		}
	}
	for _, source := range settingsSources(home, dir) {
		found, err := readDenyFile(source.path, source.anchor)
		if err != nil {
			return nil, false
		}
		for _, rule := range found {
			add(rule)
		}
	}
	return rules, true
}

type settingsSource struct {
	path   string
	anchor func(pattern string) string
}

func settingsSources(home, dir string) []settingsSource {
	keep := func(pattern string) string { return pattern }
	var out []settingsSource
	if home != "" {
		out = append(out, settingsSource{filepath.Join(home, ".claude", "settings.json"), func(p string) string {
			if strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") {
				return "~/.claude" + p // /path in user settings is relative to ~/.claude
			}
			return p
		}})
	}
	projectAnchor := func(p string) string {
		if strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") {
			return "//" + posixAbsolute(dir) + p // /path in project settings is relative to the working directory
		}
		return p
	}
	for _, root := range projectRoots(dir) {
		out = append(out,
			settingsSource{filepath.Join(root, ".claude", "settings.json"), projectAnchor},
			settingsSource{filepath.Join(root, ".claude", "settings.local.json"), projectAnchor})
	}
	for _, path := range managedSettingsFunc() {
		out = append(out, settingsSource{path, keep})
	}
	return out
}

// projectRoots is the session folder and, when it is a linked worktree, the
// checkout it came from, because untracked local settings stay there.
func projectRoots(dir string) []string {
	roots := []string{dir}
	data, err := readLimited(filepath.Join(dir, ".git"))
	if err != nil {
		return roots
	}
	gitdir, found := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
	if !found {
		return roots
	}
	gitdir = strings.TrimSpace(gitdir)
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(dir, gitdir)
	}
	common, err := readLimited(filepath.Join(gitdir, "commondir"))
	if err != nil {
		return roots
	}
	commonDir := strings.TrimSpace(string(common))
	if !filepath.IsAbs(commonDir) {
		commonDir = filepath.Join(gitdir, commonDir)
	}
	if main := filepath.Dir(filepath.Clean(commonDir)); main != dir && filepath.Base(commonDir) == ".git" {
		roots = append(roots, main)
	}
	return roots
}

// managedSettingsFunc lists the managed policy files; tests replace it.
var managedSettingsFunc = managedSettings

func managedSettings() []string {
	var base string
	switch runtime.GOOS {
	case "windows":
		base = filepath.Join(os.Getenv("ProgramFiles"), "ClaudeCode")
		if os.Getenv("ProgramFiles") == "" {
			base = `C:\Program Files\ClaudeCode`
		}
	case "darwin":
		base = "/Library/Application Support/ClaudeCode"
	default:
		base = "/etc/claude-code"
	}
	paths := []string{filepath.Join(base, "managed-settings.json")}
	if entries, err := os.ReadDir(filepath.Join(base, "managed-settings.d")); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
				paths = append(paths, filepath.Join(base, "managed-settings.d", entry.Name()))
			}
		}
	}
	return paths
}

func readLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxSettingsFile+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSettingsFile {
		return nil, errors.New("settings file too large")
	}
	return data, nil
}

func readDenyFile(path string, anchor func(string) string) ([]string, error) {
	data, err := readLimited(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var settings struct {
		Permissions struct {
			Deny []json.RawMessage `json:"deny"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, err
	}
	var rules []string
	for _, raw := range settings.Permissions.Deny {
		var rule string
		if err := json.Unmarshal(raw, &rule); err != nil {
			return nil, err
		}
		rule = strings.TrimSpace(rule)
		if rule == "Read" {
			rules = append(rules, rule)
			continue
		}
		pattern, isRead := strings.CutPrefix(rule, "Read(")
		if !isRead {
			continue // another tool: the panel offers none of them
		}
		pattern, closed := strings.CutSuffix(pattern, ")")
		if !closed || pattern == "" {
			return nil, errors.New("unreadable Read rule")
		}
		if strings.HasPrefix(pattern, "!") {
			// A negation only carves an exception out of rules from its own
			// source. Every source's Read deny rules end up copied into one
			// inline list (--setting-sources is empty), so a negation copied
			// as-is would reach past its source and could lift a denial that
			// came from somewhere else: the person's own settings or the
			// panel's fixed list. The mediated profile applies the most
			// restrictive policy, so an imported negation is dropped instead.
			continue
		}
		rules = append(rules, "Read("+anchor(pattern)+")")
	}
	return rules, nil
}

// posixAbsolute spells a folder the way Claude Code matches absolute rules:
// C:\Users\a becomes c/Users/a, and /home/a becomes home/a.
func posixAbsolute(dir string) string {
	dir = filepath.ToSlash(filepath.Clean(dir))
	if v := filepath.VolumeName(dir); v != "" && strings.HasSuffix(v, ":") {
		dir = strings.ToLower(strings.TrimSuffix(v, ":")) + strings.TrimPrefix(dir, v)
	}
	return strings.TrimPrefix(dir, "/")
}
