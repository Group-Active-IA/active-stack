package session

import "github.com/Group-Active-IA/active-stack/internal/gui/drivers/codex"

// ConfigureCodexChat uses the terminal program selected from the catalog.
func (m *Manager) ConfigureCodexChat() {
	if program, ok := m.programs["codex"]; ok {
		m.AddDriver(codex.New(program.Bin))
	}
}
