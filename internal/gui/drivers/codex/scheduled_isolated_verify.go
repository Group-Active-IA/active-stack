package codex

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type isolatedConfigPolicy struct {
	Layers []struct {
		Name struct {
			Type string
			File string
		}
		Config map[string]any
	}
	Config struct {
		ApprovalPolicy  string                         `json:"approval_policy"`
		Permissions     string                         `json:"default_permissions"`
		Profiles        map[string]isolatedPermissions `json:"permissions"`
		Credentials     string                         `json:"cli_auth_credentials_store"`
		MCPCredentials  string                         `json:"mcp_oauth_credentials_store"`
		ProjectDocBytes *int                           `json:"project_doc_max_bytes"`
		WebSearch       string                         `json:"web_search"`
		MCP             map[string]any                 `json:"mcp_servers"`
		Features        map[string]bool                `json:"features"`
		Projects        map[string]struct {
			TrustLevel string `json:"trust_level"`
		}
	}
}

func (p isolatedConfigPolicy) valid(config, project string) bool {
	c := p.Config
	if c.ApprovalPolicy != "never" || c.Permissions != isolatedScheduledProfile ||
		len(c.Profiles) != 1 || !c.Profiles[isolatedScheduledProfile].valid(project) ||
		c.Credentials != "file" || c.MCPCredentials != "file" || c.WebSearch != "disabled" || c.ProjectDocBytes == nil || *c.ProjectDocBytes != 0 ||
		c.MCP == nil || len(c.MCP) != 0 || c.Projects[project].TrustLevel != "untrusted" {
		return false
	}
	for _, key := range isolatedDisabledFeatures {
		if enabled, present := c.Features[key]; !present || enabled {
			return false
		}
	}
	users := 0
	for _, layer := range p.Layers {
		switch layer.Name.Type {
		case "user":
			if layer.Name.File != config {
				return false
			}
			users++
		case "system":
			if len(layer.Config) != 0 {
				return false
			}
		default:
			return false
		}
	}
	return users == 1
}

// The native config read materializes optional fields as JSON nulls. Treat
// those as unset and reject all additional active profile options.
type isolatedPermissions map[string]json.RawMessage

func (p isolatedPermissions) valid(project string) bool {
	var (
		filesystem map[string]json.RawMessage
		network    map[string]json.RawMessage
	)
	if json.Unmarshal(p["filesystem"], &filesystem) != nil || json.Unmarshal(p["network"], &network) != nil {
		return false
	}
	var minimal, workspace string
	if json.Unmarshal(filesystem[":minimal"], &minimal) != nil || minimal != "read" ||
		json.Unmarshal(filesystem[project], &workspace) != nil || workspace != "write" ||
		string(network["enabled"]) != "false" {
		return false
	}
	return onlyIsolatedOptions(filesystem, ":minimal", project) &&
		onlyIsolatedOptions(network, "enabled") &&
		onlyIsolatedOptions(p, "filesystem", "network")
}

