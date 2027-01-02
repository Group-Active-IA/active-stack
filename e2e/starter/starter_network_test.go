//go:build e2e_network

package starter

// C-32: Network-gated E2E arm — tasks 9.1, 9.2, 9.3
//
// IMPORTANT: This file has `//go:build e2e_network` as its FIRST non-blank line.
// It is NEVER compiled by `go test ./...` and is NEVER run in default CI.
// It runs ONLY when explicitly opted in:
//   go test -tags e2e_network ./e2e/starter/...
//
// Its purpose is drift-detection: clone the real upstream repos and verify that
// the same FS post-conditions hold. Degraded real third-party skills are reported
// (not required to install successfully).
//
// Design note (D1): a build tag is the Go-idiomatic gate for "expensive/external,
// off by default". Unlike -short or env-var gates, the code doesn't even compile
// into the default binary, so it cannot run by accident.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/agents/claude"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
)

// ─────────────────────────────────────────────────────────────────
// Task 9.2/9.3: Network test — clone real upstream, install the starters,
// assert FS post-conditions.
// ─────────────────────────────────────────────────────────────────

// TestNetwork_Starters_RealUpstream installs backend and ux-ui, which include
// base, from the real upstream repos and checks the resulting folders.
//
// A third-party skill that follows "latest" may degrade: it is reported only.
// One pinned to a commit cannot move, so it must install.
func TestNetwork_Starters_RealUpstream(t *testing.T) {
	for _, id := range []string{"backend", "ux-ui"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			installStarterFromUpstream(t, id)
		})
	}
}

func installStarterFromUpstream(t *testing.T, starterID string) {
	t.Helper()
	requireGit(t)

	// Load the real embedded catalog — same as production.
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load() error = %v", err)
	}

	harnesses, err := cat.ResolveStarter(starterID)
	if err != nil {
		t.Fatalf("ResolveStarter(%q) error = %v", starterID, err)
	}

	// Collect skill-type harness IDs.
	var skillIDs []string
	for _, h := range harnesses {
		if h.Type == model.HarnessSkill {
			skillIDs = append(skillIDs, h.ID)
		}
	}
	if len(skillIDs) == 0 {
		t.Skipf("no skill harnesses in starter %q", starterID)
	}

	reg := &networkRegistry{adapter: claude.NewAdapter()}
	homeDir := t.TempDir()

	var out bytes.Buffer
	exitCode := headless.RunHeadless(headless.ParsedFlags{
		Yes:           true,
		HomeDir:       homeDir,
		NoSelfInstall: true,
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeCustom,
			Custom: skillIDs,
		},
	}, cat, reg, &out)

	// The run must exit 0 even if some best-effort harnesses degrade.
	if exitCode != 0 {
		t.Errorf("network run exited %d; output:\n%s", exitCode, out.String())
	}

	t.Logf("network run output:\n%s", out.String())

	output := out.String()
	skillsDir := claudeSkillsDir(homeDir)

	// Assert FS post-conditions for each skill harness.
	// Best-effort harnesses that follow "latest" may degrade — log, don't fail.
	for _, h := range harnesses {
		if h.Type != model.HarnessSkill {
			continue
		}
		if h.BestEffort && (h.Source == nil || h.Source.Ref == "latest") {
			// Degraded real third-party skills are reported, not required to install.
			// The output should mention their degraded state if they failed.
			if strings.Contains(output, h.ID) && strings.Contains(output, "Degraded") {
				t.Logf("DEGRADED (expected): %s — third-party skill degraded on real upstream", h.ID)
			}
			continue
		}
		// Everything else: assert SKILL.md exists.
		assertSKILLmdExists(t, skillsDir, h.ID)
	}
}

// networkRegistry satisfies install.Registry using the real claude adapter.
type networkRegistry struct {
	adapter install.AgentAdapter
}

func (r *networkRegistry) Get(a model.Agent) (install.AgentAdapter, bool) {
	if a == model.AgentClaude {
		return r.adapter, true
	}
	return nil, false
}
