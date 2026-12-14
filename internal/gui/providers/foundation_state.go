package providers

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// ErrProjectBlocked means the requested phase has unmet hard dependencies or is
// already present.
var ErrProjectBlocked = errors.New("foundation phase is not requestable")

type FoundationArtifact struct {
	Path    string `json:"path"`
	Present bool   `json:"present"`
	Detail  string `json:"detail,omitempty"`
}

type FoundationProgress struct {
	RequiredPresent int `json:"requiredPresent"`
	RequiredTotal   int `json:"requiredTotal"`
	OptionalPresent int `json:"optionalPresent"`
	OptionalTotal   int `json:"optionalTotal"`
}

// foundationHardDeps lives in Go on purpose: phase-catalog.json is pinned to the
// orchestrator skill and rejects unknown fields. Soft orders (discovery before
// kb, registry before agents) are not blocking.
var foundationHardDeps = map[string][]string{
	"roadmap":         {"kb"},
	"task-management": {"roadmap"},
	"team-mode":       {"roadmap"},
	"agents":          {"kb", "roadmap", "task-management"},
}

type recordedPhase struct {
	Variant  string
	Requires []string
	Outputs  []string
}

func foundationRecords(root *os.Root) map[string]recordedPhase {
	out := make(map[string]recordedPhase)
	data, err := readSummaryFile(root, ".active-orchestrator-state.json", 512<<10)
	if err != nil {
		return out
	}
	var state struct {
		Foundation *struct {
			Phases map[string]struct {
				Variant  string   `json:"variant"`
				Requires []string `json:"requires"`
				Outputs  []string `json:"outputs"`
			} `json:"phases"`
		} `json:"foundation"`
	}
	if json.Unmarshal(data, &state) != nil || state.Foundation == nil {
		return out
	}
	for id, phase := range state.Foundation.Phases {
		if !phaseID.MatchString(id) {
			continue
		}
		record := recordedPhase{}
		if phaseID.MatchString(phase.Variant) {
			record.Variant = phase.Variant
		}
		for _, dep := range phase.Requires {
			if phaseID.MatchString(dep) && len(record.Requires) < 16 {
				record.Requires = append(record.Requires, dep)
			}
		}
		for _, output := range phase.Outputs {
			if safeRelative(output) && len(record.Outputs) < 16 {
				record.Outputs = append(record.Outputs, output)
			}
		}
		out[id] = record
	}
	return out
}

// safeRelative accepts only clean, relative, forward-slash paths without "..".
func safeRelative(p string) bool {
	if p == "" || len(p) > 200 || strings.ContainsAny(p, "\\:\x00") || strings.HasPrefix(p, "/") {
		return false
	}
	clean := path.Clean(strings.TrimSuffix(p, "/"))
	return clean == strings.TrimSuffix(p, "/") && clean != "." && !strings.HasPrefix(clean, "../") && clean != ".."
}

// kb-creator names the ten files with an underscore (01_vision…); a hyphen is accepted too.
var kbFile = regexp.MustCompile(`^(0[1-9]|10)[-_].+\.md$`)

func defaultArtifacts(root *os.Root, id string) []FoundationArtifact {
	file := func(p string) FoundationArtifact {
		info, err := root.Lstat(p)
		return FoundationArtifact{Path: p, Present: err == nil && info.Mode().IsRegular()}
	}
	switch id {
	case "discovery":
		return []FoundationArtifact{file("discovery/discovery.md")}
	case "kb":
		count := 0
		if dir, err := root.Open("knowledge-base"); err == nil {
			names, _ := dir.Readdirnames(-1)
			_ = dir.Close()
			for _, name := range names {
				if kbFile.MatchString(name) {
					count++
				}
			}
		}
		detail := ""
		if count > 0 {
			detail = strings.Join([]string{itoa(min(count, 10)), "10"}, "/")
		}
		return []FoundationArtifact{{Path: "knowledge-base/", Present: count >= 10, Detail: detail}}
	case "visual-design":
		return []FoundationArtifact{file("design-system/README.md")}
	case "roadmap":
		return []FoundationArtifact{file("CHANGES.md")}
	case "task-management":
		return []FoundationArtifact{file(".active-stack/roadmap.json")}
	case "team-mode":
		return []FoundationArtifact{file(".active-stack/team.json")}
	case "memory-policy":
		return []FoundationArtifact{file(".engram/active-stack.json")}
	case "registry":
		return []FoundationArtifact{file(".atl/skill-registry.md")}
	case "agents":
		// Marker name is TBD in the guide; a block mentioning it in either file counts.
		for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
			data, err := readSummaryFile(root, name, 512<<10)
			if err == nil && strings.Contains(string(data), "active-stack:agent-instruction") {
				return []FoundationArtifact{{Path: name, Present: true}}
			}
		}
		return []FoundationArtifact{{Path: "CLAUDE.md / AGENTS.md", Present: false}}
	}
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for ; n > 0; n /= 10 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
	}
	return string(digits)
}

