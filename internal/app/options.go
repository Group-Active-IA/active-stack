package app

import (
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// ModeOption describes one install-mode choice (lite/full/custom), localized
// (design.md D3, D6). Shared by InstallOptionSet and UninstallOptionSet,
// mirroring headless.windowsModeOption / windowsModeOptions, which both
// RunWindowsOptions and RunWindowsUninstallOptions use today so the two
// paths cannot drift.
type ModeOption struct {
	ID              model.InstallMode
	Label           string
	Description     string
	LongDescription string
}

// ComponentOption describes one selectable (forced or custom) component in
// the install picker, localized. Mirrors headless.windowsComponentOption,
// minus JSON tags (design.md D3, D6).
type ComponentOption struct {
	ID              string
	Label           string
	Description     string
	Recommended     bool
	LongDescription string
}

// PermissionTierOption describes one of the three permission tiers
// (estricto/balanceado/bypass), localized. Mirrors
// headless.windowsPermissionTier (design.md D3, D6).
type PermissionTierOption struct {
	ID              model.PermissionTier
	Label           string
	Description     string
	Default         bool
	Warning         string
	LongDescription string
}

// InstallOptionSet is the universe of the install picker for a given agent
// set, localized: modes, forced vs. custom components, and permission tier
// metadata. Mirrors the response windows.go's RunWindowsOptions builds
// (design.md D3).
type InstallOptionSet struct {
	Modes             []ModeOption
	ForcedComponents  []ComponentOption
	CustomComponents  []ComponentOption
	TierCapable       bool
	TierCapableAgents []model.Agent
	PermissionTiers   []PermissionTierOption
}

// InstallOptions computes the install picker's universe for agents: the
// union-deduped Custom-mode harnesses split into forced (the security-first
// harness, install.SecurityFirstHarnessID) and custom components, the three
// install modes, and permission-tier metadata, all localized via lang.
// Moved from headless.RunWindowsOptions and its helpers windowsModeOptions,
// windowsComponentDescription, tierCapableAgentIDs, windowsPermissionTiers
// (windows.go:186-226, :536-551, :557-565, :575-607; design.md D3, tasks.md
// 4.3).
func InstallOptions(cat install.Catalog, agents []model.Agent, lang i18n.Lang) InstallOptionSet {
	// D5 (windows-contract-tier-multiagent): the picker universe is "what can
	// be picked", not "what will be installed" — install.SelectHarnesses with
	// an empty Custom intent only ever force-adds the permissions harness, so
	// custom_components was structurally always empty. CustomPickerHarnesses
	// answers the right question and is the single source of truth shared
	// with the TUI Custom picker (internal/tui/model.go).
	customHarnesses := install.CustomPickerHarnesses(cat, agents)

	out := InstallOptionSet{
		Modes:             modeOptions(lang),
		ForcedComponents:  make([]ComponentOption, 0, 1),
		CustomComponents:  make([]ComponentOption, 0, len(customHarnesses)),
		TierCapable:       model.TierCapable(agents),
		TierCapableAgents: tierCapableAgents(agents),
		PermissionTiers:   permissionTiers(lang, agents),
	}

	seen := make(map[string]bool, len(customHarnesses))
	for _, h := range customHarnesses {
		if seen[h.ID] {
			continue
		}
		seen[h.ID] = true

		item := ComponentOption{
			ID:              h.ID,
			Label:           h.Name,
			Description:     componentDescription(lang, h),
			Recommended:     h.InMode(model.ModeLite) || h.InMode(model.ModeFull),
			LongDescription: h.LongDescription.Localized(string(lang)),
		}
		if h.ID == install.SecurityFirstHarnessID {
			out.ForcedComponents = append(out.ForcedComponents, item)
			continue
		}
		out.CustomComponents = append(out.CustomComponents, item)
	}

	return out
}

// UninstallStrategyOption describes one guided-uninstall strategy
// (targeted/restore), localized. Mirrors headless.windowsUninstallStrategy
// (design.md D3, D6).
type UninstallStrategyOption struct {
	ID               string
	Label            string
	Description      string
	Default          bool
	RequiresManifest bool
	LongDescription  string
}

// UninstallOptionSet is the option set for the guided-uninstall screen:
// detected (adapter-filtered) agents, the three install modes, and the two
// uninstall strategies. Mirrors the response windows_uninstall_options.go's
// RunWindowsUninstallOptions builds (design.md D3).
type UninstallOptionSet struct {
	DetectedAgents []model.Agent
	Modes          []ModeOption
	Strategies     []UninstallStrategyOption
}

// UninstallOptions computes the guided-uninstall option set for homeDir:
// SupportedAgents (adapter-filtered), the three install modes, and the two
// uninstall strategies (targeted default/no-manifest, restore
// requires-manifest), all localized via lang. Moved from
// headless.RunWindowsUninstallOptions (windows_uninstall_options.go:37-73;
// design.md D3, tasks.md 4.3).
func UninstallOptions(homeDir string, reg install.Registry, lang i18n.Lang) UninstallOptionSet {
	return UninstallOptionSet{
		DetectedAgents: SupportedAgents(homeDir, reg),
		Modes:          modeOptions(lang),
		Strategies: []UninstallStrategyOption{
			{
				ID:               "targeted",
				Label:            i18n.T(lang, "strategy.targeted.label"),
				Description:      i18n.T(lang, "strategy.targeted.desc"),
				LongDescription:  i18n.T(lang, "strategy.targeted.long"),
				Default:          true,
				RequiresManifest: false,
			},
			{
				ID:               "restore",
				Label:            i18n.T(lang, "strategy.restore.label"),
				Description:      i18n.T(lang, "strategy.restore.desc"),
				LongDescription:  i18n.T(lang, "strategy.restore.long"),
				Default:          false,
				RequiresManifest: true,
			},
		},
	}
}

// modeOptions returns the three install-mode options in display order
// (lite/full/custom), shared by InstallOptions and UninstallOptions so the
// two paths cannot drift (mirrors headless.windowsModeOptions, design.md
// D6).
func modeOptions(lang i18n.Lang) []ModeOption {
	return []ModeOption{
		{ID: model.ModeLite, Label: i18n.T(lang, "mode.lite.label"), Description: i18n.T(lang, "mode.lite.desc"), LongDescription: i18n.T(lang, "mode.lite.long")},
		{ID: model.ModeFull, Label: i18n.T(lang, "mode.full.label"), Description: i18n.T(lang, "mode.full.desc"), LongDescription: i18n.T(lang, "mode.full.long")},
		{ID: model.ModeCustom, Label: i18n.T(lang, "mode.custom.label"), Description: i18n.T(lang, "mode.custom.desc"), LongDescription: i18n.T(lang, "mode.custom.long")},
	}
}

// componentDescription mirrors headless.windowsComponentDescription: the
// localized catalog description, with a type-based fallback, and a
// dedicated fallback for the security-first harness (design.md D6).
func componentDescription(lang i18n.Lang, h model.Harness) string {
	switch {
	case h.ID == install.SecurityFirstHarnessID:
		return i18n.T(lang, "component.fallback.security")
	case h.Description.Localized(string(lang)) != "":
		return h.Description.Localized(string(lang))
	case h.Type == model.HarnessExternal:
		return i18n.T(lang, "component.fallback.external")
	case h.Type == model.HarnessConfig:
		return i18n.T(lang, "component.fallback.config")
	case h.Type == model.HarnessSkill:
		return i18n.T(lang, "component.fallback.skill")
	default:
		return i18n.Tf(lang, "component.fallback.generic_fmt", h.Name)
	}
}

// tierCapableAgents returns the subset of the requested agents that are
// tier-capable, in the order they were requested. Mirrors
// headless.tierCapableAgentIDs, returning []model.Agent instead of
// []string since app carries no JSON/wire concerns (design.md D3, D6).
func tierCapableAgents(agents []model.Agent) []model.Agent {
	out := make([]model.Agent, 0, len(agents))
	for _, a := range agents {
		if model.TierCapable([]model.Agent{a}) {
			out = append(out, a)
		}
	}
	return out
}

// permissionTiers lists the three permission tiers in display order
// (estricto, balanceado, bypass), with balanceado marked as the default and
// bypass carrying its autonomy warning. Mirrors
// headless.windowsPermissionTiers (design.md D6).
func permissionTiers(lang i18n.Lang, agents []model.Agent) []PermissionTierOption {
	strictDescription := i18n.T(lang, "tier.estricto.desc")
	strictLongDescription := i18n.T(lang, "tier.estricto.long")
	for _, agent := range agents {
		if agent == model.AgentCodex {
			strictDescription = i18n.T(lang, "tier.estricto.codex.desc")
			strictLongDescription = i18n.T(lang, "tier.estricto.codex.long")
			break
		}
	}
	return []PermissionTierOption{
		{
			ID:              model.TierEstricto,
			Label:           i18n.T(lang, "tier.estricto.label"),
			Description:     strictDescription,
			LongDescription: strictLongDescription,
		},
		{
			ID:              model.TierBalanceado,
			Label:           i18n.T(lang, "tier.balanceado.label"),
			Description:     i18n.T(lang, "tier.balanceado.desc"),
			LongDescription: i18n.T(lang, "tier.balanceado.long"),
			Default:         true,
		},
		{
			ID:              model.TierBypass,
			Label:           i18n.T(lang, "tier.bypass.label"),
			Description:     i18n.T(lang, "tier.bypass.desc"),
			LongDescription: i18n.T(lang, "tier.bypass.long"),
			Warning:         i18n.T(lang, "tier.bypass.warning"),
		},
	}
}
