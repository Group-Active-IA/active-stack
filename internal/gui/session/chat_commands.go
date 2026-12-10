package session

import (
	"slices"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/update"
	"os"
)

// ChatCommand is one entry of the "/" menu. Names come only from the agent.
type ChatCommand struct {
	Name string `json:"name"`
	// Kind is "skill" or "command", as the agent reports it.
	Kind string `json:"kind"`
	// Stack is true for what Active Stack installs or names, so the menu can keep
	// it apart from everything else.
	Stack bool `json:"stack"`
	// Trigger is "$" for agents that call skills that way; empty means "/".
	Trigger string `json:"trigger,omitempty"`
	// Description and Hint are what the agent says about the entry; both optional.
	Description string `json:"description,omitempty"`
	Hint        string `json:"hint,omitempty"`
}

// stackPrefixes name the skills and commands Active Stack ships. The installation
// receipt adds the exact skills it manages for this agent.
var stackPrefixes = []string{"active-", "sdd-", "opsx", "openspec-", "jr-"}

var stackNames = []string{
	"design-system", "design-mockups", "kb-creator", "roadmap-generator", "agent-instruction",
	"discovery-research", "web-scraper", "skill-registry", "find-skill", "emil-design-eng",
}

func managedSkills(agent string) map[string]bool {
	out := map[string]bool{}
	home, err := os.UserHomeDir()
	if err != nil {
		return out
	}
	state, err := update.LoadState(home)
	if err != nil {
		return out
	}
	for _, name := range state.ManagedSkills[model.Agent(agent)] {
		out[name] = true
	}
	return out
}

func isStackName(name string, managed map[string]bool) bool {
	if managed[name] || slices.Contains(stackNames, name) {
		return true
	}
	for _, prefix := range stackPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// buildCommands joins the agent's lists into one menu: skills are marked as such,
// the rest are commands, and each is flagged when it belongs to Active Stack.
func buildCommands(catalog *drivers.Catalog, managed map[string]bool) []ChatCommand {
	if catalog == nil {
		return nil
	}
	skills := map[string]bool{}
	for _, name := range catalog.Skills {
		skills[name] = true
	}
	seen := map[string]bool{}
	out := []ChatCommand{}
	for _, name := range append(append([]string{}, catalog.Skills...), catalog.Commands...) {
		if seen[name] {
			continue
		}
		seen[name] = true
		kind, trigger := "command", ""
		if skills[name] {
			kind, trigger = "skill", catalog.SkillTrigger
		}
		out = append(out, ChatCommand{Name: name, Kind: kind, Stack: isStackName(name, managed), Trigger: trigger,
			Description: catalog.Descriptions[name], Hint: catalog.Hints[name]})
	}
	slices.SortFunc(out, func(a, b ChatCommand) int {
		switch {
		case a.Stack != b.Stack:
			if a.Stack {
				return -1
			}
			return 1
		default:
			return strings.Compare(a.Name, b.Name)
		}
	})
	return out
}
