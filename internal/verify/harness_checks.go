package verify

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/agents/claude"
	"github.com/Group-Active-IA/active-stack/internal/harness/config"
	"github.com/Group-Active-IA/active-stack/internal/model"
	toml "github.com/pelletier/go-toml/v2"
)

// ChecksForHarness derives the verify.Check slice for a single harness,
// one check per (harness × adapter). It dispatches by HarnessType:
//
//   - skill    → SKILL.md exists and is non-empty in adapter.SkillsDir
//   - config   → idempotent marker present exactly once in InstructionsPath
//     (special case "permissions" → checks SettingsPath for key)
//   - external → MCP config parseable (hard) + binary in PATH (Soft)
//
// Paths are ALWAYS resolved via adapters — never hardcoded.
func ChecksForHarness(h model.Harness, adapters []Adapter, homeDir string, opts ...Option) []Check {
	o := newOptions(opts)
	var checks []Check
	for _, adapter := range adapters {
		// A harness is only installed for the agents it supports; verifying it
		// elsewhere would be a false failure.
		if !h.SupportsAgent(adapter.Agent()) {
			continue
		}
		checks = append(checks, checksForHarnessAdapter(h, adapter, homeDir, o)...)
	}
	if h.ID == engramCloudID && h.Type == model.HarnessConfig {
		checks = append(checks, cloudGlobalChecks(adapters, homeDir, o)...)
	}
	return checks
}

