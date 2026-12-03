// Command active-stack is the Active Stack installer — a methodology-first harness
// installer for AI coding agents.
//
// Usage:
//
//	active-stack install              Launch the interactive TUI install flow.
//	active-stack install --headless   Non-interactive install (also implied by --mode/--agent).
//	active-stack install --dry-run    Print the install plan; do not execute.
//	active-stack install --help       Show all available flags.
//	active-stack gui                  Serve the visual interface on this machine (127.0.0.1 only).
//	active-stack memory branch        Show the memory mode and tag of the current Git branch.
//	active-stack memory hook <name>   Agent hook (session-start, pre-read): event JSON on stdin.
//	active-stack memory init          Set a project up for team memory (.engram files and .gitignore); proposes the commit, never runs it.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Group-Active-IA/active-stack/assets"
	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
	"github.com/Group-Active-IA/active-stack/internal/agents"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/gui/session"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
	"github.com/Group-Active-IA/active-stack/internal/tui"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
	"github.com/Group-Active-IA/active-stack/internal/update"
	"github.com/Group-Active-IA/active-stack/internal/verify"
)

// wireEmbeddedFS pushes the bundled embedded filesystems into the install
// package globals before any dispatch takes place.
//
// Call this ONCE at the very start of main(), before any install/starter/TUI
// dispatch branch. The globals are read at plan-execution time (not at
// BuildPlan time), so a single set here covers all three entry paths:
// TUI install, headless install, and starter add.
//
// C-32 fix: adds the missing WithEmbeddedCommandsFS call that caused
// "command installer: commandsFS is nil" at runtime. See design.md D1.
func wireEmbeddedFS() {
	install.WithEmbeddedCommandsFS(assets.CommandsFS)
}

