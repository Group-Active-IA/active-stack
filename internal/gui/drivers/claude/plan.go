package claude

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// maxPlanText bounds the plan shown to the person; a longer one is cut and marked.
// maxPlanInput bounds the whole ExitPlanMode request, which may carry more fields.
const (
	maxPlanText  = 32 << 10
	maxPlanInput = 96 << 10
)

// planApproval turns the agent's ExitPlanMode call into a plan for the person.
func planApproval(e wireEvent) (drivers.Approval, bool) {
	var input struct {
		Plan string `json:"plan"`
	}
	if json.Unmarshal(e.Request.Input, &input) != nil || strings.TrimSpace(input.Plan) == "" || !utf8.ValidString(input.Plan) {
		return drivers.Approval{}, false
	}
	plan, truncated := cut(input.Plan, maxPlanText)
	return drivers.Approval{ID: e.RequestID, Kind: drivers.KindPlan, Tool: e.Request.Tool, Plan: plan, PlanTruncated: truncated}, true
}

// planModeChange is the mode the CLI takes when the person allows this call: plan
// mode for EnterPlanMode, and for ExitPlanMode the mode the person had before
// planning (accept edits when it is not known). "" for any other tool.
func (s *conversation) planModeChange(tool string) string {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	switch tool {
	case "EnterPlanMode":
		if s.mode != "plan" {
			s.modeBeforePlan = s.mode
		}
		s.mode = "plan"
		return "plan"
	case "ExitPlanMode":
		next := s.modeBeforePlan
		if next == "" || next == "plan" {
			next = "acceptEdits"
		}
		s.mode, s.modeBeforePlan = next, ""
		return next
	}
	return ""
}

// setModeRule is the permission update that moves the CLI itself to a mode.
func setModeRule(mode string) []any {
	return []any{map[string]any{"type": "setMode", "mode": cliMode(mode), "destination": "session"}}
}
