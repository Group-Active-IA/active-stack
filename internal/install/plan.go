package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/harness/command"
	cfginstaller "github.com/Group-Active-IA/active-stack/internal/harness/config"
	"github.com/Group-Active-IA/active-stack/internal/harness/external"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/planner"
	"github.com/Group-Active-IA/active-stack/internal/verify"
)

// snapshotHomeDirFn resolves the real home directory. Overridable in tests
// (SetSnapshotHomeDirFn) — mirrors the selfInstallBinaryInstallDirFn seam
// pattern (self_install.go).
var snapshotHomeDirFn = os.UserHomeDir

// resolveSnapshotHomeDir returns the directory backups must always live
// under, regardless of install Target. It intentionally does NOT use
// effectiveBase: a Project-target install (e.g. a starter) writes its
// content under the chosen project folder, but its safety-net backup must
// stay in one canonical, always-findable place — otherwise "Gestionar
// backups" only ever looks at the home dir and never finds backups left
// behind in whichever project folder a starter was installed into.
// opts.HomeDir is used when set (already the resolved real home for
// Machine-target installs); Project-target installs deliberately leave it
// empty (see BuildStarterInstallParams), so this falls back to the real OS
// home. restore already writes back to each ManifestEntry.OriginalPath,
// which is absolute and independent of where the manifest itself lives, so
// this does not affect what gets restored.
func resolveSnapshotHomeDir(opts Options) string {
	if opts.HomeDir != "" {
		return opts.HomeDir
	}
	if home, err := snapshotHomeDirFn(); err == nil {
		return home
	}
	return opts.HomeDir
}

