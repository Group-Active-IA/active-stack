package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// destructiveWord marks an argument that makes a command hard to undo; a rule
// for such a command matches that exact command only.
var destructiveWord = map[string]bool{
	"--force": true, "-f": true, "--force-with-lease": true, "--hard": true, "-D": true, "--delete": true,
	"-rf": true, "-fr": true, "-r": true, "--recursive": true, "--no-verify": true, "--prune": true, "-x": true, "--amend": true,
}

// destructiveSub are subcommands that rewrite or publish work, exact only.
var destructiveSub = map[string]bool{
	"push": true, "reset": true, "clean": true, "rebase": true, "checkout": true, "restore": true, "rm": true,
	"publish": true, "delete": true, "uninstall": true, "remove": true, "prune": true, "apply": true, "install": true,
}

// bashRule is the narrowest rule that still saves the person a prompt: the
// command and its subcommand ("git status:*"), never the whole program. A
// command with shell syntax, a risky program, a destructive flag or subcommand,
// or no plain subcommand matches itself exactly.
func bashRule(command string) string {
	if strings.ContainsAny(command, ";&|`$<>()\\\"'*?") {
		return command
	}
	words := strings.Fields(command)
	if len(words) < 2 || riskyPrefix[words[0]] || strings.HasPrefix(words[1], "-") || destructiveSub[words[1]] {
		return command
	}
	for _, w := range words[1:] {
		if destructiveWord[w] {
			return command
		}
	}
	prefix := words[:2]
	switch words[0] {
	case "npm", "pnpm", "yarn", "bun":
		if words[1] == "run" || words[1] == "exec" {
			if len(words) < 3 || strings.HasPrefix(words[2], "-") {
				return command
			}
			prefix = words[:3]
		}
	}
	return strings.Join(prefix, " ") + ":*"
}

// ruleText shows a saved rule the way Claude Code writes it: Tool(content).
func ruleText(updates []any) string {
	for _, u := range updates {
		update, _ := u.(map[string]any)
		rules, _ := update["rules"].([]any)
		for _, r := range rules {
			rule, _ := r.(map[string]any)
			name, _ := rule["toolName"].(string)
			if content, _ := rule["ruleContent"].(string); content != "" {
				return name + "(" + content + ")"
			}
			return name
		}
	}
	return ""
}

// denyUnreviewable refuses a request the panel cannot show for approval and
// says so in the chat, so the refusal is never silent.
func (s *conversation) denyUnreviewable(e wireEvent) bool {
	const message = "Active Stack rechazó esta herramienta: el pedido tiene una forma que el panel no puede mostrar para aprobar."
	response := controlResponse(e.RequestID, drivers.Deny, nil, nil)
	if m, ok := response.(map[string]any); ok {
		if r, ok := m["response"].(map[string]any); ok {
			if inner, ok := r["response"].(map[string]any); ok {
				inner["message"] = message
			}
		}
	}
	if s.enqueue(response) != nil {
		return false
	}
	id := shortID(e.Request.ToolUseID)
	if id == "" {
		id = shortID(e.RequestID)
	}
	return s.emit(drivers.Event{Type: "tool.result", ID: id, Output: message + " (" + shortName(e.Request.Tool) + ")", Failed: true})
}

// plansDirFunc is where Claude Code keeps the plans it writes in plan mode.
var plansDirFunc = func() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".claude", "plans")
}

// planFileWrite says whether this is plan mode writing its own plan: a Write or
// Edit of a markdown file inside the person's ~/.claude/plans, reached without
// "..", links or protected names. It needs no card; anything else keeps the
// normal review.
func (s *conversation) planFileWrite(e wireEvent) bool {
	if e.Request.Subtype != "can_use_tool" || (e.Request.Tool != "Write" && e.Request.Tool != "Edit") {
		return false
	}
	s.configMu.Lock()
	mode := s.mode
	s.configMu.Unlock()
	root := plansDirFunc()
	if mode != "plan" || root == "" {
		return false
	}
	var input struct {
		Path string `json:"file_path"`
	}
	if json.Unmarshal(e.Request.Input, &input) != nil || !filepath.IsAbs(input.Path) ||
		slices.Contains(strings.FieldsFunc(input.Path, func(r rune) bool { return r == '/' || r == '\\' }), "..") ||
		!strings.EqualFold(filepath.Ext(input.Path), ".md") {
		return false
	}
	return unprotectedProjectFile(root, input.Path)
}
