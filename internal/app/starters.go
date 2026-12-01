package app

import (
	"fmt"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// StarterCatalog is the subset of *catalog.Catalog needed to resolve a
// starter id into install params. It lets ListStarters and
// ResolveStarterInstall be exercised against fakes or the real embedded
// catalog. Moved verbatim (same four signatures) from
// cmd/active-stack/headless/starter_params.go:15 (design.md D3, tasks.md
// 4.5); headless.StarterCatalog becomes a type alias to this interface.
type StarterCatalog interface {
	// StarterByID looks up a starter by its id.
	StarterByID(id string) (model.Starter, bool)
	// AllStarters returns all starters in the catalog (used in error messages).
	AllStarters() []model.Starter
	// ResolveStarter expands a starter into its total harness set.
	ResolveStarter(id string) ([]model.Harness, error)
	// ResolveStarterMCPs aggregates MCPs across includes.
	ResolveStarterMCPs(id string) ([]model.MCP, error)
}

// StarterInfo is one catalog starter's localized, JSON-tag-free
// description, mirroring headless.windowsStarterEntry minus the wire tags
// (design.md D3).
type StarterInfo struct {
	ID              string
	Name            string
	Description     string
	Includes        []string
	HarnessIDs      []string
	MCPCount        int
	LongDescription string
}

// ListStarters returns one StarterInfo per cat.AllStarters(), in catalog
// order, with the resolved harness id set and MCP count, and the
// description/long description localized via lang. An empty catalog yields
// a non-nil empty slice. Moved from headless.RunWindowsStartersList
// (windows_starters.go:32-68; design.md D3, tasks.md 4.5).
func ListStarters(cat StarterCatalog, lang i18n.Lang) ([]StarterInfo, error) {
	all := cat.AllStarters()
	out := make([]StarterInfo, 0, len(all))

	for _, s := range all {
		harnesses, err := cat.ResolveStarter(s.ID)
		if err != nil {
			return nil, err
		}
		harnessIDs := make([]string, 0, len(harnesses))
		for _, h := range harnesses {
			harnessIDs = append(harnessIDs, h.ID)
		}

		mcps, err := cat.ResolveStarterMCPs(s.ID)
		if err != nil {
			return nil, err
		}

		includes := s.Includes
		if includes == nil {
			includes = []string{}
		}

		out = append(out, StarterInfo{
			ID:              s.ID,
			Name:            s.Name,
			Description:     s.Description.Localized(string(lang)),
			Includes:        includes,
			HarnessIDs:      harnessIDs,
			MCPCount:        len(mcps),
			LongDescription: s.LongDescription.Localized(string(lang)),
		})
	}

	return out, nil
}

// StarterInstall is what a starter id resolves into for an install: the
// effective starter (carrying the fully aggregated MCP list) and the
// install.Intent built from its resolved harness ids and the requested
// agents (design.md D3).
type StarterInstall struct {
	EffectiveStarter *model.Starter
	Intent           install.Intent
}

// ResolveStarterInstall resolves a starter id into a StarterInstall: look up
// the starter (error with the available list if unknown), resolve its
// harnesses and aggregated MCPs, build the effective starter, and the
// Custom-mode install.Intent for agents. Moved from
// headless.BuildStarterInstallParams's steps 1-6 (starter_params.go:38-108;
// design.md D3, tasks.md 4.5). The error text and wrapping are preserved
// verbatim: "unknown starter %q. Available starters: %s",
// "resolve starter %q: %w", "resolve starter MCPs for %q: %w".
func ResolveStarterInstall(cat StarterCatalog, id string, agents []model.Agent) (StarterInstall, error) {
	// 1. Look up the starter by id; error with available list if unknown.
	starter, ok := cat.StarterByID(id)
	if !ok {
		allStarters := cat.AllStarters()
		available := make([]string, 0, len(allStarters))
		for _, s := range allStarters {
			available = append(available, s.ID)
		}
		return StarterInstall{}, fmt.Errorf("unknown starter %q. Available starters: %s",
			id, strings.Join(available, ", "))
	}

	// 2. Resolve harnesses via ResolveStarter (expands includes, dedup, stable order).
	harnesses, err := cat.ResolveStarter(id)
	if err != nil {
		return StarterInstall{}, fmt.Errorf("resolve starter %q: %w", id, err)
	}

	// 3. Aggregate MCPs across includes.
	mcps, err := cat.ResolveStarterMCPs(id)
	if err != nil {
		return StarterInstall{}, fmt.Errorf("resolve starter MCPs for %q: %w", id, err)
	}

	// 4. Build an effective starter that carries the fully aggregated MCP list
	// (root + includes, deduped by name). This is the value stored in
	// Options.Starter and consumed by BuildPlan to emit MCP write steps.
	effectiveStarter := &model.Starter{
		ID:          starter.ID,
		Name:        starter.Name,
		Description: starter.Description,
		Harnesses:   starter.Harnesses,
		Includes:    starter.Includes,
		MCPs:        mcps,
	}

	// 5. Derive harness ids from the resolved harness set.
	harnessIDs := make([]string, 0, len(harnesses))
	for _, h := range harnesses {
		harnessIDs = append(harnessIDs, h.ID)
	}

	// 6. Build install.Intent (Custom mode, resolved harness ids, focal agents).
	intent := install.Intent{
		Mode:   model.ModeCustom,
		Custom: harnessIDs,
		Agents: agents,
	}

	return StarterInstall{EffectiveStarter: effectiveStarter, Intent: intent}, nil
}
