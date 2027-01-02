package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/agents/claude"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	cmdinstaller "github.com/Group-Active-IA/active-stack/internal/harness/command"
	cfginstaller "github.com/Group-Active-IA/active-stack/internal/harness/config"
	perminstaller "github.com/Group-Active-IA/active-stack/internal/harness/config/permissions"
	extinstaller "github.com/Group-Active-IA/active-stack/internal/harness/external"
	skillinstaller "github.com/Group-Active-IA/active-stack/internal/harness/skill"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/system"
)

// ─────────────────────────────────────────────────────────────────
// snapshotStep — Prepare stage; creates the backup snapshot.
// ─────────────────────────────────────────────────────────────────

type snapshotStep struct {
	id          string
	paths       []string
	snapDir     string
	snapCreate  func(dir string, paths []string) (backup.Manifest, error)
	manifestOut *backup.Manifest // written after Run so Apply steps can rollback
}

func (s *snapshotStep) ID() string { return s.id }

func (s *snapshotStep) Run() error {
	manifest, err := s.snapCreate(s.snapDir, s.paths)
	if err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	if s.manifestOut != nil {
		*s.manifestOut = manifest
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────
// externalStep — wraps external.Install.
// ─────────────────────────────────────────────────────────────────

// externalInstallFn is the backing function for external installation.
// It is a package-level variable so tests can inject a fake.
var externalInstallFn = func(
	ctx context.Context,
	h model.Harness,
	profile system.PlatformProfile,
	adapters []extinstaller.AgentAdapter,
	homeDir string,
	downloadFn extinstaller.DownloadEventFunc,
) (extinstaller.Result, error) {
	return extinstaller.Install(ctx, h, profile, adapters, homeDir, downloadFn)
}

type externalStep struct {
	h          model.Harness
	adapters   []AgentAdapter
	homeDir    string
	profile    system.PlatformProfile
	manifest   *backup.Manifest
	onDownload DownloadEventFunc
}

func (s *externalStep) ID() string                     { return "external:" + s.h.ID }
func (s *externalStep) setManifest(m *backup.Manifest) { s.manifest = m }

func (s *externalStep) Run() error {
	ext := toExternalAdapters(s.adapters)
	var downloadFn extinstaller.DownloadEventFunc
	if s.onDownload != nil {
		stepID := s.ID()
		downloadFn = func(ev extinstaller.DownloadEvent) {
			s.onDownload(DownloadEvent{
				StepID:  stepID,
				Type:    string(ev.Type),
				URL:     ev.URL,
				Message: ev.Message,
			})
		}
	}
	_, err := externalInstallFn(context.Background(), s.h, s.profile, ext, s.homeDir, downloadFn)
	return err
}

func (s *externalStep) Rollback() error {
	if s.manifest == nil {
		return nil
	}
	return restoreFn(*s.manifest)
}

// ─────────────────────────────────────────────────────────────────
// skillStep — wraps skill.NewInstaller(...).Install.
// ─────────────────────────────────────────────────────────────────

// skillInstallFn is the backing function for skill installation.
// It is a package-level variable so tests can inject a fake.
var skillInstallFn = func(
	runner skillRunner,
	embeddedFS fs.FS,
	ctx context.Context,
	h model.Harness,
	adapters []skillinstaller.AgentAdapter,
	homeDir, backupDir string,
) ([]skillinstaller.Result, error) {
	ins := skillinstaller.NewInstaller(runner, embeddedFS)
	return ins.Install(ctx, h, adapters, homeDir, backupDir)
}

type skillStep struct {
	h          model.Harness
	adapters   []AgentAdapter
	homeDir    string
	backupDir  string
	embeddedFS fs.FS
	runner     skillRunner
	manifest   *backup.Manifest
	existing   map[string]map[string]bool // content of the skill before the install, by directory
	// bestEffort mirrors h.BestEffort: when true a Run() failure is soft
	// (warning emitted, nil returned) so the pipeline does not abort/rollback.
	bestEffort bool
	// onProgress is the optional progress callback forwarded from Options.
	// When non-nil it receives a warning ProgressEvent on best-effort failure.
	onProgress pipeline.ProgressFunc
}

func (s *skillStep) ID() string                     { return "skill:" + s.h.ID }
func (s *skillStep) setManifest(m *backup.Manifest) { s.manifest = m }

func (s *skillStep) Run() error {
	s.rememberExisting()
	skill := toSkillAdapters(s.adapters)
	_, err := skillInstallFn(s.runner, s.embeddedFS, context.Background(), s.h, skill, s.homeDir, s.backupDir)
	if err == nil {
		return nil
	}
	if !s.bestEffort {
		return err
	}
	// Best-effort: emit a degraded event (C-32: distinct from hard failure) and
	// return nil so the pipeline continues. The degraded status is NOT the same
	// as StepStatusFailed — it must not be conflated with an abort-causing failure.
	warningMsg := fmt.Sprintf("[best-effort] skill %q install failed (continuing): %v", s.h.ID, err)
	if s.onProgress != nil {
		s.onProgress(pipeline.ProgressEvent{
			StepID: s.ID(),
			Stage:  pipeline.StageApply,
			Status: pipeline.StepStatusDegraded,
			Err:    fmt.Errorf("%s", warningMsg),
		})
	} else {
		fmt.Fprintln(os.Stderr, warningMsg)
	}
	return nil
}

func (s *skillStep) Rollback() error {
	if s.manifest == nil {
		return nil
	}
	return errors.Join(restoreFn(*s.manifest), s.removeAdded())
}

// rememberExisting lists what each skill directory that is already there holds.
func (s *skillStep) rememberExisting() {
	s.existing = map[string]map[string]bool{}
	for _, a := range s.adapters {
		dir := filepath.Join(a.SkillsDir(s.homeDir), s.h.ID)
		if a.SkillsDir(s.homeDir) == "" || !s.h.SupportsAgent(a.Agent()) {
			continue
		}
		paths := map[string]bool{}
		if err := filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
			paths[path] = true
			return err
		}); err == nil {
			s.existing[dir] = paths
		}
	}
}

