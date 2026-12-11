package drivers

import "context"

// PlanningSession exposes an agent's collaboration mode and the latest plan.
type PlanningSession interface {
	PlanningState() *PlanningState
	SetPlanningMode(ctx context.Context, mode string) (*PlanningState, error)
}

// PlanningState is a bounded projection of the last planning turn.
type PlanningState struct {
	Available   bool           `json:"available"`
	Mode        string         `json:"mode"`
	Revision    uint64         `json:"revision"`
	TurnID      string         `json:"turnId,omitempty"`
	Status      string         `json:"status,omitempty"`
	Explanation string         `json:"explanation,omitempty"`
	Proposal    string         `json:"proposal,omitempty"`
	Steps       []PlanningStep `json:"steps,omitempty"`
}

type PlanningStep struct {
	Text   string `json:"text"`
	Status string `json:"status"`
}
