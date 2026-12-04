package session

import (
	"path/filepath"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/codex"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

// ConfigureCodexChat uses the terminal program selected from the catalog.
func (m *Manager) ConfigureCodexChat() {
	if program, ok := m.programs["codex"]; ok {
		m.AddDriver(codex.New(program.Bin))
	}
}

func codexChatTier(home string) (model.PermissionTier, bool) {
	if filepath.IsAbs(home) {
		state, err := update.LoadState(home)
		if err == nil {
			if tier := state.Agents[model.AgentCodex].Tier; tier.IsValid() {
				return tier, false
			}
		}
	}
	return model.TierEstricto, true
}
