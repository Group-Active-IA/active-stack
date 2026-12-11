package claude

import (
	"context"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// permissionModes are Claude Code's own modes, as `claude --help` lists them
// and as the CLI accepted them in a live check. Model preferences are another
// matter: the SDD phase models in internal/harness/config/model_assignments.go
// accept only Claude's stable aliases (ClaudeModelAliases), never full model
// ids, even though this chat can offer the ids the CLI reports. "manual" is
// the CLI's alias for "default".
var permissionModes = []string{"manual", "plan", "acceptEdits", "auto", "bypassPermissions"}

// PermissionModes lists the modes the chat offers, in display order.
func PermissionModes() []string { return slices.Clone(permissionModes) }

// SetPermissionMode switches the open conversation to one of Claude's own
// modes through the CLI's control request, so the history is kept. The tool set
// does not change: the --tools list built in claude.go stays as it was when the
// conversation started (a mode never adds or removes a tool).
func (s *conversation) SetPermissionMode(ctx context.Context, mode string) error {
	if !slices.Contains(permissionModes, mode) {
		return drivers.ErrInvalid
	}
	if err := s.control(ctx, map[string]any{"subtype": "set_permission_mode", "mode": cliMode(mode)}); err != nil {
		return err
	}
	s.configMu.Lock()
	if mode == "plan" && s.mode != "plan" {
		s.modeBeforePlan = s.mode
	}
	s.mode = mode
	s.configMu.Unlock()
	return nil
}

// PermissionMode is the mode the conversation is using.
func (s *conversation) PermissionMode() string {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	return s.mode
}

func cliMode(mode string) string {
	if mode == "manual" {
		return "default"
	}
	return mode
}

func setPermissionModeArgument(args []string, mode string) {
	if i := slices.Index(args, "--permission-mode"); i >= 0 && i+1 < len(args) {
		args[i+1] = cliMode(mode)
	}
}

var _ drivers.PermissionModeSession = (*conversation)(nil)
var _ drivers.ModeReportingSession = (*conversation)(nil)
