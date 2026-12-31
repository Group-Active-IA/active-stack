// Package uninstall wires the headless uninstall flow:
// catalog selection → backup snapshot → reversal steps.
// It mirrors the structure of internal/install (Intent → BuildPlan → Plan).
package uninstall

import (
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

// Strategy controls how the uninstall reverses an installation.
type Strategy string

const (
	// StrategyTargeted reverses each harness individually:
	// marker removal for config harnesses, skill-dir removal for skill harnesses.
	StrategyTargeted Strategy = "targeted"
	// StrategyRestore performs a full restore from the install-time backup manifest,
	// reverting all agent config to the pre-install state.
	StrategyRestore Strategy = "restore"
)

// Intent describes what the user wants to uninstall.
type Intent struct {
	// Agents is the ordered list of agents to target.
	Agents []model.Agent
	// Mode selects the harness bundle (Lite, Full, or Custom).
	Mode model.InstallMode
	// Custom lists explicit harness IDs when Mode == ModeCustom.
	Custom []string
	// Strategy controls the reversal mechanism (targeted or restore).
	Strategy Strategy
}

// Catalog is the read interface consumed by BuildPlan.
// It is satisfied by *catalog.Catalog from internal/catalog.
// Mirrored from internal/install — do NOT import the install package.
type Catalog interface {
	ByID(id string) (model.Harness, bool)
	ForMode(m model.InstallMode) []model.Harness
	ForAgent(a model.Agent) []model.Harness
}

// AgentAdapter is the superset interface needed by the uninstall steps.
// It is satisfied by agents.Adapter from internal/agents.
// Mirrored from internal/install — do NOT import the install package.
type AgentAdapter interface {
	Agent() model.Agent
	InstructionsPath(homeDir string) string
	SkillsDir(homeDir string) string
	SettingsPath(homeDir string) string
	ConfigDelivery() model.ConfigDelivery
	// CommandsDir returns the path to the agent's slash-command directory.
	// An empty string signals that this agent does not support commands.
	// Added to support HarnessCommand uninstall (C-bugfix).
	CommandsDir(homeDir string) string
	// VariantKey returns the asset base key used to select the per-agent
	// command asset path (e.g. "claude", "opencode"). Used by the command
	// uninstall step to compute the correct file path via command.RelPathForVariant.
	VariantKey() string
}

// Registry maps agents to their adapters. It is satisfied by *agents.Registry.
// Mirrored from internal/install — do NOT import the install package.
type Registry interface {
	Get(agent model.Agent) (AgentAdapter, bool)
}

// Options carries the dependencies and configuration for BuildPlan.
type Options struct {
	// HomeDir is the user's home directory, passed to adapters for path resolution.
	HomeDir string
	// Registry maps agents to their concrete adapters.
	Registry Registry
	// OnProgress receives progress events during uninstall.
	// When nil no progress events are emitted.
	OnProgress pipeline.ProgressFunc
	// RestoreManifest is the install-time backup manifest to use when
	// Intent.Strategy == StrategyRestore. Ignored for StrategyTargeted.
	RestoreManifest *backup.Manifest
	// OverwriteEdited confirms restoring managed files (CLAUDE.md, skill files)
	// edited after the migration; --yes does not imply it (claude-native-opsx 7.2).
	OverwriteEdited bool
	// ManagedSkills lists, per agent, the skill directories recorded as installed
	// by the stack. A skill directory missing from it is never removed: it can be
	// the user's own skill with the same name.
	ManagedSkills map[model.Agent][]string
}

func (o Options) managesSkill(agent model.Agent, path string) bool {
	for _, managed := range o.ManagedSkills[agent] {
		if samePath(managed, path) {
			return true
		}
	}
	return false
}

// samePath compares two paths that can be written differently: the record holds
// absolute ones, --home can be relative, and Windows ignores letter case.
func samePath(a, b string) bool {
	if absolute, err := filepath.Abs(a); err == nil {
		a = absolute
	}
	if absolute, err := filepath.Abs(b); err == nil {
		b = absolute
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// Plan is the output of BuildPlan. It combines the pipeline.StagePlan with
// the ProgressFunc so callers can wire both into the Orchestrator.
type Plan struct {
	// StagePlan is the pipeline-ready execution plan.
	pipeline.StagePlan
	// OnProgress is the ProgressFunc from Options, ready to wire into
	// pipeline.NewOrchestrator via pipeline.WithProgressFunc.
	OnProgress pipeline.ProgressFunc
}