// removeAdded takes out of those directories what the install added. The
// snapshot brings back their files but does not know about the new ones.
func (s *skillStep) removeAdded() error {
	var errs []error
	for dir, existing := range s.existing {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || existing[path] {
				return err
			}
			if err := os.RemoveAll(path); err != nil {
				return err
			}
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("remove what the install added to %q: %w", dir, err))
		}
	}
	return errors.Join(errs...)
}

// ─────────────────────────────────────────────────────────────────
// configStep — wraps config.Install.
// ─────────────────────────────────────────────────────────────────

// configInstallFn is the backing function for config installation.
// It is a package-level variable so tests can inject a fake.
var configInstallFn = func(
	h model.Harness,
	adapters []cfginstaller.AgentAdapter,
	homeDir string,
	opts cfginstaller.InstallOptions,
) (cfginstaller.Result, error) {
	return cfginstaller.InstallWith(h, adapters, homeDir, opts)
}

// claudeDetectFn reports the installed Claude Code version for the layered
// delivery. Production uses claude.Detect; tests inject a fixed result so the
// install does not depend on the claude binary of the machine.
var claudeDetectFn = claude.Detect

type configStep struct {
	h              model.Harness
	adapters       []AgentAdapter
	homeDir        string
	manifest       *backup.Manifest
	managedWrites  map[string]cfginstaller.ManagedWriteState
	managedParents map[string]os.FileInfo
	realHome       string
	target         model.InstallTarget
	shadow         map[model.Agent]string
	onProgress     pipeline.ProgressFunc
	lang           i18n.Lang
}

func (s *configStep) ID() string                     { return "config:" + s.h.ID }
func (s *configStep) setManifest(m *backup.Manifest) { s.manifest = m }