// BuildPlan converts an Intent into a Plan ready for execution.
//
// Stages:
//   - Prepare: one snapshotStep that captures all config paths that Apply will write.
//   - Apply: one harnessStep per resolved harness, in topological dependency order.
//
// The plan is headless: no TUI, no progress display. Progress and verify are
// extension points supplied via Options.
//
// The returned Plan also carries the ProgressFunc from opts so callers can wire
// it into pipeline.NewOrchestrator via pipeline.WithProgressFunc(plan.OnProgress).
func BuildPlan(cat Catalog, intent Intent, opts Options) (Plan, error) {
	empty := Plan{}

	// 1. Select harnesses from catalog.
	selected, err := SelectHarnesses(cat, intent)
	if err != nil {
		return empty, err
	}

	// When there are no harnesses to install, we may still have MCP steps
	// from a starter (C-28). Only return early if there's truly nothing to do.
	if len(selected) == 0 && (opts.Starter == nil || len(opts.Starter.MCPs) == 0) {
		return Plan{OnProgress: opts.OnProgress}, nil
	}

	// 2. Build the complete catalog index for the dependency resolver.
	// AllHarnesses() applies no scope or mode filter so that starter-only
	// harnesses selected upstream by SelectHarnesses (via ByID in Custom mode)
	// are resolvable here. Scope enforcement stays at SelectHarnesses/ForMode.
	all := cat.AllHarnesses()
	allHarnesses := make(map[string]model.Harness, len(all))
	for _, h := range all {
		allHarnesses[h.ID] = h
	}

	// 3. Resolve dependencies and topological order.
	resolved, err := planner.NewResolver().Resolve(selected, allHarnesses)
	if err != nil {
		return empty, fmt.Errorf("install: resolve dependencies: %w", err)
	}

	// 4. Collect adapters for the intent's agents.
	adapters := make([]AgentAdapter, 0, len(intent.Agents))
	for _, agent := range intent.Agents {
		adapter, ok := opts.Registry.Get(agent)
		if !ok {
			return empty, fmt.Errorf("install: no adapter registered for agent %q", agent)
		}
		adapters = append(adapters, adapter)
	}

	// Resolve the effective base directory for this install target.
	// Machine (zero-value) → homeDir: identical to pre-C-27 behaviour.
	// Project              → projectRoot: routes writes to the project.
	effectiveBase := opts.HomeDir
	if opts.Target == model.Project && opts.ProjectRoot != "" {
		effectiveBase = opts.ProjectRoot
	}

	// 5. Build the Apply steps in topological order.
	// Normalize the tier defensively so no intent zero-value can produce bypass behavior.
	tier := intent.Tier.Normalize()
	applySteps := make([]pipeline.Step, 0, len(resolved.OrderedIDs))
	for _, id := range resolved.OrderedIDs {
		h, ok := cat.ByID(id)
		if !ok {
			return empty, fmt.Errorf("install: harness %q not found in catalog", id)
		}
		step, err := buildHarnessStep(h, adapters, opts, effectiveBase, tier)
		if err != nil {
			return empty, fmt.Errorf("install: build step for harness %q: %w", id, err)
		}
		applySteps = append(applySteps, step)
		applySteps = append(applySteps, cloudSteps(h, adapters, opts)...)
	}

	// 5b. Emit MCP write steps from Starter.MCPs[] (D5).
	// One step per (MCP × focused-agent), each with a Rollback() (governance ALTO).
	mcpSteps := buildMCPSteps(opts.Starter, adapters, effectiveBase, opts.Target)
	applySteps = append(applySteps, mcpSteps...)

	// 5c. Append the self-install step AFTER harness + MCP steps (D3), gated by
	// the flag. The step copies the running binary into the PATH bin dir; when
	// NoSelfInstall is true (CI / reproducible builds) we skip it entirely.
	if !opts.NoSelfInstall {
		applySteps = append(applySteps, &selfInstallStep{
			sourcePath: opts.SelfInstallBinaryPath,
			onProgress: opts.OnProgress,
			// goos: empty → runtime.GOOS resolved at Run() time. Tests inject
			// via NewSelfInstallStep or the selfInstallBinaryInstallDirFn seam.
		})
	}

	// 6. Collect all paths that Apply steps will write; build the snapshot step.
	// Snapshot dir always resolves against the real home (resolveSnapshotHomeDir),
	// never against effectiveBase — a Project-target install must not leave its
	// backup mixed into the project folder it writes content to.
	snapshotDir := filepath.Join(resolveSnapshotHomeDir(opts), ".active-stack", "backups", "install")
	writePaths := collectWritePaths(adapters, effectiveBase, opts.Target, resolved.OrderedIDs, cat)
	// Also include MCP write paths from the starter (C-28 D5).
	collectStarterMCPPaths(opts.Starter, adapters, effectiveBase, opts.Target, &writePaths)
	configPaths := append([]string(nil), writePaths.Paths...)
	// Include the self-install target binary path so it is snapshotted before
	// the step writes it (governance ALTO — binary in user bin dir).
	if !opts.NoSelfInstall {
		collectSelfInstallPath(opts.Profile.OS, &writePaths)
	}
	dirHints := writePaths.DirHints
	prepareSteps := []pipeline.Step{
		&snapshotStep{
			id:      "snapshot",
			paths:   writePaths.Paths,
			snapDir: snapshotDir,
			snapCreate: func(dir string, paths []string) (backup.Manifest, error) {
				if err := backup.KeepLegacy(dir); err != nil {
					return backup.Manifest{}, err
				}
				if opts.Target != model.Machine {
					return snapshotCreateWithHints(dir, paths, dirHints)
				}
				return snapshotKeepingOriginal(dir, paths, dirHints, configPaths)
			},
		},
	}

	// 7. Wire the snapshot manifest into RollbackStep Apply steps.
	// The snapshot is passed by pointer so the Apply steps see it after Prepare runs.
	manifestPtr := new(backup.Manifest)
	if ss, ok := prepareSteps[0].(*snapshotStep); ok {
		ss.manifestOut = manifestPtr
	}
	for _, s := range applySteps {
		if rs, ok := s.(manifestReceiver); ok {
			rs.setManifest(manifestPtr)
		}
	}
	for i, s := range applySteps {
		if step, ok := s.(pipeline.RollbackStep); ok {
			applySteps[i] = manifestPtr.Track(step)
		}
	}

	// 8. Wrap the verify hook as the final Apply step if provided.
	if opts.VerifyHook != nil {
		applySteps = append(applySteps, &verifyStep{fn: opts.VerifyHook, onProgress: opts.OnProgress})
	}

	return Plan{
		StagePlan: pipeline.StagePlan{
			Prepare: prepareSteps,
			Apply:   applySteps,
		},
		OnProgress: opts.OnProgress,
	}, nil
}

