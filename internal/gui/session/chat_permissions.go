package session

import (
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// setPermissions switches a chat between asking before each edit ("ask") and
// refusing every edit ("read"). There is no level that edits without asking:
// that one needs its own approved design, so the value is rejected.
func (c *chat) setPermissions(level string) error {
	if level != "ask" && level != "read" {
		return drivers.ErrInvalid
	}
	if !c.capabilities.Approvals || !c.capabilities.Diff {
		return drivers.ErrUnsupported
	}
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	c.readOnly = level == "read"
	var denied string
	if c.readOnly && c.pending != nil {
		denied = c.pending.ID
		c.clearApproval()
		c.recordDecision(denied, drivers.Deny, "readOnly")
	}
	c.mu.Unlock()
	if denied != "" {
		denyChatApproval(c.session, denied)
	}
	return nil
}

// permissionLevels is what the agent supports: asking before each edit and
// refusing edits are kept by the manager for any agent that mediates edits. An
// agent that cannot show a diff has no editing to switch off.
func (c *chat) permissionLevels() []string {
	if c.capabilities.Approvals && c.capabilities.Diff {
		return []string{"ask", "read"}
	}
	return nil
}

// activity summarises what the chat is doing. The caller holds c.mu.
// "blocked" means the agent waits for a decision only the person can give.
func (c *chat) activity() string {
	switch {
	case !c.running:
		return ""
	case c.pending != nil:
		return "blocked"
	case c.busy:
		return "working"
	default:
		return "idle"
	}
}
