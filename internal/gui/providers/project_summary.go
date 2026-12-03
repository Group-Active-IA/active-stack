package providers

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/agents"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

type ProjectSummary struct {
	SchemaVersion int               `json:"schemaVersion"`
	Name          string            `json:"name"`
	Git           ProjectGit        `json:"git"`
	Foundation    ProjectFoundation `json:"foundation"`
	Files         ProjectFiles      `json:"files"`
	FileStates    map[string]string `json:"fileStates"`
	Harnesses     ProjectHarnesses  `json:"harnesses"`
}

type ProjectGit struct {
	Status         string `json:"status,omitempty"`
	Available      bool   `json:"available"`
	Branch         string `json:"branch,omitempty"`
	Detached       bool   `json:"detached"`
	Worktrees      *int   `json:"worktrees"`
	LinkedMetadata bool   `json:"linkedMetadata,omitempty"`
}

type ProjectFoundation struct {
	Status  string         `json:"status"`
	Version int            `json:"version,omitempty"`
	Step    string         `json:"step,omitempty"`
	Phases  []ProjectPhase `json:"phases"`
}

type ProjectPhase struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type ProjectFiles struct {
	Roadmap  bool `json:"roadmap"`
	OpenSpec bool `json:"openSpec"`
	Memory   bool `json:"memory"`
	Handoffs bool `json:"handoffs"`
	Design   bool `json:"design"`
}

type ProjectHarnesses struct {
	Own                []ProjectHarness `json:"own"`
	Inherited          []ProjectHarness `json:"inherited"`
	InheritedAvailable bool             `json:"inheritedAvailable"`
}

type ProjectHarness struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Description      LocalizedText `json:"description"`
	LongDescription  LocalizedText `json:"longDescription"`
	Source           string        `json:"source"`
	InstalledVersion string        `json:"installedVersion,omitempty"`
}

func (r *ProjectRegistry) Summary(id string, c *catalog.Catalog) (ProjectSummary, error) {
	root, err := r.OpenProject(id)
	if errors.Is(err, os.ErrNotExist) {
		return ProjectSummary{}, ErrProjectUnavailable
	}
	if err != nil {
		return ProjectSummary{}, err
	}
	defer root.Close()

	fileStates := map[string]string{
		"roadmap":  projectMarkerStatus(root, "CHANGES.md", false),
		"openSpec": projectMarkerStatus(root, "openspec", true),
		"memory":   projectMarkerStatus(root, ".engram/active-stack.json", false),
		"handoffs": projectMarkerStatus(root, "knowledge-base/entrega", true),
		"design":   projectMarkerStatus(root, "design-system/README.md", false),
	}
	files := ProjectFiles{
		Roadmap: fileStates["roadmap"] == "present", OpenSpec: fileStates["openSpec"] == "present",
		Memory: fileStates["memory"] == "present", Handoffs: fileStates["handoffs"] == "present",
		Design: fileStates["design"] == "present",
	}
	return ProjectSummary{
		SchemaVersion: 1, Name: filepath.Base(root.Name()), Git: projectGit(root),
		Foundation: projectFoundationWithMissing(root), Files: files, FileStates: fileStates,
		Harnesses: projectHarnesses(root, r.home, files, c),
	}, nil
}

func projectMarker(root *os.Root, name string, directory bool) bool {
	info, err := root.Lstat(name)
	return err == nil && hasMarkerType(info, directory)
}

func projectMarkerStatus(root *os.Root, name string, directory bool) string {
	info, err := root.Lstat(name)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "missing"
	case err != nil || !hasMarkerType(info, directory):
		return "unreadable"
	}
	file, err := openCheckedProjectFile(root, name, info)
	if err != nil {
		return "unreadable"
	}
	file.Close()
	return "present"
}

func hasMarkerType(info os.FileInfo, directory bool) bool {
	return (directory && info.IsDir()) || (!directory && info.Mode().IsRegular())
}

