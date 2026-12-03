package command

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
)

// Installer materializes slash-command files from the embedded CommandsFS into
// each focused agent's command directory. It mirrors internal/harness/skill.Installer.
//
// Governance ALTO: snapshot before write (backup); idempotent content-hash skip.
type Installer struct {
	commandsFS fs.FS
}

// NewInstaller creates a new command Installer.
// commandsFS is the embedded FS (assets.CommandsFS) containing the per-agent
// command .md files under commands/<variantKey>/...
func NewInstaller(commandsFS fs.FS) *Installer {
	return &Installer{commandsFS: commandsFS}
}

// Install materializes the command file for each adapter that provides a
// non-empty command directory. An empty CommandsDir() skips the adapter silently.
//
// Parameters:
//   - adapters: per-agent adapters; adapters with empty CommandsDir are skipped.
//   - homeDir: user's home directory, passed to adapter.CommandsDir.
//   - backupDir: parent directory for pre-overwrite backup snapshots.
//
// The per-agent asset path is derived from adapter.VariantKey():
//
//	commands/<variantKey>/<relPath>
//
// where relPath is determined by the per-agent naming convention
// (see assetAndRelPathForVariant).
func (ins *Installer) Install(
	adapters []AgentAdapter,
	homeDir, backupDir string,
) ([]Result, error) {
	return ins.InstallForHarness(starterCommand, adapters, homeDir, backupDir)
}

const starterCommand = "starter-add-command"

// GUICommand is the catalog ID of the managed panel command.
const GUICommand = "ui-command"

// InstallForHarness materializes only the files owned by harnessID.
func (ins *Installer) InstallForHarness(
	harnessID string, adapters []AgentAdapter, homeDir, backupDir string,
) ([]Result, error) {
	results, _, err := ins.installWithRollback(harnessID, adapters, homeDir, backupDir, backupDir)
	return results, err
}

// InstallManagedWithRollback materializes the GUI commands and returns a guarded inverse.
func (ins *Installer) InstallManagedWithRollback(adapters []AgentAdapter, base, backupHome string) (func() error, error) {
	_, undo, err := ins.installWithRollback(GUICommand, adapters, base, backupHome, ManagedBackupDir(backupHome))
	return undo, err
}

func (ins *Installer) installWithRollback(
	harnessID string, adapters []AgentAdapter, homeDir, backupBase, backupDir string,
) ([]Result, func() error, error) {
	if ins.commandsFS == nil {
		return nil, nil, fmt.Errorf("command installer: commandsFS is nil")
	}
	if harnessID != starterCommand && harnessID != GUICommand {
		return nil, nil, fmt.Errorf("command installer: unknown harness %q", harnessID)
	}

	var results []Result
	var changes []func() error
	for _, adapter := range adapters {
		commandsDir := adapter.CommandsDir(homeDir)
		if commandsDir == "" {
			// This adapter does not support commands — skip silently.
			continue
		}

		result, undo, err := ins.installForAdapter(harnessID, adapter, homeDir, commandsDir, backupBase, backupDir)
		if err != nil {
			return nil, nil, rollbackChanges(fmt.Errorf("agent %q: %w", adapter.Agent(), err), changes)
		}
		if undo != nil {
			changes = append(changes, undo)
		}
		if result.CommandPath != "" {
			results = append(results, result)
		}
	}
	return results, func() error { return rollbackChanges(nil, changes) }, nil
}

// installForAdapter reads the embedded asset for the adapter's variant and
// writes it idempotently (with backup-before-overwrite) to the commands directory.
func (ins *Installer) installForAdapter(
	harnessID string,
	adapter AgentAdapter,
	base, commandsDir, backupBase, backupDir string,
) (Result, func() error, error) {
	variantKey := adapter.VariantKey()
	relPath := RelPathForHarness(harnessID, variantKey)
	if relPath == "" {
		// Unknown variant — no asset available; skip silently.
		return Result{}, nil, nil
	}
	assetPath := "commands/" + variantKey + "/" + filepath.ToSlash(relPath)

	content, err := fs.ReadFile(ins.commandsFS, assetPath)
	if err != nil {
		return Result{}, nil, fmt.Errorf("command: embedded asset not found at %q: %w", assetPath, err)
	}

	destFile := filepath.Join(commandsDir, relPath)
	if harnessID == GUICommand {
		return installManaged(harnessID, base, commandsDir, relPath, backupBase, backupDir, content)
	}

	// Idempotence check: skip if content is byte-identical.
	identical, err := checkIdempotent(destFile, content)
	if err != nil {
		return Result{}, nil, err
	}
	if identical {
		return Result{CommandPath: destFile, AlreadyInstalled: true}, nil, nil
	}

	// Backup existing file if it exists (governance ALTO).
	if _, statErr := os.Stat(destFile); statErr == nil {
		if backupErr := snapshotCommandFile(backupDir, destFile, adapter.VariantKey()); backupErr != nil {
			return Result{}, nil, backupErr
		}
	}

	// Write the command file.
	if err := os.MkdirAll(filepath.Dir(destFile), 0o755); err != nil {
		return Result{}, nil, fmt.Errorf("command: mkdir %q: %w", filepath.Dir(destFile), err)
	}
	if err := os.WriteFile(destFile, content, 0o644); err != nil {
		return Result{}, nil, fmt.Errorf("command: write %q: %w", destFile, err)
	}

	return Result{CommandPath: destFile}, nil, nil
}

// RelPathForVariant returns the relative file path (under commandsDir) for
// the given agent variant key. This is the single authoritative source of the
// per-agent naming convention, used by both the command installer and the
// uninstall engine (DRY — one place to change when naming evolves):
//
//	claude   → "active/starter-add.md"  (namespaced; invoked as /active:starter-add)
//	opencode → "active-starter-add.md"  (flat, hyphenated; invoked as /active-starter-add)
//
// An unknown variantKey returns "" — the caller must skip silently.
func RelPathForVariant(variantKey string) string {
	return RelPathForHarness(starterCommand, variantKey)
}

// RelPathForHarness is shared by installation, snapshots and uninstall.
// Unknown harness or agent combinations have no destination.
func RelPathForHarness(harnessID, variantKey string) string {
	var name string
	switch harnessID {
	case starterCommand:
		name = "starter-add"
	case GUICommand:
		name = "ui"
	default:
		return ""
	}
	switch variantKey {
	case "claude":
		return filepath.Join("active", name+".md")
	case "opencode":
		return "active-" + name + ".md"
	default:
		return ""
	}
}

// snapshotCommandFile backs up the existing command file at destFile into a
// timestamped sub-directory inside backupDir, before the file is overwritten.
// Mirrors snapshotSkillDir from internal/harness/skill/idempotent.go.
func snapshotCommandFile(backupDir, destFile, variantKey string) error {
	snapName := fmt.Sprintf("%s-cmd-%s", time.Now().UTC().Format("20060102-150405"), variantKey)
	snapDir := filepath.Join(backupDir, snapName)

	s := backup.NewSnapshotter()
	if _, err := s.Create(snapDir, []string{destFile}); err != nil {
		return fmt.Errorf("command: snapshot %q: %w", destFile, err)
	}
	return nil
}