func recordedArtifacts(root *os.Root, outputs []string) []FoundationArtifact {
	items := make([]FoundationArtifact, 0, len(outputs))
	for _, output := range outputs {
		info, err := root.Lstat(strings.TrimSuffix(output, "/"))
		items = append(items, FoundationArtifact{Path: output, Present: err == nil && (info.Mode().IsRegular() || info.IsDir())})
	}
	return items
}

// applyFoundationState fills display, artifacts, drift, blockers and requestable.
func (f *Foundation) applyFoundationState(root *os.Root, view *FoundationView, inPlan map[string]bool) {
	records := foundationRecords(root)
	known := make(map[string]bool)
	for _, phase := range view.Phases {
		known[phase.ID] = true
	}
	// Until a plan exists nothing is "outside the plan": that label only makes sense once the orchestrator recorded one.
	hasPlan := len(inPlan) != 0 || len(records) != 0
	for i := range view.Phases {
		phase := &view.Phases[i]
		record := records[phase.ID]
		phase.Variant = record.Variant
		phase.Planned = !hasPlan || phase.Required || inPlan[phase.ID] || phase.Status != "unrecorded"
		phase.Artifacts = defaultArtifacts(root, phase.ID)
		if len(record.Outputs) != 0 {
			phase.Artifacts = recordedArtifacts(root, record.Outputs)
		} else if phase.ID == "memory-policy" && record.Variant == "local" && (phase.Status == "done" || phase.Status == "reused") {
			// Local memory writes no file: the recorded decision is the evidence.
			phase.Artifacts = nil
		}
		any, all := false, len(phase.Artifacts) != 0
		for _, artifact := range phase.Artifacts {
			any = any || artifact.Present
			all = all && artifact.Present
		}
		switch {
		case view.Status == "unsupported":
			phase.Display = "unsupported"
		case phase.Status == "in_progress":
			phase.Display = "in_progress"
		case phase.Status == "failed":
			phase.Display = "failed"
		case phase.Status == "skipped" || phase.Variant == "off":
			phase.Display = "skipped"
		case phase.Status == "deferred":
			phase.Display = "deferred"
		case phase.Status == "done" || phase.Status == "reused":
			if len(phase.Artifacts) == 0 || all {
				phase.Display = "present"
				if phase.Status == "reused" {
					phase.Display = "reused"
				}
			} else {
				phase.Display, phase.Drift = "missing", true
			}
		default:
			phase.Display = "missing"
			phase.Unrecorded = any
		}
	}
	display := make(map[string]string)
	for _, phase := range view.Phases {
		display[phase.ID] = phase.Display
	}
	for i := range view.Phases {
		phase := &view.Phases[i]
		deps := slices.Clone(foundationHardDeps[phase.ID])
		for _, dep := range records[phase.ID].Requires {
			if !slices.Contains(deps, dep) {
				deps = append(deps, dep)
			}
		}
		for _, dep := range deps {
			if !known[dep] || dep == phase.ID {
				continue
			}
			if !requiredPhase(view.Phases, dep) && (!inPlan[dep] || display[dep] == "skipped" || display[dep] == "deferred") {
				continue
			}
			if !satisfied(display[dep]) {
				phase.BlockedBy = append(phase.BlockedBy, dep)
			}
		}
		if len(phase.BlockedBy) != 0 && !satisfied(phase.Display) && phase.Display != "in_progress" && phase.Display != "unsupported" {
			phase.Display = "blocked"
		}
		phase.Requestable = view.Status == "available" && !satisfied(phase.Display) && phase.Display != "blocked" &&
			phase.Display != "unsupported" && phase.Action != nil
		if phase.Required {
			view.Progress.RequiredTotal++
			if satisfied(phase.Display) {
				view.Progress.RequiredPresent++
			}
		} else {
			view.Progress.OptionalTotal++
			if satisfied(phase.Display) {
				view.Progress.OptionalPresent++
			}
		}
	}
	view.Route = "foundation"
	if view.Status == "unavailable" || view.Status == "missing" {
		view.Route = "none"
	}
}

// satisfied is true for a phase whose result exists, whether it was made now or reused.
func satisfied(display string) bool { return display == "present" || display == "reused" }

func requiredPhase(phases []FoundationPhase, id string) bool {
	i := slices.IndexFunc(phases, func(p FoundationPhase) bool { return p.ID == id })
	return i >= 0 && phases[i].Required
}

// foundationGraphIsAcyclic validates the hard dependency table.
func foundationGraphIsAcyclic() bool {
	state := make(map[string]int)
	var visit func(string) bool
	visit = func(id string) bool {
		switch state[id] {
		case 1:
			return false
		case 2:
			return true
		}
		state[id] = 1
		for _, dep := range foundationHardDeps[id] {
			if !visit(dep) {
				return false
			}
		}
		state[id] = 2
		return true
	}
	for id := range foundationHardDeps {
		if !visit(id) {
			return false
		}
	}
	return true
}