func openCheckedProjectFile(root *os.Root, name string, info os.FileInfo) (*os.File, error) {
	file, err := root.OpenFile(name, os.O_RDONLY|projectReadFlags, 0)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		file.Close()
		return nil, ErrProjectUnavailable
	}
	return file, nil
}

func readSummaryFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, ErrProjectUnavailable
	}
	file, err := openCheckedProjectFile(root, name, info)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if int64(len(data)) > limit {
		return nil, ErrProjectUnavailable
	}
	return data, err
}

// Linked worktrees have a .git pointer into another directory. The panel
// cannot use that pointer as authority to read outside the registered root.
func projectGit(root *os.Root) ProjectGit {
	marker, err := root.Lstat(".git")
	if errors.Is(err, os.ErrNotExist) {
		return ProjectGit{Status: "missing"}
	}
	unreadable := ProjectGit{Status: "unreadable"}
	if err != nil {
		return unreadable
	}
	if !marker.IsDir() {
		gitfile, err := readSummaryFile(root, ".git", 4096)
		target, linked := strings.CutPrefix(strings.TrimRight(string(gitfile), "\r\n"), "gitdir: ")
		if err == nil && linked && target != "" && !strings.ContainsAny(target, "\r\n\x00") {
			return ProjectGit{Status: "present", LinkedMetadata: true}
		}
		return unreadable
	}
	repo, err := root.OpenRoot(".git")
	if err != nil {
		return unreadable
	}
	defer repo.Close()
	repoInfo, err := repo.Stat(".")
	if err != nil || !os.SameFile(marker, repoInfo) {
		return unreadable
	}
	head, err := readSummaryFile(repo, "HEAD", 4096)
	if err != nil {
		return unreadable
	}
	ref := strings.TrimSpace(string(head))
	if branch, ok := strings.CutPrefix(ref, "ref: refs/heads/"); ok && branch != "" && !strings.ContainsAny(branch, " \t\r\n\x00") {
		return ProjectGit{Status: "present", Available: true, Branch: branch, Worktrees: worktreeCount(repo)}
	}
	if _, err := hex.DecodeString(ref); err == nil && (len(ref) == 40 || len(ref) == 64) {
		return ProjectGit{Status: "present", Available: true, Detached: true, Worktrees: worktreeCount(repo)}
	}
	return unreadable
}

func worktreeCount(repo *os.Root) *int {
	count := 1
	info, err := repo.Lstat("worktrees")
	if errors.Is(err, os.ErrNotExist) {
		return &count
	}
	if err != nil || !info.IsDir() {
		return nil
	}
	list, err := fs.ReadDir(repo.FS(), "worktrees")
	if err != nil {
		return nil
	}
	for _, entry := range list {
		if entry.IsDir() && projectMarker(repo, filepath.Join("worktrees", entry.Name(), "gitdir"), false) {
			count++
		}
	}
	return &count
}

var phaseID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

func projectFoundationWithMissing(root *os.Root) ProjectFoundation {
	state := projectFoundation(root)
	if state.Status == "unavailable" && projectMarkerStatus(root, ".active-orchestrator-state.json", false) == "missing" {
		state.Status = "missing"
	}
	return state
}

func projectFoundation(root *os.Root) ProjectFoundation {
	out := ProjectFoundation{Status: "unavailable", Phases: []ProjectPhase{}}
	data, err := readSummaryFile(root, ".active-orchestrator-state.json", 512<<10)
	if err != nil {
		return out
	}
	var state struct {
		Version    int    `json:"version"`
		Step       string `json:"step"`
		Foundation *struct {
			Version int      `json:"version"`
			Order   []string `json:"order"`
			Phases  map[string]struct {
				Status string `json:"status"`
			} `json:"phases"`
		} `json:"foundation"`
	}
	if json.Unmarshal(data, &state) != nil {
		return out
	}
	out.Version = state.Version
	if state.Version < 2 || state.Version > 5 || (state.Foundation != nil && state.Foundation.Version != 1) {
		out.Status = "unsupported"
		return out
	}
	out.Status = "available"
	if phaseID.MatchString(state.Step) {
		out.Step = state.Step
	}
	if state.Foundation == nil {
		return out
	}
	plan := state.Foundation
	order := slices.Clone(plan.Order)
	var extras []string
	for id := range plan.Phases {
		if !slices.Contains(order, id) {
			extras = append(extras, id)
		}
	}
	slices.Sort(extras)
	order = append(order, extras...)
	seen := make(map[string]bool)
	for _, id := range order {
		phase, exists := plan.Phases[id]
		if !exists || seen[id] || !phaseID.MatchString(id) {
			continue
		}
		seen[id] = true
		status := phase.Status
		switch status {
		case "done", "reused", "in_progress", "pending", "skipped", "deferred", "failed":
		default:
			status = "unknown"
		}
		out.Phases = append(out.Phases, ProjectPhase{ID: id, Status: status})
	}
	return out
}

