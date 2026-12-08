package session

import (
	"os"
	"os/exec"

	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

// chatInstall is what the installation receipt says about this chat's agent.
// Read-only: the receipt is never written from the chat.
type chatInstall struct {
	Installed bool   `json:"installed"`
	Tier      string `json:"tier,omitempty"`
	// PDFReader is whether pdftoppm (poppler-utils) is on PATH. Claude needs it to read PDFs.
	PDFReader bool `json:"pdfReader"`
}

func (c *chat) installReceipt() chatInstall {
	_, pdfErr := exec.LookPath("pdftoppm")
	pdf := pdfErr == nil
	home, err := os.UserHomeDir()
	if err != nil {
		return chatInstall{PDFReader: pdf}
	}
	state, err := update.LoadState(home)
	if err != nil {
		return chatInstall{PDFReader: pdf}
	}
	selection, ok := state.Agents[model.Agent(c.agent)]
	if !ok {
		return chatInstall{PDFReader: pdf}
	}
	tier := selection.Tier
	if model.TierCapable([]model.Agent{model.Agent(c.agent)}) {
		tier = tier.Normalize()
	}
	return chatInstall{Installed: true, Tier: string(tier), PDFReader: pdf}
}
