package claude

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type permissionPolicy struct {
	// mode is one of permissionModes.
	mode string
	// asksForFiles is set when the person has their own "ask" rule for file
	// changes; the mode never skips that prompt.
	asksForFiles bool
}

type permissionFile struct {
	Permissions struct {
		DefaultMode   string   `json:"defaultMode"`
		DisableBypass string   `json:"disableBypassPermissionsMode"`
		Ask           []string `json:"ask"`
	} `json:"permissions"`
}

// startPolicy resolves how a new chat treats permissions. Only the person's own
// settings and the managed policy can widen them: a file inside a project is not
// trusted to turn prompts off, it can only restrict.
func startPolicy(home, dir string) permissionPolicy {
	policy := permissionPolicy{mode: "manual"}
	bypassDisabled, restrict := false, ""
	read := func(path string, trusted bool) {
		data, err := readLimited(path)
		if errors.Is(err, fs.ErrNotExist) {
			return
		}
		var file permissionFile
		if err != nil || json.Unmarshal(data, &file) != nil {
			// An unreadable file may hold a restriction: ask for everything.
			restrict = "manual"
			return
		}
		p := file.Permissions
		bypassDisabled = bypassDisabled || p.DisableBypass == "disable"
		policy.asksForFiles = policy.asksForFiles || slices.ContainsFunc(p.Ask, fileRule)
		mode := p.DefaultMode
		if mode == "default" {
			mode = "manual"
		}
		switch {
		case mode == "":
		case trusted && slices.Contains(permissionModes, mode):
			policy.mode = mode
		case trusted:
			policy.mode = "manual"
		case mode == "plan" || (mode == "manual" && restrict != "plan"):
			restrict = mode
		}
	}
	if home != "" {
		read(filepath.Join(home, ".claude", "settings.json"), true)
	}
	for _, root := range projectRoots(dir) {
		read(filepath.Join(root, ".claude", "settings.json"), false)
		read(filepath.Join(root, ".claude", "settings.local.json"), false)
	}
	for _, path := range managedSettingsFunc() {
		read(path, true)
	}
	if restrict != "" {
		policy.mode = restrict
	}
	if bypassDisabled && policy.mode == "bypassPermissions" {
		policy.mode = "manual"
	}
	return policy
}

func fileRule(rule string) bool {
	tool, _, _ := strings.Cut(strings.TrimSpace(rule), "(")
	return tool == "Edit" || tool == "Write"
}

// automaticChange says whether the current mode lets this file change through
// without asking. The panel keeps an "ask" rule on Edit and Write so that a
// loaded "allow" rule cannot skip the review; that rule would also override the
// modes that must not ask, so the panel answers for them here.
func (s *conversation) automaticChange(e wireEvent) bool {
	if e.Request.Subtype != "can_use_tool" || (e.Request.Tool != "Edit" && e.Request.Tool != "Write") {
		return false
	}
	s.configMu.Lock()
	mode, asks := s.mode, s.asksForFiles
	s.configMu.Unlock()
	if asks || (mode != "acceptEdits" && mode != "auto" && mode != "bypassPermissions") {
		return false
	}
	var input struct {
		Path string `json:"file_path"`
	}
	if json.Unmarshal(e.Request.Input, &input) != nil {
		return false
	}
	return unprotectedProjectFile(s.directory, input.Path)
}

// unprotectedProjectFile reports whether path is a regular or new file inside
// dir, reached without leaving it through a link, and outside the folders that
// configure Git or the agent itself.
func unprotectedProjectFile(dir, path string) bool {
	if path == "" {
		return false
	}
	if filepath.IsAbs(path) {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return false
		}
		path = rel
	}
	path = filepath.Clean(path)
	if !filepath.IsLocal(path) || path == "." {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		// Windows ignores case and trailing dots or spaces in names.
		switch strings.ToLower(strings.TrimRight(part, ". ")) {
		case ".git", ".claude", ".mcp.json":
			return false
		}
	}
	target := filepath.Join(dir, path)
	if info, err := os.Lstat(target); err == nil && !info.Mode().IsRegular() {
		return false
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	// New folders do not exist yet: check the closest one that does.
	existing, missing := filepath.Dir(target), ""
	for {
		if _, err := os.Lstat(existing); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) || existing == filepath.Dir(existing) {
			return false
		}
		missing = filepath.Join(filepath.Base(existing), missing)
		existing = filepath.Dir(existing)
	}
	resolved, err := filepath.EvalSymlinks(existing)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, filepath.Join(resolved, missing))
	if err != nil || !filepath.IsLocal(rel) {
		return false
	}
	return filepath.Join(root, rel) == filepath.Join(root, filepath.Dir(path))
}