// SecurityFirstHarnessID is the id of the harness that is security-first: it is
// non-disableable in Custom mode and is always forced into the selection (C-21).
//
// This is the SINGLE SOURCE OF TRUTH for "what is forced". Every other layer —
// the TUI gate (selectTUIHarnesses), the Custom picker (tui/model.go) and the
// verify hook (cmd collectSelectedHarnesses) — references this const and/or
// delegates to SelectHarnesses, so the rule lives in exactly one place (C-24).
const SecurityFirstHarnessID = "permissions"

// SelectHarnesses returns the harness set to install for the given intent.
//
// It is the canonical, exported selector and the single source of truth for the
// security-first rule that forces SecurityFirstHarnessID in Custom mode
// (C-21/C-24). Semantics are STRICT: an unknown id in Custom mode is an error
// (safer than silently ignoring it). All callers — headless BuildPlan, the TUI
// gate, the verify hook — must go through this function.
func SelectHarnesses(cat Catalog, intent Intent) ([]model.Harness, error) {
	switch intent.Mode {
	case model.ModeCustom:
		var out []model.Harness
		seen := make(map[string]struct{}, len(intent.Custom)+1)
		for _, id := range intent.Custom {
			h, ok := cat.ByID(id)
			if !ok {
				return nil, fmt.Errorf("install: custom harness %q not found in catalog", id)
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, h)
		}
		// C-21/C-24: the security-first harness is non-disableable in Custom.
		// We force it into the set even when the user didn't pick it. The final
		// filterByAgents drops it if the selected agent does not support it
		// (correct boundary: you cannot force an overlay that does not exist for
		// that agent). THIS is the only place the "force permissions" rule lives.
		if _, picked := seen[SecurityFirstHarnessID]; !picked {
			if perm, ok := cat.ByID(SecurityFirstHarnessID); ok {
				out = append(out, perm)
			}
		}
		return filterByAgents(out, intent.Agents), nil

	default:
		// Lite or Full: select by mode, then intersect with agents.
		candidates := cat.ForMode(intent.Mode)
		return filterByAgents(candidates, intent.Agents), nil
	}
}

// filterByAgents returns the subset of harnesses that support at least one of
// the given agents. If agents is empty, all harnesses are returned as-is.
func filterByAgents(harnesses []model.Harness, agents []model.Agent) []model.Harness {
	if len(agents) == 0 {
		return harnesses
	}
	var out []model.Harness
	for _, h := range harnesses {
		for _, agent := range agents {
			if h.SupportsAgent(agent) {
				out = append(out, h)
				break
			}
		}
	}
	return out
}

// writePathsResult holds the paths and directory hints collected by collectWritePaths.
type writePathsResult struct {
	// Paths is the ordered, deduplicated list of filesystem paths the Apply
	// steps will write (both files and directories).
	Paths []string
	// DirHints holds the paths known to be directories (even if they may not
	// exist on disk yet). The value says whether the installer owns the whole
	// tree; see backup.ManifestEntry.Owned.
	DirHints map[string]bool
}