func (s *configStep) Run() error {
	cfg := toConfigAdapters(s.adapters)
	s.managedParents = map[string]os.FileInfo{}
	if s.manifest != nil {
		for _, entry := range s.manifest.Entries {
			s.rememberManagedParents(entry.OriginalPath)
		}
	}
	result, err := configInstallFn(s.h, cfg, s.homeDir, cfginstaller.InstallOptions{Home: s.realHome, Target: s.target, ShadowSkillsDir: s.shadow, DetectVersion: claudeDetectFn})
	s.managedWrites = result.ManagedWrites
	for path := range s.managedWrites {
		s.rememberManagedParents(path)
	}
	if s.manifest != nil {
		for path, state := range result.ManagedWrites {
			if state.Exists {
				s.manifest.GuardRollback(path, state.Hash)
			} else {
				s.manifest.GuardRollbackAbsent(path)
			}
		}
	}
	if err == nil {
		s.report(result)
	}
	return err
}

// report surfaces the installer warnings and, for the layered Claude delivery,
// the BREAKING notice (and the manual cleanup hint for a Project target).
func (s *configStep) report(res cfginstaller.Result) {
	for _, w := range res.Warnings {
		if strings.HasPrefix(w, "Codex Project uses legacy coordinator instructions ") {
			fmt.Fprintln(os.Stderr, w)
		} else {
			s.notice("warning: " + w)
		}
	}
	for _, a := range s.adapters {
		if a.Agent() != model.AgentClaude || res.Modes[a.Agent()] != "skill" {
			continue
		}
		s.notice(i18n.T(s.lang, "claude.breaking.notice"))
		if s.target == model.Project {
			skill := filepath.Join(a.SkillsDir(s.homeDir), s.h.ID)
			s.notice(i18n.Tf(s.lang, "install.project.manual_cleanup", skill, a.InstructionsPath(s.homeDir)))
		}
	}
}

// notice emits a non-fatal message through the progress channel (stderr when
// there is none), the same way best-effort steps do.
func (s *configStep) notice(msg string) {
	if s.onProgress != nil {
		s.onProgress(pipeline.ProgressEvent{
			StepID: s.ID(),
			Stage:  pipeline.StageApply,
			Status: pipeline.StepStatusDegraded,
			Err:    fmt.Errorf("%s", msg),
		})
		return
	}
	fmt.Fprintln(os.Stderr, msg)
}

func (s *configStep) Rollback() error {
	if s.manifest == nil {
		return nil
	}
	for path := range s.managedWrites {
		if s.manifest.AlreadyRestored(path) {
			continue // its directories can be gone: that is the restore, not an edit
		}
		for dir := filepath.Dir(path); dir != s.homeDir && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			previous, ok := s.managedParents[dir]
			if !ok {
				continue
			}
			current, err := os.Lstat(dir)
			if err != nil || !current.IsDir() || !os.SameFile(previous, current) {
				s.manifest.GuardRollback(path, [32]byte{})
				break
			}
		}
	}
	// A shared snapshot can contain a newly created skills directory. Protect
	// unrecorded files before legacy restore considers deleting that directory.
	known := map[string]bool{}
	for _, entry := range s.manifest.Entries {
		if !entry.IsDir {
			known[filepath.Clean(entry.OriginalPath)] = true
		}
	}
	for path := range s.managedWrites {
		known[filepath.Clean(path)] = true
	}
	for _, entry := range s.manifest.Entries {
		if !entry.IsDir || entry.Existed {
			continue
		}
		directory := filepath.Clean(entry.OriginalPath)
		relevant := false
		for path := range s.managedWrites {
			relative, err := filepath.Rel(directory, path)
			if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
				relevant = true
				break
			}
		}
		if !relevant {
			continue
		}
		err := filepath.WalkDir(directory, func(path string, info fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && !known[filepath.Clean(path)] {
				s.manifest.GuardRollback(path, [32]byte{})
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			s.manifest.GuardRollback(directory, [32]byte{})
		}
	}
	return restoreFn(*s.manifest)
}