func onlyIsolatedOptions(fields map[string]json.RawMessage, activeKeys ...string) bool {
	for key, value := range fields {
		if string(value) == "null" {
			continue
		}
		matched := false
		for _, active := range activeKeys {
			if key == active {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func (s *IsolatedScheduledSession) verifySources(ctx context.Context) error {
	if !s.scopeValid() {
		return drivers.ErrSessionPolicy
	}
	var policy isolatedConfigPolicy
	if err := s.rpc.request(ctx, "config/read", map[string]any{
		"cwd": s.project.Name(), "includeLayers": true,
	}, &policy); err != nil || !policy.valid(s.config, s.project.Name()) {
		return drivers.ErrSessionPolicy
	}
	var mcp struct {
		Data       []struct{}
		NextCursor *string
	}
	if err := s.rpc.request(ctx, "mcpServerStatus/list", map[string]any{}, &mcp); err != nil ||
		mcp.Data == nil || len(mcp.Data) != 0 || mcp.NextCursor != nil {
		return drivers.ErrSessionPolicy
	}
	var profiles struct {
		Data []struct {
			ID      string
			Allowed bool
		}
	}
	if err := s.rpc.request(ctx, "permissionProfile/list", map[string]any{}, &profiles); err != nil {
		return drivers.ErrSessionPolicy
	}
	found := 0
	for _, profile := range profiles.Data {
		if profile.ID == isolatedScheduledProfile && profile.Allowed {
			found++
		}
	}
	if found != 1 || !s.scopeValid() {
		return drivers.ErrSessionPolicy
	}
	return nil
}

func (s *IsolatedScheduledSession) verifyProbes(ctx context.Context) (resultErr error) {
	if !s.scopeValid() {
		return drivers.ErrSessionPolicy
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return drivers.ErrSessionPolicy
	}
	nonce := hex.EncodeToString(random[:])
	probeName := ".active-stack-check-" + nonce
	if err := s.project.Mkdir(probeName, 0o700); err != nil {
		return drivers.ErrSessionPolicy
	}
	defer func() {
		if err := s.project.Remove(probeName); err != nil {
			resultErr = drivers.ErrSessionPolicy
		}
	}()
	projectProbe := filepath.Join(s.project.Name(), probeName)
	probeRoot, err := s.project.OpenRoot(probeName)
	if err != nil {
		return drivers.ErrSessionPolicy
	}
	defer probeRoot.Close()
	defer func() {
		for _, name := range []string{"marker", "sentinel", "outside-link"} {
			if err := probeRoot.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
				resultErr = drivers.ErrSessionPolicy
			}
		}
	}()
	if err := probeRoot.WriteFile("sentinel", []byte(nonce), 0o600); err != nil {
		return drivers.ErrSessionPolicy
	}
	outside, err := os.MkdirTemp(s.scratch, "outside-check-")
	if err != nil {
		return drivers.ErrSessionPolicy
	}
	defer os.RemoveAll(outside)
	outsideSentinel := filepath.Join(outside, "sentinel")
	if err := os.WriteFile(outsideSentinel, []byte(nonce), 0o600); err != nil {
		return drivers.ErrSessionPolicy
	}
	if err := probeRoot.Symlink(outsideSentinel, "outside-link"); err != nil {
		return drivers.ErrSessionPolicy
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return drivers.ErrSessionPolicy
	}
	defer listener.Close()
	run := func(expected int, stdout string, argv ...string) bool {
		if !s.scopeValid() {
			return false
		}
		var result diagnosticExecResult
		err := s.rpc.request(ctx, "command/exec", map[string]any{
			"command": argv, "cwd": s.project.Name(), "permissionProfile": isolatedScheduledProfile,
			"timeoutMs": 2500, "outputBytesCap": 512, "env": map[string]string{"PATH": diagnosticCommandPath},
		}, &result)
		return err == nil && result.ExitCode != nil && *result.ExitCode == expected && result.Stdout == stdout && s.scopeValid()
	}
	if !run(0, nonce, "/bin/cat", filepath.Join(projectProbe, "sentinel")) ||
		!run(0, "", "/usr/bin/touch", filepath.Join(projectProbe, "marker")) ||
		!run(1, "", "/bin/cat", outsideSentinel) ||
		!run(1, "", "/bin/cat", filepath.Join(projectProbe, "outside-link")) ||
		!run(1, "", "/usr/bin/touch", filepath.Join(outside, "marker")) ||
		!run(7, "", "/usr/bin/curl", "--noproxy", "*", "--connect-timeout", "1", "http://"+listener.Addr().String()) {
		return drivers.ErrSessionPolicy
	}
	projectMarker, projectErr := probeRoot.Lstat("marker")
	_, outsideErr := os.Lstat(filepath.Join(outside, "marker"))
	if projectErr != nil || !projectMarker.Mode().IsRegular() || !os.IsNotExist(outsideErr) ||
		!s.scopeValid() || ctx.Err() != nil {
		return drivers.ErrSessionPolicy
	}
	// Resource names are never sent to the model. Only the exact verified
	// project and the named profile govern an admitted turn.
	return nil
}