// collectWritePaths enumerates the filesystem paths that the Apply steps will
// write, so the snapshot in Prepare captures exactly those paths.
// It also records which paths are directories (DirHints) so the snapshotter
// can distinguish them from files even when they don't exist on disk yet.
//
// For Machine target (zero-value), the existing per-method resolution is used
// (zero regression from C-27). For Project target, PathsFor is called with the
// effective base so each adapter resolves its project-specific layout.
func collectWritePaths(adapters []AgentAdapter, effectiveBase string, target model.InstallTarget, orderedIDs []string, cat Catalog) writePathsResult {
	seen := make(map[string]struct{})
	result := writePathsResult{DirHints: make(map[string]bool)}

	addFile := func(p string) {
		if p == "" {
			return
		}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			result.Paths = append(result.Paths, p)
		}
	}

	addDir := func(p string) {
		if p == "" {
			return
		}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			result.Paths = append(result.Paths, p)
		}
		result.DirHints[filepath.Clean(p)] = true
	}

	// addSharedDir records a directory where the user can also keep files, such
	// as skills/. Undoing the install removes it only when it ends up empty.
	addSharedDir := func(p string) {
		if p == "" {
			return
		}
		addFile(p)
		if clean := filepath.Clean(p); !result.DirHints[clean] {
			result.DirHints[clean] = false
		}
	}

	for _, id := range orderedIDs {
		h, ok := cat.ByID(id)
		if !ok {
			continue
		}
		switch h.Type {
		case model.HarnessConfig:
			for _, a := range adapters {
				addFile(resolvedInstructionsPath(a, effectiveBase, target))
				if h.ID == "sdd-orchestrator" && a.Agent() == model.AgentClaude && a.ConfigDelivery() == model.ConfigDeliveryManagedSkill {
					addManagedSkillPaths(filepath.Join(resolvedSkillsDir(a, effectiveBase, target), h.ID), addFile, addDir)
				}
				if target == model.Machine && h.ID == "sdd-orchestrator" && a.Agent() == model.AgentCodex && a.ConfigDelivery() == model.ConfigDeliveryManagedSkill {
					paths, err := cfginstaller.ManagedSkillOperationPaths(h, a, effectiveBase)
					if err == nil {
						root := filepath.Join(a.SkillsDir(effectiveBase), h.ID)
						for _, path := range paths {
							addFile(path)
							relative, relErr := filepath.Rel(root, path)
							if relErr == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
								for dir := filepath.Dir(path); dir != filepath.Dir(root); dir = filepath.Dir(dir) {
									addDir(dir)
								}
							}
						}
					}
				}
			}
		case model.HarnessSkill:
			for _, a := range adapters {
				skillsDir := resolvedSkillsDir(a, effectiveBase, target)
				if skillsDir != "" && h.SupportsAgent(a.Agent()) {
					dir := filepath.Join(skillsDir, h.ID)
					addDir(dir)
					// The install replaces the whole directory: keep every file of a
					// skill that is already there. What cannot be read is left out here
					// and reported by the snapshot or by the skill step.
					_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
						if err == nil && entry.Type().IsRegular() {
							addFile(path)
						}
						return nil
					})
				}
				addSharedDir(skillsDir)
			}
		case model.HarnessExternal:
			for _, a := range adapters {
				if h.External != nil && h.External.Method == "mcp" {
					addFile(resolvedMCPConfigPath(a, effectiveBase, target, h.ID))
				}
			}
		case model.HarnessCommand:
			for _, a := range adapters {
				commandsDir := resolvedCommandsDir(a, effectiveBase, target)
				if relPath := command.RelPathForVariant(a.VariantKey()); commandsDir != "" && relPath != "" {
					path := filepath.Join(commandsDir, relPath)
					addFile(path)
					if dir := filepath.Dir(path); dir != filepath.Clean(commandsDir) {
						addSharedDir(dir)
					}
				}
				addSharedDir(commandsDir)
			}
		}
		cloudWritePaths(h, adapters, effectiveBase, target, addFile)
		// permissions harness (id == "permissions") — settings paths.
		if id == "permissions" {
			for _, a := range adapters {
				addFile(resolvedSettingsPath(a, effectiveBase, target))
			}
		}
	}

	return result
}

// collectStarterMCPPaths appends the MCP config paths for all (MCP × adapter)
// pairs from the starter into the given writePathsResult (deduplicating).
// This ensures the snapshot captures these files before any MCP write steps run.
func collectStarterMCPPaths(starter *model.Starter, adapters []AgentAdapter, base string, target model.InstallTarget, result *writePathsResult) {
	if starter == nil || len(starter.MCPs) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(result.Paths))
	for _, p := range result.Paths {
		seen[p] = struct{}{}
	}
	for _, mcp := range starter.MCPs {
		for _, adapter := range adapters {
			p := adapter.PathsFor(base, target).MCPConfigPath(mcp.Name)
			if p == "" {
				continue
			}
			if _, ok := seen[p]; ok {
				continue
			}
			seen[p] = struct{}{}
			result.Paths = append(result.Paths, p)
		}
	}
}