func (s *configStep) rememberManagedParents(path string) {
	for dir := filepath.Dir(path); dir != s.homeDir && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if _, ok := s.managedParents[dir]; ok {
			continue
		}
		if info, err := os.Lstat(dir); err == nil {
			s.managedParents[dir] = info
		}
	}
}

// ─────────────────────────────────────────────────────────────────
// permissionsStep — wraps permissions.Install.
// ─────────────────────────────────────────────────────────────────

// permissionsInstallFn is the backing function for permissions installation.
// It is a package-level variable so tests can inject a fake.
var permissionsInstallFn = func(
	homeDir string,
	adapters []perminstaller.PermissionsAdapter,
	tier model.PermissionTier,
) (perminstaller.Result, error) {
	return perminstaller.Install(homeDir, adapters, tier)
}

type permissionsStep struct {
	h        model.Harness
	adapters []AgentAdapter
	homeDir  string
	tier     model.PermissionTier
	manifest *backup.Manifest
}

func (s *permissionsStep) ID() string                     { return "permissions:" + s.h.ID }
func (s *permissionsStep) setManifest(m *backup.Manifest) { s.manifest = m }

func (s *permissionsStep) Run() error {
	perm := toPermissionsAdapters(s.adapters)
	result, err := permissionsInstallFn(s.homeDir, perm, s.tier)
	if s.manifest != nil {
		for path, digest := range result.CodexStrictWrites {
			s.manifest.GuardRollback(path, digest)
		}
	}
	return err
}

func (s *permissionsStep) Rollback() error {
	if s.manifest == nil {
		return nil
	}
	return restoreFn(*s.manifest)
}

// ─────────────────────────────────────────────────────────────────
// mcpWriteStep — writes a single model.MCP to the agent's project
// config path and merges it idempotently (C-28 D5).
// Governance ALTO: backup before write + Rollback() restores snapshot.
// ─────────────────────────────────────────────────────────────────

// writeMCPEntry writes a project-scoped MCP entry to the given config path
// using the resolved strategy. For MCPStrategySingleFileMerge (Claude project),
// it delegates to external.WriteMCPProjectEntry which handles backup + merge.
// The snapshotDir is derived from the configPath's parent directory.
func writeMCPEntry(mcp model.MCP, configPath string, strategy model.MCPStrategy) error {
	switch strategy {
	case model.MCPStrategySingleFileMerge, model.MCPStrategyMergeIntoSettings:
		// Both project merge strategies use the same write path:
		// backup + MergeJSONObjects + WriteFileAtomic.
		snapshotDir := filepath.Join(filepath.Dir(configPath), ".active-stack", "backups", "mcp", mcp.Name)
		_, err := extinstaller.WriteMCPProjectEntry(mcp, configPath, snapshotDir)
		return err
	case model.MCPStrategyMergeIntoTOML:
		snapshotDir := filepath.Join(filepath.Dir(configPath), ".active-stack", "backups", "mcp", mcp.Name)
		_, err := extinstaller.WriteCodexMCPProjectEntry(mcp, configPath, snapshotDir)
		return err
	default:
		// MCPStrategySeparateFile (machine target) is handled by the existing
		// harness-based installMCP flow, not by starter MCP wiring.
		return fmt.Errorf("writeMCPEntry: strategy %d not supported for starter MCPs", strategy)
	}
}

// mcpWriteFn is the backing function for writing a project MCP entry.
// It is a package-level variable so tests can inject a fake.
var mcpWriteFn = func(
	mcp model.MCP,
	configPath string,
	strategy model.MCPStrategy,
) error {
	return writeMCPEntry(mcp, configPath, strategy)
}

