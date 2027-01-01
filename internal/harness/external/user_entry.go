package external

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/pelletier/go-toml/v2"
)

// keepUserEntry returns the entry to write for a local server that may already
// be configured. When the existing entry starts the same program, its command
// line stays as it is (path, arguments, launcher) except for the version of a
// package, which the catalog pins. Otherwise the command line is replaced. The
// user's other options and environment stay in both cases.
func keepUserEntry(existing, entry map[string]any, mcp model.MCP) map[string]any {
	command := commandLine(existing)
	if len(command) == 0 {
		return entry // new, or a remote server
	}
	updated, same := matchServer(command, mcp)
	out := map[string]any{}
	for key, value := range existing {
		switch {
		case key == "command" || key == "args":
			if same {
				out[key] = withUpdates(value, updated)
			}
		case key != "type":
			out[key] = value
		}
	}
	for key, value := range entry {
		if _, ok := out[key]; !ok {
			out[key] = value
		}
	}
	for _, key := range []string{"env", "environment"} {
		mine, _ := existing[key].(map[string]any)
		if len(mine) == 0 {
			continue
		}
		env := map[string]any{}
		for name, value := range mcp.Env {
			env[name] = value
		}
		for name, value := range mine {
			env[name] = value
		}
		out[key] = env
	}
	return out
}

// commandLine is the program and arguments of a local entry. OpenCode writes
// them together in "command".
func commandLine(entry map[string]any) []string {
	if _, remote := entry["url"]; remote {
		return nil
	}
	var out []string
	add := func(value any) {
		switch v := value.(type) {
		case string:
			out = append(out, v)
		case []any:
			for _, item := range v {
				if s, ok := item.(string); ok {
					out = append(out, s)
				}
			}
		}
	}
	add(entry["command"])
	if len(out) > 0 {
		add(entry["args"])
	}
	return out
}

// matchServer reports whether the command line has the program of the server, at
// any path, and then its package or, for a server that is not a package, its
// arguments in order. updated has the package argument when its version is not
// the pinned one. A tag such as @latest, or no version, is a choice of the user.
func matchServer(command []string, mcp model.MCP) (updated map[string]string, same bool) {
	updated = map[string]string{}
	for i, token := range command {
		name := strings.ToLower(filepath.Base(strings.ReplaceAll(token, `\`, "/")))
		name = strings.TrimSuffix(strings.TrimSuffix(name, ".exe"), ".cmd")
		if name == strings.ToLower(mcp.Command) {
			command, same = command[i+1:], true
			break
		}
	}
	if !same {
		return updated, false
	}
	for _, arg := range mcp.Args {
		pkg, pinned := splitPackage(arg)
		if pinned == "" {
			continue
		}
		for _, token := range command {
			name, version := splitPackage(token)
			if name != pkg {
				continue
			}
			if version != "" && version != pinned && version[0] >= '0' && version[0] <= '9' {
				updated[token] = strings.TrimSuffix(token, version) + pinned
			}
			return updated, true
		}
		return updated, false
	}
	want := mcp.Args
	for _, token := range command {
		if len(want) > 0 && token == want[0] {
			want = want[1:]
		}
	}
	return updated, len(want) == 0
}

// splitPackage splits "@scope/name@1.2.3", also as "--package=...". The version
// is empty without one.
func splitPackage(arg string) (name, version string) {
	arg = strings.TrimPrefix(arg, "--package=")
	if i := strings.LastIndex(arg, "@"); i > 0 {
		return arg[:i], arg[i+1:]
	}
	return arg, ""
}

func withUpdates(value any, updated map[string]string) any {
	switch v := value.(type) {
	case string:
		if next, ok := updated[v]; ok {
			return next
		}
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = withUpdates(item, updated)
		}
		return out
	}
	return value
}

// keepUserJSON applies keepUserEntry to the server entry of an overlay.
func keepUserJSON(base, overlay map[string]any, adapter AgentAdapter, mcp model.MCP) {
	if adapter.MCPStrategy() == StrategySeparateFile { // the file is the entry
		for key, value := range keepUserEntry(base, overlay, mcp) {
			overlay[key] = value
		}
		return
	}
	section := "mcpServers"
	if adapter.Agent() == model.AgentOpenCode {
		section = "mcp"
	}
	keepUserServer(base, overlay, section, mcp)
}

func keepUserServer(base, overlay map[string]any, section string, mcp model.MCP) {
	existing, _ := base[section].(map[string]any)
	mine, _ := existing[mcp.Name].(map[string]any)
	servers, ok := overlay[section].(map[string]any)
	if !ok || mine == nil {
		return
	}
	entry, _ := servers[mcp.Name].(map[string]any)
	if wrapped, ok := entry["__replace__"].(map[string]any); ok {
		entry = wrapped
	}
	servers[mcp.Name] = map[string]any{"__replace__": keepUserEntry(mine, entry, mcp)}
}

// keepUserTOML returns the body of the Codex table for a server. keep is true
// when the table of the user needs no change.
func keepUserTOML(content, body string, mcp model.MCP) (out string, keep bool, err error) {
	type servers struct {
		Servers map[string]map[string]any `toml:"mcp_servers"`
	}
	var file, ours servers
	if err := toml.Unmarshal([]byte(content), &file); err != nil {
		return "", false, err
	}
	existing := file.Servers[mcp.Name]
	command := commandLine(existing)
	options := len(existing)
	for _, key := range []string{"command", "args"} {
		if _, ok := existing[key]; ok {
			options--
		}
	}
	if _, same := matchServer(command, mcp); len(command) == 0 || (!same && options == 0) {
		return body, false, nil
	}
	if err := toml.Unmarshal([]byte("[mcp_servers."+mcp.Name+"]\n"+body), &ours); err != nil {
		return "", false, err
	}
	merged := keepUserEntry(existing, ours.Servers[mcp.Name], mcp)
	if reflect.DeepEqual(merged, existing) {
		return "", true, nil
	}
	encoded, err := toml.Marshal(map[string]any{"mcp_servers": map[string]any{mcp.Name: merged}})
	if err != nil {
		return "", false, err
	}
	header := "[mcp_servers." + mcp.Name + "]\n"
	_, out, found := strings.Cut(string(encoded), header)
	if !found {
		return "", false, fmt.Errorf("encode the %s server: no %s", mcp.Name, strings.TrimSpace(header))
	}
	return out, false, nil
}