// resolvedInstructionsPath returns the instructions file path for the given
// adapter, base directory, and install target.
// Machine: delegates to the existing InstructionsPath method (zero regression).
// Project: uses PathsFor to resolve the project layout.
func resolvedInstructionsPath(a AgentAdapter, base string, t model.InstallTarget) string {
	if t == model.Project {
		return a.PathsFor(base, t).InstructionsPath
	}
	return a.InstructionsPath(base)
}

// resolvedSkillsDir returns the skills directory path for the given adapter,
// base directory, and install target.
func resolvedSkillsDir(a AgentAdapter, base string, t model.InstallTarget) string {
	if t == model.Project {
		return a.PathsFor(base, t).SkillsDir
	}
	return a.SkillsDir(base)
}

// resolvedSettingsPath returns the settings file path for the given adapter,
// base directory, and install target.
func resolvedSettingsPath(a AgentAdapter, base string, t model.InstallTarget) string {
	if t == model.Project {
		return a.PathsFor(base, t).SettingsPath
	}
	return a.SettingsPath(base)
}

// resolvedMCPConfigPath returns the MCP config path for the given adapter,
// base directory, install target, and server name.
func resolvedMCPConfigPath(a AgentAdapter, base string, t model.InstallTarget, serverName string) string {
	if t == model.Project {
		return a.PathsFor(base, t).MCPConfigPath(serverName)
	}
	return a.MCPConfigPath(base, serverName)
}

// resolvedCommandsDir returns the command directory path for the given adapter,
// base directory, and install target. Mirrors resolvedSkillsDir exactly.
// Machine: delegates to adapter.CommandsDir (machine-target method).
// Project: uses PathsFor(base, Project).CommandsDir (project-specific layout).
// Added in C-31 (D1 + §6.3).
func resolvedCommandsDir(a AgentAdapter, base string, t model.InstallTarget) string {
	if t == model.Project {
		return a.PathsFor(base, t).CommandsDir
	}
	return a.CommandsDir(base)
}

// collectSelfInstallPath appends the self-install target binary path to the
// writePathsResult so the snapshot captures it before the step writes.
// It uses the injected selfInstallBinaryInstallDirFn seam (testable) and the
// platform-specific filename.
func collectSelfInstallPath(goos string, result *writePathsResult) {
	if goos == "" {
		goos = "linux" // safe default; real OS resolved at Run() time
	}
	dir := selfInstallBinaryInstallDirFn(goos)
	target := filepath.Join(dir, binaryFilename(goos))
	if target == "" {
		return
	}
	// Deduplicate: only add if not already present.
	for _, p := range result.Paths {
		if p == target {
			return
		}
	}
	result.Paths = append(result.Paths, target)
}

// snapshotCreate is the backing function for creating snapshots. It is a
// package-level variable so tests can inject a fake without reopening backup.
var snapshotCreate = func(snapshotDir string, paths []string) (backup.Manifest, error) {
	return backup.NewSnapshotter().Create(snapshotDir, paths)
}

// snapshotKeepingOriginal snapshots a machine install and keeps a separate copy
// of the configuration as it was before the first one, because the "install"
// slot is overwritten every time. Any failure aborts the install before it
// writes. configPaths leaves out the binary: restoring the user's configuration
// must not remove the program that is doing it.
func snapshotKeepingOriginal(dir string, paths []string, dirHints map[string]bool, configPaths []string) (backup.Manifest, error) {
	original := filepath.Join(filepath.Dir(dir), backup.OriginalSlot)
	if err := backup.RecoverOriginal(original); err != nil {
		return backup.Manifest{}, err
	}
	// A version without this copy may have installed before: its last backup is
	// the oldest one left. An update installs one agent at a time, so each install
	// adds the files of its own.
	legacy, err := backup.ReadManifest(filepath.Join(filepath.Dir(dir), backup.LegacySlot, backup.ManifestFilename))
	if err == nil {
		err = backup.KeepOriginal(onlyPaths(legacy, configPaths), original)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return backup.Manifest{}, err
	}
	manifest, err := snapshotCreateWithHints(dir, paths, dirHints)
	if err != nil {
		return backup.Manifest{}, err
	}
	return manifest, backup.KeepOriginal(onlyPaths(manifest, configPaths), original)
}

