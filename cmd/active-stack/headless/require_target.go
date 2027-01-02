package headless

import (
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// RequireInstallTarget reports what a headless install still needs. Without an
// agent or a mode the plan selects nothing and would end as a false success.
func RequireInstallTarget(intent install.Intent) error {
	return requireTarget("install", len(intent.Agents) > 0, intent.Mode, len(intent.Custom) > 0)
}

// RequireUninstallTarget is RequireInstallTarget for an uninstall. A restore
// replays a whole backup, so the mode does not apply to it.
func RequireUninstallTarget(intent uninstall.Intent) error {
	mode := intent.Mode
	if intent.Strategy == uninstall.StrategyRestore {
		mode = model.ModeFull
	}
	return requireTarget("uninstall", len(intent.Agents) > 0, mode, len(intent.Custom) > 0)
}

func requireTarget(command string, hasAgent bool, mode model.InstallMode, hasCustom bool) error {
	var missing []string
	if !hasAgent {
		missing = append(missing, "--agent claude,codex,...")
	}
	if mode == "" {
		missing = append(missing, "--mode lite|full|custom")
	}
	if mode == model.ModeCustom && !hasCustom {
		missing = append(missing, "--custom a,b,...")
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("%s needs %s; nothing was changed", command, strings.Join(missing, " and "))
}

// parseAll parses args and rejects loose arguments. Parsing stops at the first
// one, so the flags after it, such as --dry-run, would be ignored without a word.
func parseAll(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q: lists are separated by commas without spaces", fs.Arg(0))
	}
	return nil
}

// given reports whether any of the flags was written, even with an empty value:
// --home "$UNSET" is a mistake, not a request for the TUI.
func given(fs *flag.FlagSet, names ...string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) { found = found || slices.Contains(names, f.Name) })
	return found
}