type mcpWriteStep struct {
	id         string
	mcp        model.MCP
	configPath string
	strategy   model.MCPStrategy
	manifest   *backup.Manifest
}

func (s *mcpWriteStep) ID() string                     { return s.id }
func (s *mcpWriteStep) setManifest(m *backup.Manifest) { s.manifest = m }

func (s *mcpWriteStep) Run() error {
	return mcpWriteFn(s.mcp, s.configPath, s.strategy)
}

func (s *mcpWriteStep) Rollback() error {
	if s.manifest == nil {
		return nil
	}
	return restoreFn(*s.manifest)
}

// ─────────────────────────────────────────────────────────────────
// Adapter coercion helpers
// ─────────────────────────────────────────────────────────────────

// toExternalAdapters narrows the full AgentAdapter to external.AgentAdapter.
func toExternalAdapters(adapters []AgentAdapter) []extinstaller.AgentAdapter {
	out := make([]extinstaller.AgentAdapter, len(adapters))
	for i, a := range adapters {
		out[i] = a
	}
	return out
}

// toSkillAdapters narrows the full AgentAdapter to skill.AgentAdapter.
func toSkillAdapters(adapters []AgentAdapter) []skillinstaller.AgentAdapter {
	out := make([]skillinstaller.AgentAdapter, len(adapters))
	for i, a := range adapters {
		out[i] = a
	}
	return out
}

// toConfigAdapters narrows the full AgentAdapter to config.AgentAdapter.
func toConfigAdapters(adapters []AgentAdapter) []cfginstaller.AgentAdapter {
	out := make([]cfginstaller.AgentAdapter, len(adapters))
	for i, a := range adapters {
		out[i] = a
	}
	return out
}

// toPermissionsAdapters narrows the full AgentAdapter to permissions.PermissionsAdapter.
func toPermissionsAdapters(adapters []AgentAdapter) []perminstaller.PermissionsAdapter {
	out := make([]perminstaller.PermissionsAdapter, len(adapters))
	for i, a := range adapters {
		out[i] = a
	}
	return out
}

// toCommandAdapters narrows the full AgentAdapter to command.AgentAdapter.
func toCommandAdapters(adapters []AgentAdapter) []cmdinstaller.AgentAdapter {
	out := make([]cmdinstaller.AgentAdapter, len(adapters))
	for i, a := range adapters {
		out[i] = a
	}
	return out
}

// ─────────────────────────────────────────────────────────────────
// commandStep — materializes a slash-command file per focused agent.
// Added in C-31 (HarnessCommand / TBD-2 option a).
// Governance ALTO: backup before write + Rollback() via snapshot manifest.
// ─────────────────────────────────────────────────────────────────

// commandInstallFn is the backing function for command installation.
// It is a package-level variable so tests can inject a fake without real writes.
var commandInstallFn = func(
	adapters []AgentAdapter,
	homeDir, backupDir string,
) error {
	ins := cmdinstaller.NewInstaller(embeddedCommandsFS)
	cmdAdapters := toCommandAdapters(adapters)
	_, err := ins.Install(cmdAdapters, homeDir, backupDir)
	return err
}

// embeddedCommandsFS is the fs.FS for command assets. It is set via
// WithEmbeddedCommandsFS so the production binary passes assets.CommandsFS.
// When nil, commandInstallFn falls back to an empty FS (nothing installed).
var embeddedCommandsFS fs.FS

type commandStep struct {
	h         model.Harness
	adapters  []AgentAdapter
	homeDir   string
	backupDir string
	manifest  *backup.Manifest
}

func (s *commandStep) ID() string                     { return "command:" + s.h.ID }
func (s *commandStep) setManifest(m *backup.Manifest) { s.manifest = m }

func (s *commandStep) Run() error {
	return commandInstallFn(s.adapters, s.homeDir, s.backupDir)
}

func (s *commandStep) Rollback() error {
	if s.manifest == nil {
		return nil
	}
	return restoreFn(*s.manifest)
}
