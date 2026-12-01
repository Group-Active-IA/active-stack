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
	Harnesses     ProjectHarnesses  `json:"harnesses"`
}

type ProjectGit struct {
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
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Description     LocalizedText `json:"description"`
	LongDescription LocalizedText `json:"longDescription"`
	Source          string        `json:"source"`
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

	files := ProjectFiles{
		Roadmap:  projectMarker(root, "CHANGES.md", false),
		OpenSpec: projectMarker(root, "openspec", true),
		Memory:   projectMarker(root, filepath.Join(".engram", "active-stack.json"), false),
		Handoffs: projectMarker(root, filepath.Join("knowledge-base", "entrega"), true),
		Design:   projectMarker(root, filepath.Join("design-system", "README.md"), false),
	}
	return ProjectSummary{
		SchemaVersion: 1, Name: filepath.Base(root.Name()), Git: projectGit(root),
		Foundation: projectFoundation(root), Files: files,
		Harnesses: projectHarnesses(root, r.home, files, c),
	}, nil
}

func projectMarker(root *os.Root, name string, directory bool) bool {
	info, err := root.Lstat(name)
	return err == nil && ((directory && info.IsDir()) || (!directory && info.Mode().IsRegular()))
}

func readSummaryFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, ErrProjectUnavailable
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, ErrProjectUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if int64(len(data)) > limit {
		return nil, ErrProjectUnavailable
	}
	return data, err
}

// Linked worktrees have a .git pointer into another directory. The panel
// cannot use that pointer as authority to read outside the registered root.
func projectGit(root *os.Root) ProjectGit {
	if !projectMarker(root, ".git", true) {
		gitfile, err := readSummaryFile(root, ".git", 4096)
		target, linked := strings.CutPrefix(strings.TrimRight(string(gitfile), "\r\n"), "gitdir: ")
		return ProjectGit{LinkedMetadata: err == nil && linked && target != "" &&
			!strings.ContainsAny(target, "\r\n\x00")}
	}
	repo, err := root.OpenRoot(".git")
	if err != nil {
		return ProjectGit{}
	}
	defer repo.Close()
	head, err := readSummaryFile(repo, "HEAD", 4096)
	if err != nil {
		return ProjectGit{}
	}
	ref := strings.TrimSpace(string(head))
	if branch, ok := strings.CutPrefix(ref, "ref: refs/heads/"); ok && branch != "" && !strings.ContainsAny(branch, " \t\r\n\x00") {
		return ProjectGit{Available: true, Branch: branch, Worktrees: worktreeCount(repo)}
	}
	if _, err := hex.DecodeString(ref); err == nil && (len(ref) == 40 || len(ref) == 64) {
		return ProjectGit{Available: true, Detached: true, Worktrees: worktreeCount(repo)}
	}
	return ProjectGit{}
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
			relative, err := filepath.Rel(root.Name(), skills)
			if err != nil || !filepath.IsLocal(relative) || relative == "." {
				continue
			}
			for _, h := range c.ForAgent(adapter.Agent()) {
				if h.Type == model.HarnessSkill && projectMarker(root, filepath.Join(relative, h.ID, "SKILL.md"), false) {
					own[h.ID] = true
				}
			}
		}
	}

	inherited := make(map[string]bool)
	if state, err := update.LoadState(home); err == nil {
		out.InheritedAvailable = true
		for agent, selection := range state.Agents {
			if selection.Mode == model.ModeCustom {
				for _, id := range selection.Custom {
					if h, ok := c.ByID(id); ok && !h.IsStarterOnly() && h.SupportsAgent(agent) {
						inherited[h.ID] = true
					}
				}
			} else if selection.Mode.IsValid() {
				for _, h := range c.ForMode(selection.Mode) {
					if h.SupportsAgent(agent) {
						inherited[h.ID] = true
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
			out.Own = append(out.Own, entry)
		case inherited[h.ID]:
			entry.Source = "machine"
			out.Inherited = append(out.Inherited, entry)
		}
	}
	return out
}
