package claude

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// readOnlyGit are the git subcommands whose arguments cannot change anything.
// log, diff and show are not here: --output writes a file.
var readOnlyGit = map[string]bool{"status": true, "blame": true, "rev-parse": true, "ls-files": true}

// bashRule is the rule saved for an allowed command. Only a read-only git
// subcommand or one package script covers other arguments; everything else
// matches that exact command.
func bashRule(command string) string {
	if strings.ContainsAny(command, ";&|`$<>()\\\"'*?") {
		return command
	}
	words := strings.Fields(command)
	if len(words) < 2 {
		return command
	}
	switch words[0] {
	case "git":
		if readOnlyGit[words[1]] {
			return "git " + words[1] + ":*"
		}
	case "npm", "pnpm", "yarn", "bun":
		if words[1] == "run" && len(words) > 2 && !strings.HasPrefix(words[2], "-") {
			return strings.Join(words[:3], " ") + ":*"
		}
	}
	return command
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
// normal review. The path is remembered for ExitPlanMode.
func (s *conversation) planFileWrite(e wireEvent) bool {
	if e.Request.Subtype != "can_use_tool" || (e.Request.Tool != "Write" && e.Request.Tool != "Edit") {
		return false
	}
	s.configMu.Lock()
	mode := s.mode
	s.configMu.Unlock()
	var input struct {
		Path string `json:"file_path"`
	}
	if mode != "plan" || json.Unmarshal(e.Request.Input, &input) != nil || !isPlanFile(input.Path) {
		return false
	}
	s.planFile = input.Path
	return true
}

func isPlanFile(path string) bool {
	root := plansDirFunc()
	if root == "" || !filepath.IsAbs(path) ||
		slices.Contains(strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' }), "..") ||
		!strings.EqualFold(filepath.Ext(path), ".md") {
		return false
	}
	info, err := os.Lstat(root)
	if errors.Is(err, fs.ErrNotExist) {
		// Claude Code creates the folder with the first plan: check from ~/.claude.
		rel, err := filepath.Rel(root, path)
		return err == nil && filepath.IsLocal(rel) && unprotectedProjectFile(filepath.Dir(root), path)
	}
	// A plans folder that is a link (or junction) could point anywhere, and the
	// check below would follow it: such a folder gets the normal review.
	if err != nil || !info.IsDir() {
		return false
	}
	return unprotectedProjectFile(root, path)
}

// withPlan gives ExitPlanMode the text to show: Claude Code keeps the plan in
// the file it wrote and may send none in the request. The person's answer still
// carries the original input.
func (s *conversation) withPlan(e wireEvent) wireEvent {
	if e.Request.Tool != "ExitPlanMode" || s.planFile == "" || !isPlanFile(s.planFile) {
		return e
	}
	var input struct {
		Plan string `json:"plan"`
	}
	if json.Unmarshal(e.Request.Input, &input) == nil && strings.TrimSpace(input.Plan) != "" {
		return e
	}
	file, err := os.Open(s.planFile)
	if err != nil {
		return e
	}
	defer file.Close()
	// One byte over the limit, so a longer plan is marked as cut.
	text, err := io.ReadAll(io.LimitReader(file, maxPlanText+1))
	if err != nil {
		return e
	}
	if data, err := json.Marshal(map[string]string{"plan": strings.ToValidUTF8(string(text), "")}); err == nil {
		e.Request.Input = data
	}
	return e
}
