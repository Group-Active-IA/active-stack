package headless

import (
	"encoding/json"
	"io"

	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
)

// windowsUninstallStrategy describes one guided-uninstall strategy for the
// GUI's uninstall-options screen (design D6).
type windowsUninstallStrategy struct {
	ID               string `json:"id"`
	Label            string `json:"label"`
	Description      string `json:"description"`
	Default          bool   `json:"default"`
	RequiresManifest bool   `json:"requires_manifest"`
	LongDescription  string `json:"long_description,omitempty"`
}

type windowsUninstallOptionsResponse struct {
	DetectedAgents []string                   `json:"detected_agents"`
	Modes          []windowsModeOption        `json:"modes"`
	Strategies     []windowsUninstallStrategy `json:"strategies"`
}

// RunWindowsUninstallOptions emits the option set consumed by the GUI's
// guided-uninstall screen (design D6): detected agents (via the shared
// detectSupportedAgents helper — same output as RunWindowsDetect, filtered to
// agents with a registered adapter so the uninstall flow never offers to
// remove an agent BuildPlan can't resolve — see detectSupportedAgents' doc
// comment for the production bug this fixes), the install-mode options, and
// the two uninstall strategies. The targeted strategy is
// default:true/requires_manifest:false; restore is requires_manifest:true.
func RunWindowsUninstallOptions(homeDir string, reg install.Registry, lang i18n.Lang, w io.Writer) error {
	opts := app.UninstallOptions(homeDir, reg, lang)

	resp := windowsUninstallOptionsResponse{
		DetectedAgents: agentsToStrings(opts.DetectedAgents),
		Modes:          toWindowsModeOptions(opts.Modes),
		Strategies:     toWindowsUninstallStrategies(opts.Strategies),
	}
	return json.NewEncoder(w).Encode(resp)
}

// toWindowsUninstallStrategies maps app.UninstallStrategyOption (localized,
// no JSON tags) to headless's own windowsUninstallStrategy DTO field by
// field (design.md D6).
func toWindowsUninstallStrategies(in []app.UninstallStrategyOption) []windowsUninstallStrategy {
	out := make([]windowsUninstallStrategy, 0, len(in))
	for _, s := range in {
		out = append(out, windowsUninstallStrategy{
			ID:               s.ID,
			Label:            s.Label,
			Description:      s.Description,
			Default:          s.Default,
			RequiresManifest: s.RequiresManifest,
			LongDescription:  s.LongDescription,
		})
	}
	return out
}
