package codex

import (
	"context"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// modePolicies are Codex's three own presets, named as its app-server schema
// names them (TurnStartParams.approvalPolicy and sandboxPolicy.type). "read-only"
// is how every thread starts. "workspace-write" is Codex's Auto preset: it
// edits inside the project folder and asks for anything beyond it.
// "danger-full-access" never asks and leaves the sandbox, so the chat requires
// a confirmation each time it is chosen.
var modePolicies = map[string]struct{ approval, sandbox string }{
	"read-only":          {"on-request", "readOnly"},
	"workspace-write":    {"on-request", "workspaceWrite"},
	"danger-full-access": {"never", "dangerFullAccess"},
}

var permissionModes = []string{"read-only", "workspace-write", "danger-full-access"}

// PermissionModes lists the presets the chat offers, in display order.
func PermissionModes() []string { return slices.Clone(permissionModes) }

// SetPermissionMode applies a preset from the next turn on: Codex takes the
// policy on each turn/start and keeps it for the following ones.
func (c *conversation) SetPermissionMode(ctx context.Context, mode string) error {
	if _, ok := modePolicies[mode]; !ok {
		return drivers.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing || c.ctx.Err() != nil {
		return drivers.ErrClosed
	}
	if mode != effectiveGoalMode(c.mode) && c.goalLocksPermission() {
		return drivers.ErrPending
	}
	c.mode = mode
	return nil
}

var _ drivers.PermissionModeSession = (*conversation)(nil)