// checksForHarnessAdapter derives checks for one (harness, adapter) pair.
func checksForHarnessAdapter(h model.Harness, adapter Adapter, homeDir string, o options) []Check {
	switch h.Type {
	case model.HarnessSkill:
		return checkSkill(h, adapter, homeDir)
	case model.HarnessConfig:
		if h.ID == "permissions" {
			return checkPermissions(h, adapter, homeDir)
		}
		if h.ID == engramCloudID {
			return append(checkConfig(h, adapter, homeDir), cloudChecks(adapter, homeDir, o)...)
		}
		return checkConfig(h, adapter, homeDir)
	case model.HarnessExternal:
		return checkExternal(h, adapter, homeDir)
	default:
		return nil
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// skill checks
// ─────────────────────────────────────────────────────────────────────────────

func checkSkill(h model.Harness, adapter Adapter, homeDir string) []Check {
	skillsDir := adapter.SkillsDir(homeDir)
	agentID := string(adapter.Agent())

	return []Check{
		{
			ID:          fmt.Sprintf("skill:%s:%s", h.ID, agentID),
			Description: fmt.Sprintf("SKILL.md present and non-empty for %s/%s", agentID, h.ID),
			// A best-effort harness that failed to install is a warning, not a
			// hard failure: the operator was already warned at install time, and
			// the verify hook must not roll back a successful (soft) install.
			Soft: h.BestEffort,
			Run: func(_ context.Context) error {
				skillMD := filepath.Join(skillsDir, h.ID, "SKILL.md")
				info, err := os.Stat(skillMD)
				if err != nil {
					if os.IsNotExist(err) {
						return fmt.Errorf("SKILL.md not found at %q", skillMD)
					}
					return fmt.Errorf("stat SKILL.md: %w", err)
				}
				if info.Size() == 0 {
					return fmt.Errorf("SKILL.md is empty at %q", skillMD)
				}
				return nil
			},
		},
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// config checks
// ─────────────────────────────────────────────────────────────────────────────

// checkConfig verifies that the injected block's marker appears exactly once
// in the agent's instructions file. The section ID is the harness ID, the same
// one the config installer writes (internal/harness/config: Inject uses
// "sdd-orchestrator" for the orchestrator, installSection uses h.ID).
func checkConfig(h model.Harness, adapter Adapter, homeDir string) []Check {
	// A config harness that is not the orchestrator and has no registered
	// section fragment installs as an explicit no-op: there is nothing to verify
	// and no marker was written (engram-cloud before its section exists).
	if h.ID != "sdd-orchestrator" && !config.HasSectionFragment(h.ID) {
		return nil
	}
	if h.ID == "sdd-orchestrator" && adapter.Agent() == model.AgentCodex && adapter.ConfigDelivery() == model.ConfigDeliveryManagedSkill {
		return []Check{{
			ID:          fmt.Sprintf("config:%s:%s", h.ID, adapter.Agent()),
			Description: fmt.Sprintf("managed skill files, ownership and explicit invocation policy for %s", adapter.Agent()),
			Run: func(_ context.Context) error {
				return config.VerifyManagedSkill(h, adapter, homeDir)
			},
		}}
	}
	// Only the orchestrator is delivered as a primary agent. Section harnesses
	// such as design-mockups still write a marker to AGENTS.md on OpenCode.
	if h.ID == "sdd-orchestrator" && adapter.ConfigDelivery() == model.ConfigDeliveryPrimaryAgent {
		return checkPrimaryAgentConfig(h, adapter, homeDir)
	}

	if h.ID == "sdd-orchestrator" && adapter.ConfigDelivery() == model.ConfigDeliveryManagedSkill {
		if adapter.Agent() == model.AgentClaude {
			return checkManagedSkillConfig(h, adapter, homeDir)
		}
		return []Check{{ID: fmt.Sprintf("config:%s:%s", h.ID, adapter.Agent()), Run: func(context.Context) error {
			return fmt.Errorf("managed skill delivery unsupported for agent %q", adapter.Agent())
		}}}
	}

	instrPath := adapter.InstructionsPath(homeDir)
	agentID := string(adapter.Agent())
	openMarker := "<!-- active-stack:" + h.ID + " -->"

	return []Check{
		{
			ID:          fmt.Sprintf("config:%s:%s", h.ID, agentID),
			Description: fmt.Sprintf("idempotent marker present exactly once in %s instructions (%s)", agentID, h.ID),
			Run: func(_ context.Context) error {
				data, err := os.ReadFile(instrPath)
				if err != nil {
					if os.IsNotExist(err) {
						return fmt.Errorf("instructions file not found at %q", instrPath)
					}
					return fmt.Errorf("read instructions file: %w", err)
				}
				count := strings.Count(string(data), openMarker)
				switch {
				case count == 0:
					return fmt.Errorf("marker %q not found in %q (harness not installed?)", openMarker, instrPath)
				case count > 1:
					return fmt.Errorf("marker %q appears %d times in %q (idempotency violation)", openMarker, count, instrPath)
				}
				return nil
			},
		},
	}
}

// checkManagedSkillConfig verifies the layered Claude delivery (claude-native-opsx):
// with a compatible (or unverifiable) version the coordinator is a managed skill
// plus one universal block; with an insufficient or unknown version it stays as
// the legacy block and verify only warns. The skills dir is the one the adapter
// resolves for the target, so a Project adapter looks in <root>/.claude/skills.
func checkManagedSkillConfig(h model.Harness, adapter Adapter, homeDir string) []Check {
	instrPath := adapter.InstructionsPath(homeDir)
	skillDir := filepath.Join(adapter.SkillsDir(homeDir), h.ID)
	agentID := string(adapter.Agent())
	version := DetectClaudeVersion()

	readInstr := func() (string, error) {
		data, err := os.ReadFile(instrPath)
		if err != nil {
			return "", fmt.Errorf("read instructions file \"%s\": %w", instrPath, err)
		}
		return string(data), nil
	}

	if version.State == claude.VersionInsufficient || version.State == claude.VersionUnknown {
		legacyMarker := "<!-- active-stack:" + h.ID + " -->"
		return []Check{
			{
				ID:          fmt.Sprintf("config:%s:%s", h.ID, agentID),
				Description: fmt.Sprintf("coordinator delivered as the legacy block in %s instructions (legacy mode by version)", agentID),
				Run: func(_ context.Context) error {
					content, err := readInstr()
					if err != nil {
						return err
					}
					if n := strings.Count(content, legacyMarker); n != 1 {
						return fmt.Errorf("marker %q appears %d times in \"%s\", want exactly once", legacyMarker, n, instrPath)
					}
					return nil
				},
			},
			{
				ID:          fmt.Sprintf("config:%s:%s:version", h.ID, agentID),
				Description: "layered delivery needs a newer Claude Code",
				Soft:        true,
				Run: func(_ context.Context) error {
					return fmt.Errorf("legacy mode by version: %s (minimum %s)", describeVersion(version), version.Min)
				},
			},
		}
	}

	checks := []Check{
		{
			ID:          fmt.Sprintf("config:%s:%s", h.ID, agentID),
			Description: fmt.Sprintf("coordinator delivered as a skill (%s) plus one universal block in %s instructions", skillDir, agentID),
			Run: func(_ context.Context) error {
				skillMD, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
				if err != nil {
					return fmt.Errorf("SKILL.md not found at \"%s\": %w", filepath.Join(skillDir, "SKILL.md"), err)
				}
				if !strings.Contains(string(skillMD), "disable-model-invocation: true") {
					return fmt.Errorf("SKILL.md at \"%s\" does not declare disable-model-invocation: true", skillDir)
				}
				for _, module := range config.ExpectedModules(h.Toggles) {
					p := filepath.Join(skillDir, "modules", module+".md")
					if _, err := os.Stat(p); err != nil {
						return fmt.Errorf("module %q missing at \"%s\"", module, p)
					}
				}
				content, err := readInstr()
				if err != nil {
					return err
				}
				universal := "<!-- active-stack:" + config.UniversalSectionID + " -->"
				if n := strings.Count(content, universal); n != 1 {
					return fmt.Errorf("marker %q appears %d times in \"%s\", want exactly once", universal, n, instrPath)
				}
				if legacy := "<!-- active-stack:" + h.ID + " -->"; strings.Contains(content, legacy) {
					return fmt.Errorf("legacy marker %q still present in \"%s\"", legacy, instrPath)
				}
				return nil
			},
		},
	}
	if version.State == claude.VersionAbsent {
		checks = append(checks, Check{
			ID:          fmt.Sprintf("config:%s:%s:version", h.ID, agentID),
			Description: "Claude Code version could not be checked",
			Soft:        true,
			Run: func(_ context.Context) error {
				return fmt.Errorf("version not verified: claude binary not found in PATH")
			},
		})
	}
	return checks
}

func describeVersion(v claude.VersionCheck) string {
	if v.Version != "" {
		return "claude " + v.Version
	}
	return v.Detail
}

// DetectClaudeVersion reports the installed Claude Code version; a variable so
// tests can inject a state.
var DetectClaudeVersion = claude.Detect

// permissionsKeyFor returns the top-level JSON key that the permissions
// installer writes for the given agent.
//
// Schema source: internal/harness/config/permissions/overlays.go
//
//   - Claude  → "permissions" (plural)  — claudeCodeOverlayJSON L13
//   - OpenCode → "permission" (singular) — openCodeOverlayJSON L32
//   - default  → "permissions" (plural)  — matches every other overlay that
//     either uses the same schema (Gemini uses "general", VS Code uses
//     "chat.tools.autoApprove") or injects no overlay at all. The default
//     covers future agents until their overlay lands — a failing verify check
//     will catch any mismatch.
func permissionsKeyFor(agent model.Agent) string {
	switch agent {
	case model.AgentOpenCode:
		return "permission"
	default:
		return "permissions"
	}
}

// checkPermissions verifies that the permissions key exists in the agent's
// settings file (written by internal/harness/config/permissions).
// The key name is resolved per-agent via permissionsKeyFor to match the exact
// JSON key each agent's overlay writes (e.g. "permission" for OpenCode,
// "permissions" for Claude). The error message names the searched key so that
// future schema drift is self-diagnosing (D4 in design.md).
func checkPermissions(h model.Harness, adapter Adapter, homeDir string) []Check {
	settingsPath := adapter.SettingsPath(homeDir)
	agentID := string(adapter.Agent())
	key := permissionsKeyFor(adapter.Agent())

	checks := []Check{
		{
			ID:          fmt.Sprintf("permissions:%s:%s", h.ID, agentID),
			Description: fmt.Sprintf("permissions key present in %s settings", agentID),
			Run: func(_ context.Context) error {
				data, err := os.ReadFile(settingsPath)
				if err != nil {
					if os.IsNotExist(err) {
						return fmt.Errorf("settings file not found at %q", settingsPath)
					}
					return fmt.Errorf("read settings file: %w", err)
				}
				if adapter.Agent() == model.AgentCodex {
					var root map[string]any
					if err := toml.Unmarshal(data, &root); err != nil {
						return fmt.Errorf("parse settings file %q: %w", settingsPath, err)
					}
					for _, expected := range []string{"approval_policy", "sandbox_mode"} {
						if _, ok := root[expected]; !ok {
							return fmt.Errorf("expected key %q not found in %q", expected, settingsPath)
						}
					}
					if root["approval_policy"] == "untrusted" {
						return fmt.Errorf("legacy approval_policy %q in %q is rejected by current Codex CLI versions", "untrusted", settingsPath)
					}
					return nil
				}
				var raw map[string]json.RawMessage
				if err := json.Unmarshal(data, &raw); err != nil {
					return fmt.Errorf("parse settings file %q: %w", settingsPath, err)
				}
				if _, ok := raw[key]; !ok {
					return fmt.Errorf("expected key %q not found in %q", key, settingsPath)
				}
				return nil
			},
		},
	}
	if adapter.Agent() == model.AgentCodex {
		if home, err := os.UserHomeDir(); err == nil {
			machineConfig := filepath.Join(home, ".codex", "config.toml")
			if filepath.Clean(settingsPath) != filepath.Clean(machineConfig) {
				checks = append(checks, checkCodexProjectTrust(settingsPath, machineConfig))
				checks = append(checks, checkCodexMachinePolicy(machineConfig))
			}
		}
	}
	return checks
}

func checkCodexMachinePolicy(path string) Check {
	return Check{
		ID:          "codex:machine-policy:" + path,
		Description: "Codex machine configuration has no legacy approval policy",
		Soft:        true,
		Run: func(context.Context) error {
			raw, err := os.ReadFile(path)
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("effective Codex policy unverified: read machine config %q: %w", path, err)
			}
			var config struct {
				ApprovalPolicy string `toml:"approval_policy"`
			}
			if err := toml.Unmarshal(raw, &config); err != nil {
				return fmt.Errorf("effective Codex policy unverified: parse machine config %q: %w", path, err)
			}
			if config.ApprovalPolicy == "untrusted" {
				return fmt.Errorf("legacy approval_policy %q in machine config %q can prevent Codex from loading; effective policy unverified", config.ApprovalPolicy, path)
			}
			return nil
		},
	}
}

func checkCodexProjectTrust(projectConfig, machineConfig string) Check {
	projectRoot := filepath.Dir(filepath.Dir(projectConfig))
	return Check{
		ID:          "codex:project-trust:" + projectRoot,
		Description: "Codex project configuration is trusted",
		Soft:        true,
		Run: func(context.Context) error {
			raw, err := os.ReadFile(machineConfig)
			if err != nil {
				return fmt.Errorf("cannot confirm Codex trust for %q", projectRoot)
			}
			var root struct {
				Projects map[string]struct {
					TrustLevel string `toml:"trust_level"`
				} `toml:"projects"`
			}
			if err := toml.Unmarshal(raw, &root); err != nil {
				return fmt.Errorf("cannot parse Codex machine config to confirm trust: %w", err)
			}
			for path, project := range root.Projects {
				if filepath.Clean(path) == filepath.Clean(projectRoot) && project.TrustLevel == "trusted" {
					return nil
				}
			}
			return fmt.Errorf("Codex will ignore %q until the project is trusted", projectConfig)
		},
	}
}

// checkPrimaryAgentConfig verifies that a config harness delivered as a primary
// agent is registered under agent.<id> with mode:primary in the settings JSON
// (e.g. opencode.json) — the entry that makes it a tab-able agent. Mirrors the
// install-time registration in internal/harness/config/primary_agent.go.
func checkPrimaryAgentConfig(h model.Harness, adapter Adapter, homeDir string) []Check {
	settingsPath := adapter.SettingsPath(homeDir)
	agentID := string(adapter.Agent())

	return []Check{
		{
			ID:          fmt.Sprintf("config:%s:%s", h.ID, agentID),
			Description: fmt.Sprintf("primary agent %q registered (mode:primary) in %s settings", h.ID, agentID),
			Run: func(_ context.Context) error {
				data, err := os.ReadFile(settingsPath)
				if err != nil {
					if os.IsNotExist(err) {
						return fmt.Errorf("settings file not found at %q", settingsPath)
					}
					return fmt.Errorf("read settings file: %w", err)
				}
				var root struct {
					Agent map[string]struct {
						Mode string `json:"mode"`
					} `json:"agent"`
				}
				if err := json.Unmarshal(data, &root); err != nil {
					return fmt.Errorf("parse settings file %q: %w", settingsPath, err)
				}
				entry, ok := root.Agent[h.ID]
				if !ok {
					return fmt.Errorf("agent %q not found in %q (harness not installed?)", h.ID, settingsPath)
				}
				if entry.Mode != "primary" {
					return fmt.Errorf("agent %q has mode %q, want \"primary\" (not tab-able) in %q", h.ID, entry.Mode, settingsPath)
				}
				return nil
			},
		},
		{
			// Soft: an install made before the guidance existed is still valid.
			ID:          fmt.Sprintf("config:%s:%s:delivery-guidance", h.ID, agentID),
			Description: fmt.Sprintf("delivery guidance referenced once in %s instructions", agentID),
			Soft:        true,
			Run: func(_ context.Context) error {
				if _, err := os.Stat(config.GuidancePath(settingsPath)); err != nil {
					return fmt.Errorf("delivery guidance not found, reinstall to add it: %w", err)
				}
				count, err := config.GuidanceRegistrations(settingsPath)
				if err != nil {
					return fmt.Errorf("read delivery guidance registration: %w", err)
				}
				if count != 1 {
					return fmt.Errorf("delivery guidance referenced %d times in %q, want once: reinstall", count, settingsPath)
				}
				return nil
			},
		},
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// external checks
// ─────────────────────────────────────────────────────────────────────────────

func checkExternal(h model.Harness, adapter Adapter, homeDir string) []Check {
	if h.External == nil {
		return nil
	}

	var checks []Check

	switch h.External.Method {
	case "mcp":
		// Hard check: MCP config file is present and parseable JSON.
		checks = append(checks, checkMCPConfig(h, adapter, homeDir))
		// Soft check: remote endpoint is reachable (warning only).
		if h.External.URL != "" {
			checks = append(checks, checkMCPEndpoint(h))
		}

	case "homebrew", "npm", "go-install", "download":
		if adapter.Agent() == model.AgentCodex && h.External.MCP != nil {
			checks = append(checks, checkMCPConfig(h, adapter, homeDir))
		}
		// Soft check: binary in PATH after install.
		// Network/exec failures → warning, not hard failure.
		checks = append(checks, checkBinaryInPATH(h))
	}

	return checks
}

func checkMCPConfig(h model.Harness, adapter Adapter, homeDir string) Check {
	mcpPath := adapter.MCPConfigPath(homeDir, h.ID)
	agentID := string(adapter.Agent())
	serverName := h.ID
	if h.External != nil && h.External.MCP != nil && h.External.MCP.Name != "" {
		serverName = h.External.MCP.Name
	}

	return Check{
		ID:          fmt.Sprintf("external:mcp-config:%s:%s", h.ID, agentID),
		Description: fmt.Sprintf("MCP config exists and is valid JSON at %s for %s", mcpPath, agentID),
		Soft:        false, // hard check: if we wrote it, it must be there
		Run: func(_ context.Context) error {
			data, err := os.ReadFile(mcpPath)
			if err != nil {
				if os.IsNotExist(err) {
					return fmt.Errorf("MCP config not found at %q", mcpPath)
				}
				return fmt.Errorf("read MCP config: %w", err)
			}
			if adapter.Agent() == model.AgentCodex {
				var root struct {
					MCPServers map[string]any `toml:"mcp_servers"`
				}
				if err := toml.Unmarshal(data, &root); err != nil {
					return fmt.Errorf("MCP config at %q is not valid TOML: %w", mcpPath, err)
				}
				if _, ok := root.MCPServers[serverName]; !ok {
					return fmt.Errorf("MCP server %q not found in %q", serverName, mcpPath)
				}
				return nil
			}
			var raw json.RawMessage
			if err := json.Unmarshal(data, &raw); err != nil {
				return fmt.Errorf("MCP config at %q is not valid JSON: %w", mcpPath, err)
			}
			return nil
		},
	}
}

func checkMCPEndpoint(h model.Harness) Check {
	return Check{
		ID:          fmt.Sprintf("external:mcp-endpoint:%s", h.ID),
		Description: fmt.Sprintf("MCP endpoint %s is reachable", h.External.URL),
		Soft:        true, // warning only — network may be down
		Run:         nil,  // skipped: network checks are out of scope for unit verify
	}
}

func checkBinaryInPATH(h model.Harness) Check {
	binaryName := binaryNameFromHarness(h)

	return Check{
		ID:          fmt.Sprintf("external:binary:%s", h.ID),
		Description: fmt.Sprintf("binary %q in PATH after install", binaryName),
		Soft:        true, // warning only — PATH may differ across shells
		Run: func(_ context.Context) error {
			_, err := exec.LookPath(binaryName)
			if err != nil {
				return fmt.Errorf("binary %q not found in PATH: %w", binaryName, err)
			}
			return nil
		},
	}
}

// binaryNameFromHarness derives the expected binary name from the harness.
func binaryNameFromHarness(h model.Harness) string {
	if h.External == nil || h.External.Pkg == "" {
		return h.ID
	}
	// Strip npm scope prefix: "@scope/name" → "name".
	pkg := h.External.Pkg
	if strings.HasPrefix(pkg, "@") {
		parts := strings.SplitN(pkg, "/", 2)
		if len(parts) == 2 {
			return filepath.Base(parts[1])
		}
	}
	return filepath.Base(pkg)
}
