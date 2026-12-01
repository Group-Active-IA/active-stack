package session

import (
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/acp"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// ConfigureOpenCodeChat offers ACP for the program discovered by the catalog.
// Session startup verifies the executable and its advertised capabilities.
func (m *Manager) ConfigureOpenCodeChat() {
	if program, ok := m.programs[string(model.AgentOpenCode)]; ok {
		m.AddDriver(acp.NewOpenCodeAt(program.Bin))
	}
}