func main() {
	// Wire the embedded filesystems into the install package globals FIRST,
	// before any dispatch. See wireEmbeddedFS for details (C-32 fix).
	wireEmbeddedFS()

	if len(os.Args) > 1 && os.Args[1] == "gui-claude-quota" {
		if err := session.CollectClaudeQuota(os.Args[2:], os.Stdin); err != nil {
			os.Exit(1)
		}
		return
	}

	maybeNotifyUpdate(os.Args[1:], os.Stderr)

	// Sin argumentos (caso típico: doble-click del .exe en Windows) → lanzar el
	// flujo interactivo. JR Stack es methodology-first para usuario final: el
	// doble-click debe ABRIR la TUI, no imprimir un usage y cerrarse. runInstall
	// con args vacíos resuelve a TUI == true vía ParseInstallFlags.
	if len(os.Args) < 2 {
		if err := runInstall(nil); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	switch os.Args[1] {
	case "self-update":
		os.Exit(runSelfUpdate(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	case "--version", "version":
		fmt.Fprintln(os.Stdout, buildVersion)
	case "update":
		if err := runUpdate(context.Background(), os.Args[2:], os.Stdout); err != nil {
			if errors.Is(err, update.ErrHandoff) {
				return
			}
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "evidence-state":
		if len(os.Args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: active-stack evidence-state")
			os.Exit(1)
		}
		state, err := checkoutEvidenceState(context.Background())
		if err == nil {
			err = json.NewEncoder(os.Stdout).Encode(state)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "evidence-capture":
		cacheDir, err := os.UserCacheDir()
		if err == nil {
			err = runEvidenceCapture(context.Background(), os.Args[2:], cacheDir, os.Stdout)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "gui":
		os.Exit(runGUICommand(os.Args[2:]))
	case "memory":
		if code := runMemoryDispatch(os.Args[2:], os.Stdout, os.Stderr); code != 0 {
			os.Exit(code)
		}
	case "install":
		if err := runInstall(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "starter":
		cat, err := catalog.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: load catalog: %v\n", err)
			os.Exit(1)
		}
		reg, err := agents.NewDefaultRegistry()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: create agent registry: %v\n", err)
			os.Exit(1)
		}
		regWrapper := agentRegistryAdapter{r: reg}
		exitCode := runStarterDispatch(os.Args[2:], cat, regWrapper, os.Stderr)
		if exitCode != 0 {
			os.Exit(exitCode)
		}
	case "uninstall":
		// No wireEmbeddedFS / SkillsFS needed — uninstall copies no skills (D7/D8).
		cat, err := catalog.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: load catalog: %v\n", err)
			os.Exit(1)
		}
		reg, err := agents.NewDefaultRegistry()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: create agent registry: %v\n", err)
			os.Exit(1)
		}
		regWrapper := uninstallRegistryAdapter{r: reg}
		exitCode := runUninstallDispatch(os.Args[2:], cat, regWrapper, os.Stderr)
		if exitCode != 0 {
			os.Exit(exitCode)
		}
	case "windows":
		cat, err := catalog.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: load catalog: %v\n", err)
			os.Exit(1)
		}
		reg, err := agents.NewDefaultRegistry()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: create agent registry: %v\n", err)
			os.Exit(1)
		}
		regWrapper := agentRegistryAdapter{r: reg}
		exitCode := runWindowsDispatch(os.Args[2:], cat, regWrapper, os.Stdout)
		if exitCode != 0 {
			os.Exit(exitCode)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n", os.Args[1])
		os.Exit(1)
	}
}

// agentRegistryAdapter wraps *agents.Registry to satisfy install.Registry.
// Both registry types have the same Get signature except for the return type
// name (agents.Adapter vs install.AgentAdapter), and agents.Adapter is a
// structural superset of install.AgentAdapter, so the wrapper is just a cast.
type agentRegistryAdapter struct{ r *agents.Registry }

func (a agentRegistryAdapter) Get(agent model.Agent) (install.AgentAdapter, bool) {
	adapter, ok := a.r.Get(agent)
	if !ok {
		return nil, false
	}
	return adapter, true
}

// uninstallRegistryAdapter wraps *agents.Registry to satisfy uninstall.Registry.
// agents.Adapter is a structural superset of uninstall.AgentAdapter (its 5-method
// subset), so the wrapper is just a cast — mirrors agentRegistryAdapter (D1).
type uninstallRegistryAdapter struct{ r *agents.Registry }

func (a uninstallRegistryAdapter) Get(agent model.Agent) (uninstall.AgentAdapter, bool) {
	adapter, ok := a.r.Get(agent)
	if !ok {
		return nil, false
	}
	return adapter, true
}

func runInstall(args []string) error {
	// Parse flags to determine TUI vs headless mode.
	parsed, err := headless.ParseInstallFlags(args)
	if err != nil {
		return err
	}

	// 1. Load the embedded catalog (needed for both TUI and headless).
	cat, err := catalog.Load()
	if err != nil {
		return fmt.Errorf("load catalog: %w", err)
	}

	// 2. Build the default agent registry (P0: claude + opencode).
	reg, err := agents.NewDefaultRegistry()
	if err != nil {
		return fmt.Errorf("create agent registry: %w", err)
	}

	// Wrap the registry to satisfy install.Registry.
	regWrapper := agentRegistryAdapter{r: reg}

	// ── Headless mode ──────────────────────────────────────────────────────
	if !parsed.TUI {
		// Use the home dir from the parsed flags (may have been --home overridden).
		parsed.HomeDir = resolveHomeDir(parsed.HomeDir, reg)
		parsed.OnSuccess = func(intent install.Intent) error { return update.SaveIntent(parsed.HomeDir, intent) }

		// Resolve the running binary path once at the entry point (D3).
		// The self-install step uses this to know which binary to copy.
		// If resolution fails, leave it empty — the step falls back to os.Executable
		// internally (with graceful degradation on error).
		if parsed.BinaryPath == "" {
			if binPath, err := os.Executable(); err == nil {
				parsed.BinaryPath = binPath
			}
		}

		// Wire the verify hook (same logic as the TUI BuildPlanFn below).
		if parsed.VerifyHookFn == nil {
			verifyBase := parsed.HomeDir
			if parsed.Target == model.Project {
				verifyBase = parsed.ProjectRoot
			}
			verifyAdapters := resolveVerifyAdaptersForTarget(parsed.Intent.Agents, reg, verifyBase, parsed.Target)
			selectedHarnesses := collectSelectedHarnesses(cat, parsed.Intent)
			parsed.VerifyHookFn = verify.BuildHook(selectedHarnesses, verifyAdapters, verifyBase, verify.WithTarget(parsed.Target), verify.WithLang(verifyLang(parsed.Lang)))
		}

		// Wire the embedded skills FS into BuildPlan via BuildPlanFn.
		// RunHeadless uses this function instead of calling install.BuildPlan directly,
		// so the FS is injected into opts before the plan is built.
		parsed.BuildPlanFn = func(c install.Catalog, intent install.Intent, opts install.Options) (install.Plan, error) {
			opts = install.WithEmbeddedSkillsFS(opts, assets.SkillsFS)
			return install.BuildPlan(c, intent, opts)
		}

		exitCode := headless.RunHeadless(parsed, cat, regWrapper, os.Stdout)
		if exitCode != 0 {
			os.Exit(exitCode)
		}
		return nil
	}

	// ── TUI (interactive) mode — no flags were passed ─────────────────────

	// 3. Resolve home directory.
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home dir: %w", err)
	}

	// 4. Detect installed agents; intersect with registered adapters.
	detectedAgents := tui.DetectInstalledAgents(homeDir)
	availableAgents := tui.AvailableAgentsList(detectedAgents, reg.SupportedAgents())

	// Full system/tools/dependencies/configs report for ScreenDetection. On
	// error, degrade to the zero value rather than failing TUI startup — the
	// screen renders sanely with empty sections.
	detection, err := system.Detect(context.Background())
	if err != nil {
		detection = system.DetectionResult{}
	}

	// 5. Build the TUI deps with the embedded skills FS wired.
	uninstallRegWrapper := uninstallRegistryAdapter{r: reg}
	deps := tui.ModelDeps{
		Catalog:         cat,
		Registry:        regWrapper,
		HomeDir:         homeDir,
		AvailableAgents: availableAgents,
		Detection:       detection,
		BuildPlanFn: func(c install.Catalog, intent install.Intent, opts install.Options) (install.Plan, error) {
			opts = install.WithEmbeddedSkillsFS(opts, assets.SkillsFS)

			// Wire the post-install verify hook.
			// Resolve adapters for the intent's agents; collect selected harnesses.
			// verify.Adapter is a structural subset of install.AgentAdapter — no cast needed.
			verifyBase := opts.HomeDir
			if opts.Target == model.Project {
				verifyBase = opts.ProjectRoot
			}
			verifyAdapters := resolveVerifyAdaptersForTarget(intent.Agents, reg, verifyBase, opts.Target)
			selectedHarnesses := collectSelectedHarnesses(c, intent)
			opts.VerifyHook = verify.BuildHook(selectedHarnesses, verifyAdapters, verifyBase, verify.WithTarget(opts.Target), verify.WithLang(verifyLang("")))

			return install.BuildPlan(c, intent, opts)
		},
		// Hub child deps (tui-menu-hub).
		Starters:     cat.AllStarters(),
		BackupDir:    resolveBackupDir(homeDir),
		RunUninstall: buildRunUninstallCallback(cat, uninstallRegWrapper),
		RunStarter:   buildRunStarterCallback(cat, regWrapper),
		RunUpdate: func() (string, error) {
			var log strings.Builder
			err := runUpdate(context.Background(), nil, &log)
			lines := strings.Split(strings.TrimSpace(log.String()), "\n")
			if len(lines) > 6 {
				lines = lines[len(lines)-6:]
			}
			return strings.Join(lines, " | "), err
		},
		OnInstallComplete: func(intent install.Intent) error { return update.SaveIntent(homeDir, intent) },
	}

	// 6. Launch the TUI program.
	p := tui.NewProgram(deps)
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("tui: %w", err)
	}
	return nil
}

