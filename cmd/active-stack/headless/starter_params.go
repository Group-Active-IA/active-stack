package headless

import (
	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// StarterCatalog is a type alias for app.StarterCatalog (design.md D2,
// tasks.md 4.5): the subset of *catalog.Catalog needed to resolve a starter
// id into install params. Kept here, under this name, so existing callers
// (windows_starters.go, package-main's "starter add") and tests
// (starter_params_test.go, windows_starters_test.go) do not need to change a
// single reference.
type StarterCatalog = app.StarterCatalog

// BuildStarterInstallParams builds the ParsedFlags needed to run a starter
// install through RunHeadless / the windows install event-stream pipeline.
// It delegates the pure params-construction step (resolve the starter, its
// harnesses and aggregated MCPs, build the Project-target Custom-mode
// intent) to app.ResolveStarterInstall (design.md D2, D3; moved in tasks.md
// 4.5). Both the CLI "starter add" path and "windows starters install"
// share this helper so they cannot drift.
//
// buildPlanFn is forwarded verbatim into ParsedFlags.BuildPlanFn; callers
// that need a production BuildPlan (SkillsFS, verify hook) build it and pass
// it in — this helper does not wire defaults, keeping it a pure function of
// its inputs.
func BuildStarterInstallParams(
	flags ParsedStarterAddFlags,
	cat StarterCatalog,
	buildPlanFn func(install.Catalog, install.Intent, install.Options) (install.Plan, error),
) (ParsedFlags, error) {
	resolved, err := app.ResolveStarterInstall(cat, flags.StarterID, flags.Agents)
	if err != nil {
		return ParsedFlags{}, err
	}

	// HomeDir is intentionally empty for project-target installs: RunHeadless
	// falls back to os.UserHomeDir() for any machine-level dependency check,
	// but the install paths resolve from ProjectRoot (via Target=Project in
	// Options).
	return ParsedFlags{
		TUI:         false,
		DryRun:      flags.DryRun,
		Yes:         flags.Yes,
		HomeDir:     "",
		Target:      model.Project,
		ProjectRoot: flags.ProjectPath,
		Starter:     resolved.EffectiveStarter,
		Intent:      resolved.Intent,
		BuildPlanFn: buildPlanFn,
		Lang:        flags.Lang,
	}, nil
}