func projectHarnesses(root *os.Root, home string, files ProjectFiles, c *catalog.Catalog) ProjectHarnesses {
	out := ProjectHarnesses{Own: []ProjectHarness{}, Inherited: []ProjectHarness{}}
	own := make(map[string]bool)
	projectVersions := make(installedHarnessVersions)
	for id, present := range map[string]bool{
		"openspec": files.OpenSpec, "roadmap-generator": files.Roadmap,
		"engram-cloud": files.Memory, "design-system": files.Design,
		"active-roadmap": projectMarker(root, filepath.Join(".active-stack", "roadmap.json"), false),
		"kb-creator":     projectMarker(root, "knowledge-base", true),
	} {
		own[id] = present
	}
	registry, err := agents.NewDefaultRegistry()
	if err == nil {
		for _, agentID := range registry.SupportedAgents() {
			adapter, _ := registry.Get(agentID)
			skills := adapter.PathsFor(root.Name(), model.Project).SkillsDir
			for _, h := range c.ForAgent(adapter.Agent()) {
				name := installedSkillPath(root, skills, h.ID)
				if h.Type == model.HarnessSkill && name != "" && projectMarker(root, name, false) {
					own[h.ID] = true
					projectVersions.observe(h.ID, readInstalledSkillVersion(root, name))
				}
			}
		}
	}

	inherited := make(map[string]bool)
	inheritedVersions := make(installedHarnessVersions)
	if state, err := update.LoadState(home); err == nil {
		out.InheritedAvailable = true
		machine, _ := os.OpenRoot(home)
		if machine != nil {
			defer machine.Close()
		}
		for agent, selection := range state.Agents {
			var selected []model.Harness
			if selection.Mode == model.ModeCustom {
				for _, id := range selection.Custom {
					if h, ok := c.ByID(id); ok && !h.IsStarterOnly() && h.SupportsAgent(agent) {
						selected = append(selected, h)
					}
				}
			} else if selection.Mode.IsValid() {
				for _, h := range c.ForMode(selection.Mode) {
					if h.SupportsAgent(agent) {
						selected = append(selected, h)
					}
				}
			}
			for _, h := range selected {
				inherited[h.ID] = true
			}
			if registry != nil && machine != nil {
				if adapter, exists := registry.Get(agent); exists {
					for _, h := range selected {
						if h.Type != model.HarnessSkill || own[h.ID] {
							continue
						}
						name := installedSkillPath(machine, adapter.SkillsDir(home), h.ID)
						if name != "" {
							inheritedVersions.observe(h.ID, readInstalledSkillVersion(machine, name))
						}
					}
				}
			}
		}
	}
	for _, h := range c.AllHarnesses() {
		entry := ProjectHarness{ID: h.ID, Name: h.Name, Description: catalogText(h.Description), LongDescription: catalogText(h.LongDescription)}
		switch {
		case own[h.ID]:
			entry.Source = "project"
			entry.InstalledVersion = projectVersions.onlyVersion(h.ID)
			out.Own = append(out.Own, entry)
		case inherited[h.ID]:
			entry.Source = "machine"
			entry.InstalledVersion = inheritedVersions.onlyVersion(h.ID)
			out.Inherited = append(out.Inherited, entry)
		}
	}
	return out
}
