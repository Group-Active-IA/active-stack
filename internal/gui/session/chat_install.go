package session

import (
	"os"

	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

// chatInstall is what the installation receipt says about this chat's agent.
// Read-only: the receipt is never written from the chat.
type chatInstall struct {
	Installed bool   `json:"installed"`
	Tier      string `json:"tier,omitempty"`
}

func (c *chat) installReceipt() chatInstall {
	home, err := os.UserHomeDir()
	if err != nil {
		return chatInstall{}
	}
	state, err := update.LoadState(home)
	if err != nil {
		return chatInstall{}
	}
	selection, ok := state.Agents[model.Agent(c.agent)]
	if !ok {
		return chatInstall{}
	}
	tier := selection.Tier
	if model.TierCapable([]model.Agent{model.Agent(c.agent)}) {
		tier = tier.Normalize()
	}
	return chatInstall{Installed: true, Tier: string(tier)}
}
