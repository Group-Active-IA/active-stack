package main

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

// runUninstallDispatch handles the "uninstall" top-level subcommand.
//
// It parses the flags, validates them, and delegates to RunHeadlessUninstall.
// It is flat — there are no sub-subcommands under "uninstall" (D7): targeted/restore
// are flags, not subcommands.
//
// args is os.Args[2:] (the arguments after "uninstall").
//
// Returns the process exit code (0 = success, 1 = failure/usage error).
func runUninstallDispatch(args []string, cat uninstall.Catalog, reg uninstall.Registry, w io.Writer) int {
	flags, err := headless.ParseUninstallFlags(args)
	if err != nil {
		fmt.Fprintf(w, "error: %v\n", err)
		fmt.Fprintln(w, uninstallUsage)
		return 1
	}

	// Early validation: --strategy restore requires --restore-manifest.
	// Fail here with a clear error before touching any filesystem.
	if flags.Intent.Strategy == uninstall.StrategyRestore && flags.RestoreManifestPath == "" {
		fmt.Fprintln(w, "error: --strategy restore requires --restore-manifest <path>")
		fmt.Fprintln(w, uninstallUsage)
		return 1
	}

	if err := headless.RequireUninstallTarget(flags.Intent); err != nil {
		fmt.Fprintf(w, "error: %v\n", err)
		fmt.Fprintln(w, uninstallUsage)
		return 1
	}

	flags.OnSuccess = forgetUninstalled(&flags, reg)
	return headless.RunHeadlessUninstall(flags, cat, reg, w)
}

// forgetUninstalled returns the hook that updates the record after an uninstall.
// A restore puts back the files of every agent in the backup, not only of the
// ones asked for, so all of them stop being recorded: otherwise the next update
// would install them again. The skills that the user had before the install are
// theirs again, so they stop being recorded too.
func forgetUninstalled(flags *headless.ParsedUninstallFlags, reg uninstall.Registry) func(uninstall.Intent) error {
	return func(intent uninstall.Intent) error {
		agents := append([]model.Agent(nil), intent.Agents...)
		var usersSkills []string
		if intent.Strategy == uninstall.StrategyRestore {
			state, err := update.LoadState(flags.HomeDir)
			if err != nil {
				return err
			}
			manifest, err := backup.ReadManifest(flags.RestoreManifestPath)
			if err != nil {
				return err
			}
			usersSkills = skillsOfTheUser(manifest, flags.HomeDir)
			for agent := range state.Agents {
				adapter, ok := reg.Get(agent)
				if ok && restoresFile(manifest, adapter.InstructionsPath(flags.HomeDir), adapter.SettingsPath(flags.HomeDir)) {
					agents = append(agents, agent)
				}
			}
		}
		return update.DropAgents(flags.HomeDir, agents, usersSkills...)
	}
}

func restoresFile(manifest backup.Manifest, paths ...string) bool {
	for _, entry := range manifest.Entries {
		for _, path := range paths {
			if path != "" && samePath(entry.OriginalPath, path) {
				return true
			}
		}
	}
	return false
}

const uninstallUsage = `Usage: active-stack uninstall [flags]

Flags:
  --mode lite|full|custom      harness bundle to uninstall (required with targeted)
  --agent claude,opencode,...  agents to target (required)
  --custom a,b,...             harness IDs (requires --mode custom)
  --strategy targeted|restore  reversal strategy (default: targeted)
  --restore-manifest <path>    backup manifest (required with --strategy restore)
  --dry-run                    print plan steps; do not execute
  --yes / -y                   confirm without prompt
  --home <path>                override home directory`

// skillsOfTheUser lists the skill folders that the restored backup holds, except
// the ones that the original copy says were not there before the first install.
func skillsOfTheUser(restored backup.Manifest, home string) []string {
	installed := map[string]bool{}
	original, err := backup.ReadManifest(filepath.Join(home, ".active-stack", "backups", backup.OriginalSlot, backup.ManifestFilename))
	if err == nil { // without it, take them as the user's: leaving a skill behind is the lesser harm
		for _, entry := range original.Entries {
			if !entry.Existed {
				installed[filepath.Clean(entry.OriginalPath)] = true
			}
		}
	}
	var skills []string
	for _, entry := range restored.Entries {
		dir := filepath.Dir(filepath.Clean(entry.OriginalPath))
		if entry.Existed && filepath.Base(entry.OriginalPath) == "SKILL.md" && !installed[dir] {
			skills = append(skills, dir)
		}
	}
	return skills
}
