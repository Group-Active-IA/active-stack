package session

import (
	"context"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// dangerousMode needs an explicit confirmation from the person every time.
func dangerousMode(mode string) bool {
	return mode == "bypassPermissions" || mode == "danger-full-access"
}

// setPermissions applies the level the person picked. An agent that declares
// its own permission modes (Claude) gets exactly those, switched live through
// its own control request. Any other agent that mediates edits keeps the
// manager's two levels: "ask" and "read".
func (c *chat) setPermissions(ctx context.Context, level string, confirmed bool) error {
	if !c.capabilities.Approvals || !c.capabilities.Diff {
		return drivers.ErrUnsupported
	}
	native := len(c.capabilities.PermissionModes) > 0
	if native {
		if !slices.Contains(c.capabilities.PermissionModes, level) {
			return drivers.ErrInvalid
		}
		if dangerousMode(level) && !confirmed {
			return drivers.ErrInvalid
		}
		modes, ok := c.session.(drivers.PermissionModeSession)
		if !ok {
			return drivers.ErrUnsupported
		}
		c.mu.Lock()
		running := c.running
		c.mu.Unlock()
		if !running {
			return drivers.ErrClosed
		}
		if err := modes.SetPermissionMode(ctx, level); err != nil {
			return err
		}
		c.mu.Lock()
		c.permissionMode = level
		c.mu.Unlock()
		return nil
	}
	if level != "ask" && level != "read" {
		return drivers.ErrInvalid
	}
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	c.readOnly = level == "read"
	var denied []string
	if c.readOnly {
		for _, q := range c.queue {
			denied = append(denied, q.ID)
			c.recordDecision(q.ID, drivers.Deny, "readOnly")
		}
		c.queue = nil
		if c.pending != nil {
			id := c.pending.ID
			denied = append(denied, id)
			c.clearApproval()
			c.recordDecision(id, drivers.Deny, "readOnly")
		}
	}
	c.mu.Unlock()
	for _, id := range denied {
		denyChatApproval(c.session, id)
	}
	return nil
}

// permissionLevels is what the agent supports: asking before each edit and
// refusing edits are kept by the manager for any agent that mediates edits. An
// agent that cannot show a diff has no editing to switch off.
func (c *chat) permissionLevels() []string {
	if !c.capabilities.Approvals || !c.capabilities.Diff {
		return nil
	}
	if len(c.capabilities.PermissionModes) > 0 {
		return slices.Clone(c.capabilities.PermissionModes)
	}
	return []string{"ask", "read"}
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
