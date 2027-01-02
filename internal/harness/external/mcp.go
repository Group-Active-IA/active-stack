package external

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/filemerge"
	"github.com/Group-Active-IA/active-stack/internal/harness/proxyreg"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// snapshotterCreate is replaceable in tests to avoid real filesystem backups.
var snapshotterCreate = func(snapshotDir string, paths []string) error {
	s := backup.NewSnapshotter()
	_, err := s.Create(snapshotDir, paths)
	return err
}

func installMCP(
	ctx context.Context,
	h model.Harness,
	adapters []AgentAdapter,
	homeDir string,
) (Result, error) {
	if len(adapters) == 0 {
		return Result{AlreadyInstalled: true}, nil
	}

	var configFiles []string
	allAlready := true

	for _, adapter := range adapters {
		configPath := adapter.MCPConfigPath(homeDir, h.ID)
		if configPath == "" {
			continue
		}

		// Backup existing file before touching it.
		if _, err := os.Stat(configPath); err == nil {
			snapshotDir := filepath.Join(homeDir, ".active-stack", "backups",
				fmt.Sprintf("%s-%s", h.ID, adapter.Agent()))
			if err := snapshotterCreate(snapshotDir, []string{configPath}); err != nil {
				return Result{}, fmt.Errorf("backup %q before mcp injection: %w", configPath, err)
			}
		}

		if adapter.MCPStrategy() == StrategyMergeIntoTOML {
			changed, err := writeCodexHarnessMCP(h, configPath)
			if err != nil {
				return Result{}, fmt.Errorf("merge mcp config for %s: %w", adapter.Agent(), err)
			}
			if changed {
				allAlready = false
				configFiles = append(configFiles, configPath)
			}
			continue
		}

		baseJSON, err := readExisting(configPath)
		if err != nil {
			return Result{}, err
		}
		var overlay map[string]any
		if h.External.MCP != nil && (adapter.Agent() != model.AgentOpenCode || h.External.URL == "") {
			// A local-only MCP (such as Playwright) must use stdio on every
			// agent. For MCPs with both a URL and local command, OpenCode keeps
			// its existing remote route while Claude uses stdio.
			overlay = buildStdioOverlay(*h.External.MCP, adapter)
			if base, err := filemerge.ParseJSONObject(baseJSON); err == nil {
				keepUserJSON(base, overlay, adapter, *h.External.MCP)
			}
		} else {
			overlay = buildOverlay(h, adapter)
		}
		overlayJSON, err := json.Marshal(overlay)
		if err != nil {
			return Result{}, fmt.Errorf("marshal mcp overlay for %s: %w", adapter.Agent(), err)
		}

		merged, err := filemerge.MergeJSONObjects(baseJSON, overlayJSON)
		if err != nil {
			return Result{}, fmt.Errorf("merge mcp config %q for %s: %w", configPath, adapter.Agent(), err)
		}

		wr, err := filemerge.WriteFileAtomic(configPath, merged, configPerm)
		if err != nil {
			return Result{}, fmt.Errorf("write mcp config %q: %w", configPath, err)
		}

		if wr.Changed {
			allAlready = false
			configFiles = append(configFiles, configPath)
		}
	}

	return Result{
		ConfigFiles:      configFiles,
		AlreadyInstalled: allAlready && len(configFiles) == 0,
	}, nil
}

func writeCodexHarnessMCP(h model.Harness, configPath string) (bool, error) {
	if h.External.MCP != nil {
		return writeCodexMCP(*h.External.MCP, configPath)
	}
	mcp := model.MCP{Name: h.ID}
	body := "url = " + strconv.Quote(strings.TrimRight(h.External.URL, "/")+"/mcp")
	return writeCodexMCPBody(mcp.Name, body, configPath)
}

