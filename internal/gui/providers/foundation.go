package providers

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/gui/session"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

//go:embed assets/phase-catalog.json
var phaseCatalogJSON []byte

const foundationCatalogPin = "e8a150f504444a01b8f63c6b9d284c1729e73efc"

type FoundationPhase struct {
	ID       string   `json:"id"`
	Required bool     `json:"required"`
	Skill    string   `json:"skill"`
	Purpose  string   `json:"purpose"`
	Requires string   `json:"requirements"`
	Variants []string `json:"variants"`
	Action   *string  `json:"action"`
	Status   string   `json:"status,omitempty"`

	Variant     string               `json:"variant,omitempty"`
	Display     string               `json:"display"`
	BlockedBy   []string             `json:"blockedBy"`
	Artifacts   []FoundationArtifact `json:"artifacts"`
	Drift       bool                 `json:"drift,omitempty"`
	Unrecorded  bool                 `json:"unrecorded,omitempty"`
	Requestable bool                 `json:"requestable"`
	// Planned is false for optional phases the approved plan leaves out on purpose.
	Planned bool `json:"planned"`
}

type FoundationAgent struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Launchable bool   `json:"launchable"`
}

type FoundationView struct {
	SchemaVersion int                `json:"schemaVersion"`
	Status        string             `json:"status"`
	Version       int                `json:"version,omitempty"`
	Step          string             `json:"step,omitempty"`
	Phases        []FoundationPhase  `json:"phases"`
	Agents        []FoundationAgent  `json:"agents"`
	Route         string             `json:"route"`
	Progress      FoundationProgress `json:"progress"`
}

type foundationSessions interface {
	Programs() []session.Program
	StartWithPrompt(projectID, agent, prompt string, size session.Size) (session.Session, error)
}

type Foundation struct {
	registry  *ProjectRegistry
	terminals foundationSessions
	phases    []FoundationPhase
	agents    []model.Agent
}

func NewFoundation(registry *ProjectRegistry, terminals foundationSessions, c *catalog.Catalog) (*Foundation, error) {
	harness, found := c.ByID("active-orchestrator")
	if !found || harness.Source.Ref != foundationCatalogPin {
		return nil, errors.New("foundation catalog pin mismatch")
	}
	decoder := json.NewDecoder(bytes.NewReader(phaseCatalogJSON))
	decoder.DisallowUnknownFields()
	var definition struct {
		Version int               `json:"schemaVersion"`
		Phases  []FoundationPhase `json:"phases"`
	}
	if err := decoder.Decode(&definition); err != nil {
		return nil, err
	}
	if decoder.Decode(new(any)) != io.EOF || definition.Version != 1 || len(definition.Phases) == 0 {
		return nil, errors.New("unsupported foundation catalog")
	}
	used := make(map[string]bool)
	for _, phase := range definition.Phases {
		if used[phase.ID] || !phaseID.MatchString(phase.ID) || phase.Skill == "" || phase.Purpose == "" ||
			(phase.Action != nil && !phaseID.MatchString(*phase.Action)) {
			return nil, fmt.Errorf("invalid foundation phase %q", phase.ID)
		}
		used[phase.ID] = true
	}
	return &Foundation{registry: registry, terminals: terminals, phases: definition.Phases, agents: slices.Clone(harness.Agents)}, nil
}

func (f *Foundation) agentsView() []FoundationAgent {
	current := f.terminals.Programs()
	items := []FoundationAgent{}
	for _, agent := range f.agents {
		program, supported := agentPrograms[agent]
		if !supported || foundationPrompt(string(agent), "kb") == "" {
			continue
		}
		items = append(items, FoundationAgent{
			ID: string(agent), Name: program.name,
			Launchable: slices.ContainsFunc(current, func(p session.Program) bool { return p.ID == string(agent) }),
		})
	}
	return items
}

var legacyFoundationKeys = map[string]string{
	"discovery": "discovery", "kb": "kb", "visual-design": "visual_design", "roadmap": "roadmap",
	"find-skill": "skills", "registry": "registry", "agents": "agents",
}

