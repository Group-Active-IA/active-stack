package app

import (
	"os"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/agents/claude"
	"github.com/Group-Active-IA/active-stack/internal/install"
)

// TestMain protects internal/app's own tests the same way
// cmd/active-stack/headless/hermetic_main_test.go and
// internal/install/hermetic_main_test.go protect theirs (auditoria apply-8,
// hallazgo I1): it pins the Claude Code version so no test here depends on
// the claude binary of the machine, and disables the persistent Windows PATH
// write, since an isolated LOCALAPPDATA does not isolate the HKCU registry.
// Before this, the only guard against app.Install's real install.BuildPlan
// reaching the self-install step was the ".test" binary-name check in
// internal/install/self_install.go — this adds the second layer the other
// two packages already have.
func TestMain(m *testing.M) {
	install.SetClaudeDetectFn(func() claude.VersionCheck {
		return claude.VersionCheck{State: claude.VersionCompatible, Version: "2.1.318", Min: claude.MinVersion}
	})
	install.SetAddToUserPathFn(func(string) error { return nil })
	os.Exit(m.Run())
}