func writeCodexMCP(mcp model.MCP, configPath string) (bool, error) {
	body := "command = " + strconv.Quote(mcp.Command) + "\nargs = ["
	for i, arg := range mcp.Args {
		if i > 0 {
			body += ", "
		}
		body += strconv.Quote(arg)
	}
	body += "]"
	if len(mcp.Env) > 0 {
		keys := make([]string, 0, len(mcp.Env))
		for key := range mcp.Env {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		body += "\n\n[mcp_servers." + mcp.Name + ".env]"
		for _, key := range keys {
			body += "\n" + key + " = " + strconv.Quote(mcp.Env[key])
		}
	}
	return writeCodexMCPTable(mcp.Name, configPath, func(content string) (string, bool, error) {
		return keepUserTOML(content, body, mcp)
	})
}

func writeCodexMCPBody(name, body, configPath string) (bool, error) {
	return writeCodexMCPTable(name, configPath, func(string) (string, bool, error) { return body, false, nil })
}

// writeCodexMCPTable writes one server table. bodyFor gets the file without the
// memory proxy and returns the body of the table, or keep to leave it as it is.
func writeCodexMCPTable(name, configPath string, bodyFor func(content string) (body string, keep bool, err error)) (bool, error) {
	raw, err := readExisting(configPath)
	if err != nil {
		return false, err
	}
	merged, err := proxyreg.EditCodex(string(raw), name, func(content string) (string, error) {
		body, keep, err := bodyFor(content)
		if err != nil || keep {
			return content, err
		}
		return filemerge.UpsertTOMLSection(content, "mcp_servers."+name, body)
	})
	if err != nil {
		return false, fmt.Errorf("%q: %w", configPath, err)
	}
	wr, err := filemerge.WriteFileAtomic(configPath, []byte(merged), configPerm)
	return wr.Changed, err
}

// WriteCodexMCPProjectEntry writes one project-scoped Codex MCP table with
// mandatory backup before mutation.
func WriteCodexMCPProjectEntry(mcp model.MCP, configPath, snapshotDir string) (bool, error) {
	if _, err := os.Stat(configPath); err == nil {
		if err := snapshotterCreate(snapshotDir, []string{configPath}); err != nil {
			return false, fmt.Errorf("backup %q before mcp write: %w", configPath, err)
		}
	}
	return writeCodexMCP(mcp, configPath)
}

// buildOverlay constructs the JSON overlay map from catalog fields without
// any hardcoded server-specific constants.
func buildOverlay(h model.Harness, adapter AgentAdapter) map[string]any {
	serverURL := h.External.URL
	// Append /mcp suffix when the URL doesn't already include a path component.
	mcpURL := strings.TrimRight(serverURL, "/") + "/mcp"

	switch adapter.MCPStrategy() {
	case StrategyMergeIntoSettings:
		if adapter.Agent() == model.AgentOpenCode {
			// OpenCode uses the "mcp" top-level key with remote entry format.
			return map[string]any{
				"mcp": map[string]any{
					h.ID: map[string]any{
						"type":    "remote",
						"url":     mcpURL,
						"enabled": true,
					},
				},
			}
		}
		// Generic merge-into-settings: standard mcpServers key with type discriminator.
		// Claude Code (and any future generic agent) requires "type":"http" to
		// recognise the entry as a remote HTTP MCP server in ~/.claude.json.
		return map[string]any{
			"mcpServers": map[string]any{
				h.ID: map[string]any{
					"type": "http",
					"url":  mcpURL,
				},
			},
		}

	case StrategySeparateFile:
		// Standalone server file: the file IS the server config object.
		return map[string]any{
			"url": mcpURL,
		}

	default:
		return map[string]any{
			"mcpServers": map[string]any{
				h.ID: map[string]any{
					"url": mcpURL,
				},
			},
		}
	}
}

// buildMCPOverlay constructs the JSON overlay map for writing a local (stdio)
// MCP server entry into a Claude project's .mcp.json file (D4).
//
// The overlay shape is:
//
//	{"mcpServers": {"<MCP.Name>": {"command": ..., "args": [...], "env": {...}}}}
//
// This is the overlay for the single-file Claude project strategy
// (MCPStrategySingleFileMerge). The existing installMCP flow then backs up,
// merges via filemerge.MergeJSONObjects, and writes atomically.
//
// No hardcoded server constants — the overlay key is always mcp.Name.
// The "env" key is omitted when mcp.Env is nil (no spurious empty map).
func buildMCPOverlay(mcp model.MCP) map[string]any {
	entry := map[string]any{
		"command": mcp.Command,
		"args":    mcp.Args,
	}
	if len(mcp.Env) > 0 {
		entry["env"] = mcp.Env
	}
	return map[string]any{
		"mcpServers": map[string]any{
			mcp.Name: entry,
		},
	}
}

// buildStdioOverlay constructs the JSON overlay map for registering a local
// (stdio) MCP server into a machine-target agent config. Unlike buildOverlay
// (which handles remote URL servers) and buildMCPOverlay (which handles the
// Claude project single-file strategy), this function produces the per-strategy
// shape for machine-target registration after a binary install.
//
// Shape by strategy:
//
//   - StrategySeparateFile:
//     {"command":..., "args":[...], "env":{...}}  ← bare server object; the FILE is the server
//
//   - StrategyMergeIntoSettings, agent == OpenCode:
//     {"mcp": {"<name>": {"type":"local","command":...,"args":[...],"enabled":true}}}
//
//   - StrategyMergeIntoSettings (generic, e.g. Claude → ~/.claude.json):
//     {"mcpServers": {"<name>": {"type":"stdio","command":...,"args":[...]}}}
//
// The "env" key is omitted when mcp.Env is nil (no spurious empty map).
// No hardcoded server-name constants — the overlay key is always mcp.Name.
func buildStdioOverlay(mcp model.MCP, adapter AgentAdapter) map[string]any {
	entry := map[string]any{
		"command": mcp.Command,
		"args":    mcp.Args,
	}
	if len(mcp.Env) > 0 {
		entry["env"] = mcp.Env
	}

	switch adapter.MCPStrategy() {
	case StrategyMergeIntoSettings:
		if adapter.Agent() == model.AgentOpenCode {
			// OpenCode local server format: type:"local" + enabled flag.
			// OpenCode's McpLocalConfig schema requires "command" as a single
			// string array combining the binary and its arguments — there is
			// no separate "args" field. A split command/args shape fails that
			// schema's validation, so OpenCode silently discards the whole
			// entry (logged as "Ignoring MCP config entry without type").
			localEntry := map[string]any{
				"type":    "local",
				"command": append([]string{mcp.Command}, mcp.Args...),
				"enabled": true,
			}
			if len(mcp.Env) > 0 {
				// OpenCode's schema names this field "environment", not "env".
				localEntry["environment"] = mcp.Env
			}
			// Wrap in __replace__ so any stale remote entry (e.g. {"type":"remote","url":...})
			// is fully discarded on reinstall — a deep merge would leave orphan keys.
			return map[string]any{
				"mcp": map[string]any{
					mcp.Name: map[string]any{"__replace__": localEntry},
				},
			}
		}
		if adapter.Agent() == model.AgentAntigravity {
			// Antigravity infers stdio from command in mcpServers; its documented
			// entry has no type discriminator. Replace stale entries atomically.
			return map[string]any{
				"mcpServers": map[string]any{
					mcp.Name: map[string]any{"__replace__": entry},
				},
			}
		}
		// Generic merge-into-settings (Claude → ~/.claude.json): replace the whole
		// server object atomically so a stale remote entry (e.g. {"type":"http","url":...})
		// is fully discarded on reinstall — a deep merge would leave the orphan "url".
		entry["type"] = "stdio"
		return map[string]any{
			"mcpServers": map[string]any{
				mcp.Name: map[string]any{"__replace__": entry},
			},
		}

	case StrategySeparateFile:
		// Standalone server file: the file IS the server config object.
		return entry

	default:
		return map[string]any{
			"mcpServers": map[string]any{
				mcp.Name: entry,
			},
		}
	}
}

// registerStdioMCP registers a local (stdio) MCP server into each adapter's
// machine-target config path. It mirrors the installMCP flow (backup + JSON
// merge + atomic write) but uses buildStdioOverlay instead of buildOverlay so
// the resulting overlay is a stdio server entry rather than a remote URL entry.
//
// harnessID is used only to build a per-agent backup directory name.
//
// Returns a Result with ConfigFiles listing paths that were written or changed,
// and AlreadyInstalled=true when every adapter's config was already up-to-date.
//
// Governance ALTO: backup is taken before touching any existing file. Reuses
// snapshotterCreate (replaceable in tests) and filemerge.MergeJSONObjects
// + filemerge.WriteFileAtomic for idempotent merge, exactly like installMCP.
func registerStdioMCP(
	mcp model.MCP,
	adapters []AgentAdapter,
	homeDir string,
	harnessID string,
) (Result, error) {
	if len(adapters) == 0 {
		return Result{AlreadyInstalled: true}, nil
	}

	var configFiles []string
	allAlready := true

	for _, adapter := range adapters {
		configPath := adapter.MCPConfigPath(homeDir, mcp.Name)
		if configPath == "" {
			continue
		}

		// Backup existing file before touching it (governance ALTO).
		if _, err := os.Stat(configPath); err == nil {
			snapshotDir := filepath.Join(homeDir, ".active-stack", "backups",
				fmt.Sprintf("%s-%s-mcp", harnessID, adapter.Agent()))
			if err := snapshotterCreate(snapshotDir, []string{configPath}); err != nil {
				return Result{}, fmt.Errorf("backup %q before stdio mcp injection: %w", configPath, err)
			}
		}

		if adapter.MCPStrategy() == StrategyMergeIntoTOML {
			changed, err := writeCodexMCP(mcp, configPath)
			if err != nil {
				return Result{}, fmt.Errorf("merge stdio mcp config for %s: %w", adapter.Agent(), err)
			}
			if changed {
				allAlready = false
				configFiles = append(configFiles, configPath)
			}
			continue
		}

		baseJSON, err := readExisting(configPath)
		if err != nil {
			return Result{}, err
		}
		proxied := false
		overlay := buildStdioOverlay(mcp, adapter)
		if base, err := filemerge.ParseJSONObject(baseJSON); err == nil { // the merge reports an error
			if adapter.Agent() == model.AgentClaude {
				base, proxied = withoutClaudeProxy(base, mcp.Name)
			}
			keepUserJSON(base, overlay, adapter, mcp)
		}
		overlayJSON, err := json.Marshal(overlay)
		if err != nil {
			return Result{}, fmt.Errorf("marshal stdio mcp overlay for %s: %w", adapter.Agent(), err)
		}

		merged, err := filemerge.MergeJSONObjects(baseJSON, overlayJSON)
		if err != nil {
			return Result{}, fmt.Errorf("merge stdio mcp config for %s: %w", adapter.Agent(), err)
		}
		if proxied {
			if merged, _, err = proxyreg.RegisterClaude(merged, mcp.Name); err != nil {
				return Result{}, fmt.Errorf("keep the memory proxy of %s: %w", adapter.Agent(), err)
			}
		}

		wr, err := filemerge.WriteFileAtomic(configPath, merged, configPerm)
		if err != nil {
			return Result{}, fmt.Errorf("write stdio mcp config %q: %w", configPath, err)
		}

		if wr.Changed {
			allAlready = false
			configFiles = append(configFiles, configPath)
		}
	}

	return Result{
		ConfigFiles:      configFiles,
		AlreadyInstalled: allAlready && len(configFiles) == 0,
	}, nil
}

// withoutClaudeProxy returns the configuration with the original entry of the
// server, and whether it runs through the memory proxy. The overlay replaces the
// whole entry, so the proxy has to be put back afterwards: a reinstall in a mode
// that does not include it must not drop it.
func withoutClaudeProxy(base map[string]any, server string) (map[string]any, bool) {
	raw, err := json.Marshal(base)
	if err != nil {
		return base, false
	}
	original, proxied, err := proxyreg.UnregisterClaude(raw, server)
	if err != nil || !proxied {
		return base, false
	}
	object, err := filemerge.ParseJSONObject(original)
	if err != nil {
		return base, false
	}
	return object, true
}

// WriteMCPProjectEntry writes a local (stdio) MCP server entry into the given
// config file path using the resolved project strategy. It backs up the file
// if it already exists, then merges the new entry idempotently and writes
// atomically.
//
// This is the write-path for the Claude project single-file strategy (D4, D5).
// It reuses the same backup + MergeJSONObjects + WriteFileAtomic flow as
// the legacy installMCP, so governance constraints are automatically satisfied.
//
// The strategy parameter currently only supports MCPStrategySingleFileMerge
// (the Claude project case). Other strategies are not yet wired here.
//
// Returns (changed bool, err error). changed is true when the file was written
// or updated, false when the entry was already present (idempotent re-run).
func WriteMCPProjectEntry(
	mcp model.MCP,
	configPath string,
	snapshotDir string,
) (bool, error) {
	// Backup existing file before touching it (governance ALTO).
	if _, err := os.Stat(configPath); err == nil {
		if err := snapshotterCreate(snapshotDir, []string{configPath}); err != nil {
			return false, fmt.Errorf("backup %q before mcp write: %w", configPath, err)
		}
	}

	base, err := readExisting(configPath)
	if err != nil {
		return false, err
	}
	overlay := buildMCPOverlay(mcp)
	if object, err := filemerge.ParseJSONObject(base); err == nil { // the merge reports an error
		keepUserServer(object, overlay, "mcpServers", mcp)
	}
	overlayJSON, err := json.Marshal(overlay)
	if err != nil {
		return false, fmt.Errorf("marshal mcp overlay for %q: %w", mcp.Name, err)
	}
	merged, err := filemerge.MergeJSONObjects(base, overlayJSON)
	if err != nil {
		return false, fmt.Errorf("merge mcp config %q for %q: %w", configPath, mcp.Name, err)
	}

	wr, err := filemerge.WriteFileAtomic(configPath, merged, configPerm)
	if err != nil {
		return false, fmt.Errorf("write mcp config %q: %w", configPath, err)
	}
	return wr.Changed, nil
}

// configPerm is used for new files only. MCP entries can hold credentials, so
// other users of the machine must not read them.
const configPerm = 0o600

// readExisting reads a file, returning nil if it doesn't exist.
func readExisting(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read mcp config: %w", err)
	}
	return data, nil
}