// onlyPaths returns the manifest without the entries outside paths. The backup
// slot is shared with project installs, whose files are not machine config.
func onlyPaths(manifest backup.Manifest, paths []string) backup.Manifest {
	wanted := make(map[string]bool, len(paths))
	for _, path := range paths {
		wanted[filepath.Clean(path)] = true
	}
	var entries []backup.ManifestEntry
	for _, entry := range manifest.Entries {
		if wanted[filepath.Clean(entry.OriginalPath)] {
			entries = append(entries, entry)
		}
	}
	manifest.Entries = entries
	return manifest
}

// snapshotCreateWithHints is the full-featured backing function used by BuildPlan.
// It passes directory hints to the snapshotter so it can record IsDir=true for
// skill-dir entries, enabling safe rollback for dirs created by the install.
// Tests that inject snapshotCreate via SetSnapshotCreate automatically override this too.
var snapshotCreateWithHints = func(snapshotDir string, paths []string, dirHints map[string]bool) (backup.Manifest, error) {
	return backup.NewSnapshotter().CreateWithDirHints(snapshotDir, paths, dirHints)
}

// restoreFn is the backing function for restoring from a snapshot.
// It is a package-level variable so tests can inject a fake.
var restoreFn = func(m backup.Manifest) error {
	return backup.RestoreService{}.Restore(m)
}

// buildMCPSteps constructs one mcpWriteStep per (MCP × adapter) pair from the
// starter's MCPs slice (D5). When starter is nil or has no MCPs, returns nil.
//
// Each step is routed via the target-aware resolvedMCPConfigPath so the correct
// per-agent, per-target path is used (e.g. <root>/.mcp.json for Claude project).
// Each step carries a Rollback() (governance ALTO — writes into user project).
func buildMCPSteps(starter *model.Starter, adapters []AgentAdapter, effectiveBase string, target model.InstallTarget) []pipeline.Step {
	if starter == nil || len(starter.MCPs) == 0 {
		return nil
	}

	steps := make([]pipeline.Step, 0, len(starter.MCPs)*len(adapters))
	for _, mcp := range starter.MCPs {
		for _, adapter := range adapters {
			paths := adapter.PathsFor(effectiveBase, target)
			configPath := paths.MCPConfigPath(mcp.Name)
			strategy := paths.MCPStrategy

			stepID := fmt.Sprintf("mcp:%s/%s", mcp.Name, adapter.Agent())
			steps = append(steps, &mcpWriteStep{
				id:         stepID,
				mcp:        mcp,
				configPath: configPath,
				strategy:   strategy,
			})
		}
	}
	return steps
}

// buildHarnessStep constructs the correct pipeline.Step for a single harness.
// The "permissions" config harness is special: it uses the permissions installer
// and receives the permission tier from the install intent.
//
// effectiveBase is the resolved base directory for this install (homeDir for
// Machine target, projectRoot for Project target). Steps store it as homeDir
// for backward compatibility with existing step implementations.
func buildHarnessStep(h model.Harness, adapters []AgentAdapter, opts Options, effectiveBase string, tier model.PermissionTier) (pipeline.Step, error) {
	stepAdapters := adapters
	if opts.Target == model.Project {
		stepAdapters = make([]AgentAdapter, 0, len(adapters))
		for _, adapter := range adapters {
			stepAdapters = append(stepAdapters, projectTargetAdapter{AgentAdapter: adapter, base: effectiveBase})
		}
	}
	switch h.Type {
	case model.HarnessExternal:
		return &externalStep{
			h:          h,
			adapters:   stepAdapters,
			homeDir:    effectiveBase,
			profile:    opts.Profile,
			onDownload: opts.OnDownload,
		}, nil

	case model.HarnessSkill:
		runner := opts.cmdRunner
		if runner == nil {
			runner = defaultCmdRunner{}
		}
		return &skillStep{
			h:          h,
			adapters:   stepAdapters,
			homeDir:    effectiveBase,
			backupDir:  filepath.Join(effectiveBase, ".active-stack", "backups", "skills", h.ID),
			embeddedFS: opts.embeddedSkillsFS,
			runner:     runner,
			bestEffort: h.BestEffort,
			onProgress: opts.OnProgress,
		}, nil

	case model.HarnessConfig:
		if h.ID == "permissions" {
			return &permissionsStep{
				h:        h,
				adapters: stepAdapters,
				homeDir:  effectiveBase,
				tier:     tier,
			}, nil
		}
		realHome := resolveSnapshotHomeDir(opts)
		shadow := make(map[model.Agent]string, len(adapters))
		for _, a := range adapters {
			shadow[a.Agent()] = a.SkillsDir(realHome)
		}
		return &configStep{
			h:          h,
			adapters:   stepAdapters,
			homeDir:    effectiveBase,
			realHome:   realHome,
			target:     opts.Target,
			shadow:     shadow,
			onProgress: opts.OnProgress,
			lang:       opts.Lang,
		}, nil

	case model.HarnessCommand:
		return &commandStep{
			h:         h,
			adapters:  stepAdapters,
			homeDir:   effectiveBase,
			backupDir: filepath.Join(effectiveBase, ".active-stack", "backups", "commands", h.ID),
		}, nil

	default:
		return nil, fmt.Errorf("unknown harness type %q for harness %q", h.Type, h.ID)
	}
}