func legacyFoundationStatuses(root *os.Root) map[string]string {
	data, err := readSummaryFile(root, ".active-orchestrator-state.json", 512<<10)
	if err != nil {
		return nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil || len(fields["foundation"]) != 0 && string(fields["foundation"]) != "null" {
		return nil
	}
	out := make(map[string]string)
	for phase, key := range legacyFoundationKeys {
		if len(fields[key]) == 0 {
			continue
		}
		var record *struct {
			Status string `json:"status"`
		}
		if json.Unmarshal(fields[key], &record) == nil && record != nil {
			switch record.Status {
			case "done", "reused", "in_progress", "pending", "skipped", "deferred", "failed":
				out[phase] = record.Status
			default:
				out[phase] = "recorded"
			}
		}
	}
	return out
}

func (f *Foundation) View(project string) (FoundationView, error) {
	root, err := f.registry.OpenProject(project)
	if err != nil {
		return FoundationView{}, errors.Join(ErrProjectUnavailable, err)
	}
	defer root.Close()
	state := projectFoundation(root)
	statuses := make(map[string]string)
	if state.Status == "available" && len(state.Phases) == 0 {
		statuses = legacyFoundationStatuses(root)
	} else {
		for _, recorded := range state.Phases {
			statuses[recorded.ID] = recorded.Status
		}
	}
	// Follow the recorded order for entries in the approved plan, then show all
	// catalog entries that have no place in that order.
	var order []FoundationPhase
	added := make(map[string]bool)
	add := func(phase FoundationPhase) {
		if added[phase.ID] {
			return
		}
		added[phase.ID] = true
		phase.Status = statuses[phase.ID]
		if phase.Status == "" {
			phase.Status = "unrecorded"
		}
		order = append(order, phase)
	}
	for _, recorded := range state.Phases {
		for _, phase := range f.phases {
			if phase.ID == recorded.ID {
				add(phase)
				break
			}
		}
	}
	for _, phase := range f.phases {
		add(phase)
	}

	view := FoundationView{
		SchemaVersion: 1, Status: state.Status, Version: state.Version, Step: state.Step,
		Phases: order, Agents: f.agentsView(),
	}
	inPlan := make(map[string]bool)
	for _, recorded := range state.Phases {
		inPlan[recorded.ID] = true
	}
	f.applyFoundationState(root, &view, inPlan)
	return view, nil
}

type FoundationRequest struct {
	Phase     string `json:"phase"`
	Agent     string `json:"agent"`
	Confirmed bool   `json:"confirmed"`
	session.Size
}

type FoundationLaunch struct {
	Command    string           `json:"command"`
	Launchable bool             `json:"launchable"`
	Session    *session.Session `json:"session,omitempty"`
}

func foundationPrompt(agent, action string) string {
	switch model.Agent(agent) {
	case model.AgentClaude, model.AgentOpenCode:
		// OpenCode registers only the active-orchestrator command: the phase goes as its argument.
		return "/active-orchestrator " + action
	case model.AgentCodex:
		return "$active-orchestrator " + action
	case model.AgentAntigravity:
		return "/active-orchestrator:" + action
	default:
		return ""
	}
}

func (f *Foundation) Request(project string, request FoundationRequest) (FoundationLaunch, error) {
	view, err := f.View(project)
	if err != nil {
		return FoundationLaunch{}, err
	}
	selected := slices.IndexFunc(view.Phases, func(p FoundationPhase) bool { return p.ID == request.Phase })
	agent := slices.IndexFunc(view.Agents, func(a FoundationAgent) bool { return a.ID == request.Agent })
	action := ""
	switch {
	case agent < 0:
		return FoundationLaunch{}, ErrProjectInput
	case request.Phase == "init":
		// The orchestrator itself asks route and plan; the GUI never decides them.
		action = "init"
	case selected < 0 || view.Phases[selected].Action == nil:
		return FoundationLaunch{}, ErrProjectInput
	case !view.Phases[selected].Requestable:
		return FoundationLaunch{}, ErrProjectBlocked
	default:
		action = *view.Phases[selected].Action
	}
	launch := FoundationLaunch{
		Command:    foundationPrompt(request.Agent, action),
		Launchable: view.Agents[agent].Launchable && view.Status != "unsupported",
	}
	if !request.Confirmed {
		return launch, nil
	}
	if !launch.Launchable {
		return FoundationLaunch{}, ErrProjectUnavailable
	}
	started, err := f.terminals.StartWithPrompt(project, request.Agent, launch.Command, request.Size)
	if errors.Is(err, session.ErrInvalid) {
		return FoundationLaunch{}, ErrProjectInput
	}
	if err != nil {
		return FoundationLaunch{}, errors.Join(ErrProjectUnavailable, err)
	}
	launch.Session = &started
	return launch, nil
}