// resolveHomeDir returns homeDir if non-empty, otherwise falls back to
// os.UserHomeDir(). Any error resolving the system home is silently ignored
// (the caller already validated this path before reaching headless mode).
func resolveHomeDir(homeDir string, _ *agents.Registry) string {
	if homeDir != "" {
		return homeDir
	}
	h, _ := os.UserHomeDir()
	return h
}

// resolveVerifyAdapters resolves the concrete adapters for the given agents from
// the registry and narrows them to verify.Adapter via structural typing.
// agents.Adapter is a superset of verify.Adapter, so the assignment is valid.
func resolveVerifyAdapters(agentList []model.Agent, reg *agents.Registry) []verify.Adapter {
	out := make([]verify.Adapter, 0, len(agentList))
	for _, a := range agentList {
		adapter, ok := reg.Get(a)
		if !ok {
			continue
		}
		out = append(out, adapter)
	}
	return out
}

func resolveVerifyAdaptersForTarget(agentList []model.Agent, reg *agents.Registry, base string, target model.InstallTarget) []verify.Adapter {
	if target != model.Project {
		return resolveVerifyAdapters(agentList, reg)
	}
	out := make([]verify.Adapter, 0, len(agentList))
	for _, agent := range agentList {
		if adapter, ok := reg.Get(agent); ok {
			out = append(out, projectVerifyAdapter{Adapter: adapter, base: base})
		}
	}
	return out
}

type projectVerifyAdapter struct {
	agents.Adapter
	base string
}

func (a projectVerifyAdapter) paths() model.AgentPaths {
	return a.Adapter.PathsFor(a.base, model.Project)
}

// The managed Codex skill delivery is machine-scoped. Project installs keep
// their existing instruction delivery until their migration is supported.
func (a projectVerifyAdapter) ConfigDelivery() model.ConfigDelivery {
	if a.Adapter.Agent() == model.AgentCodex && a.Adapter.ConfigDelivery() == model.ConfigDeliveryManagedSkill {
		return model.ConfigDeliveryInstructions
	}
	return a.Adapter.ConfigDelivery()
}

func (a projectVerifyAdapter) SkillsDir(string) string        { return a.paths().SkillsDir }
func (a projectVerifyAdapter) InstructionsPath(string) string { return a.paths().InstructionsPath }
func (a projectVerifyAdapter) SettingsPath(string) string     { return a.paths().SettingsPath }
func (a projectVerifyAdapter) MCPConfigPath(_ string, server string) string {
	return a.paths().MCPConfigPath(server)
}

// collectSelectedHarnesses returns the harnesses selected for the given intent,
// used to wire the post-install verify hook. It DELEGATES to
// install.SelectHarnesses — the single source of truth for the security-first
// rule that forces install.SecurityFirstHarnessID in Custom mode (C-21/C-24).
// The previously duplicated forcing logic (and its own filterHarnessesByAgents)
// was removed.
//
// Intents reaching this point come from validated flags / the catalog, so
// SelectHarnesses should not error; if it does (defensive), we degrade to an
// empty set rather than verifying against an inconsistent selection.
func collectSelectedHarnesses(c install.Catalog, intent install.Intent) []model.Harness {
	harnesses, err := install.SelectHarnesses(c, intent)
	if err != nil {
		return nil
	}
	return harnesses
}