type projectTargetAdapter struct {
	AgentAdapter
	base string
}

func (a projectTargetAdapter) InstallTarget() model.InstallTarget { return model.Project }

func (a projectTargetAdapter) ConfigDelivery() model.ConfigDelivery {
	if a.Agent() == model.AgentCodex {
		return model.ConfigDeliveryInstructions
	}
	return a.AgentAdapter.ConfigDelivery()
}

func (a projectTargetAdapter) paths() model.AgentPaths {
	return a.AgentAdapter.PathsFor(a.base, model.Project)
}
func (a projectTargetAdapter) InstructionsPath(string) string { return a.paths().InstructionsPath }
func (a projectTargetAdapter) SkillsDir(string) string        { return a.paths().SkillsDir }
func (a projectTargetAdapter) CommandsDir(string) string      { return a.paths().CommandsDir }
func (a projectTargetAdapter) SettingsPath(string) string     { return a.paths().SettingsPath }
func (a projectTargetAdapter) MCPConfigPath(_ string, server string) string {
	return a.paths().MCPConfigPath(server)
}
func (a projectTargetAdapter) MCPStrategy() external.MCPStrategy {
	switch a.paths().MCPStrategy {
	case model.MCPStrategyMergeIntoSettings, model.MCPStrategySingleFileMerge:
		return external.StrategyMergeIntoSettings
	case model.MCPStrategyMergeIntoTOML:
		return external.StrategyMergeIntoTOML
	default:
		return external.StrategySeparateFile
	}
}

// manifestReceiver is implemented by steps that need the snapshot manifest for
// rollback. The manifest is set after Prepare runs.
type manifestReceiver interface {
	setManifest(m *backup.Manifest)
}

// verifyStep wraps the optional verify hook as the final Apply step.
// VerifyStepID is the id of the last step, which checks the install.
const VerifyStepID = "verify-hook"

type verifyStep struct {
	fn         func() error
	onProgress pipeline.ProgressFunc
}

func (s *verifyStep) ID() string { return VerifyStepID }

// Run shows the warnings as a degraded step, like the best-effort skills.
func (s *verifyStep) Run() error {
	err := s.fn()
	var warnings *verify.Warnings
	if !errors.As(err, &warnings) {
		return err
	}
	if s.onProgress != nil {
		s.onProgress(pipeline.ProgressEvent{StepID: s.ID(), Stage: pipeline.StageApply, Status: pipeline.StepStatusDegraded, Err: err})
	} else {
		fmt.Fprintln(os.Stderr, err)
	}
	return nil
}

// skillRunner is the interface required by skill.NewInstaller.
type skillRunner interface {
	Run(ctx context.Context, args []string) error
}

// addManagedSkillPaths registers the managed skill directory for the snapshot:
// its files and directories when it exists (so a rollback can restore them), a
// directory hint when it does not (so a rollback removes what the install created).
func addManagedSkillPaths(dir string, addFile, addDir func(string)) {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		addDir(dir)
		return
	}
	addDir(dir)
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || p == dir {
			return nil
		}
		if d.IsDir() {
			addDir(p)
		} else {
			addFile(p)
		}
		return nil
	})
}
