package providers

import (
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/gui/session"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// TerminalPrograms selects only known interactive CLI programs from the catalog;
// a desktop launcher is not evidence of a compatible terminal interface.
func TerminalPrograms(c *catalog.Catalog) []session.Program {
	interactive := map[model.Agent]bool{
		model.AgentClaude: true, model.AgentCodex: true, model.AgentOpenCode: true, model.AgentGemini: true,
	}
	seen := make(map[model.Agent]bool)
	var programs []session.Program
	for _, harness := range c.Harnesses {
		for _, id := range harness.Agents {
			if interactive[id] && !seen[id] {
				program := agentPrograms[id]
				programs = append(programs, session.Program{ID: string(id), Name: program.name, Bin: program.executable})
				seen[id] = true
			}
		}
	}
	return programs
}
