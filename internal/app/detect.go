package app

import (
	"context"

	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
)

// DetectAgents scans homeDir for agent config directories and returns the
// detected agent ids, WITHOUT filtering by adapter registration. Moved from
// cmd/active-stack/headless/windows.go's detectAgents (design.md D3, table
// row "Detectar carpetas de configuración de agentes y filtrar por adaptador
// registrado"; tasks.md 4.1).
//
// Prefer SupportedAgents over this in any caller whose result feeds back
// into install.BuildPlan or uninstall.BuildPlan — see SupportedAgents' doc
// comment for why.
func DetectAgents(homeDir string) []model.Agent {
	states := system.ScanConfigs(homeDir)
	detected := make([]model.Agent, 0, len(states))
	for _, state := range states {
		if !state.Exists || !state.IsDirectory {
			continue
		}
		if agent, ok := configStateAgent(state.Agent); ok {
			detected = append(detected, agent)
		}
	}
	return detected
}

// SupportedAgents is DetectAgents filtered down to agents that have a
// registered adapter in reg. A nil reg returns the unfiltered set, mirroring
// cmd/active-stack/headless/windows.go's detectSupportedAgents.
//
// This mirrors tui.AvailableAgentsList and prevents "no adapter registered
// for agent X" failures in BuildPlan when the user selects an agent detected
// on the machine (e.g. an empty/leftover config dir for gemini or
// antigravity) but not yet fully implemented by the installer.
func SupportedAgents(homeDir string, reg install.Registry) []model.Agent {
	all := DetectAgents(homeDir)
	if reg == nil {
		return all
	}
	supported := make([]model.Agent, 0, len(all))
	for _, agent := range all {
		if _, ok := reg.Get(agent); ok {
			supported = append(supported, agent)
		}
	}
	return supported
}

// configStateAgent maps a system.ConfigState.Agent id (the config-dir
// identifier scanned by system.ScanConfigs) to its model.Agent, if
// recognized. Moved verbatim from headless.configStateAgent.
func configStateAgent(id string) (model.Agent, bool) {
	switch id {
	case "claude-code":
		return model.AgentClaude, true
	case "opencode":
		return model.AgentOpenCode, true
	case "gemini-cli":
		return model.AgentGemini, true
	case "cursor":
		return model.AgentCursor, true
	case "vscode-copilot":
		return model.AgentVSCode, true
	case "codex":
		return model.AgentCodex, true
	case "antigravity":
		return model.AgentAntigravity, true
	case "windsurf":
		return model.AgentWindsurf, true
	default:
		return "", false
	}
}

// Machine is the result of DetectMachine: the supported-agent set plus the
// full system/dependency detection (design.md D3).
type Machine struct {
	Agents    []model.Agent
	Detection system.DetectionResult
}

// MachineDeps lets DetectMachine's system detector be swapped in tests. A
// nil Detect defaults to system.Detect (design.md D3, D7).
type MachineDeps struct {
	Detect func(context.Context) (system.DetectionResult, error)
}

// DetectMachine detects the supported agents and runs the system/dependency
// detector, swallowing a detector error into a zero-value
// system.DetectionResult — mirrors headless.RunWindowsDetect's current
// behavior (windows.go:125-137, design.md D7).
func DetectMachine(ctx context.Context, homeDir string, reg install.Registry, deps MachineDeps) Machine {
	detect := deps.Detect
	if detect == nil {
		detect = system.Detect
	}
	detection, err := detect(ctx)
	if err != nil {
		detection = system.DetectionResult{}
	}
	return Machine{
		Agents:    SupportedAgents(homeDir, reg),
		Detection: detection,
	}
}
