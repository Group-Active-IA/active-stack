package codex

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	maxPlanSteps = 32
	maxPlanStep  = 512
	maxPlanText  = 24 << 10
)

type nativePlanStep struct {
	Step   string
	Status string
}

func (c *conversation) loadPlanning(resumed bool) {
	ctx, cancel := context.WithTimeout(c.ctx, 2*time.Second)
	defer cancel()
	var result struct{ Data []struct{ Mode string } }
	err := c.request(ctx, "collaborationMode/list", struct{}{}, &result)
	available := err == nil &&
		slices.ContainsFunc(result.Data, func(mode struct{ Mode string }) bool { return mode.Mode == "plan" }) &&
		slices.ContainsFunc(result.Data, func(mode struct{ Mode string }) bool { return mode.Mode == "default" })

	c.mu.Lock()
	defer c.mu.Unlock()
	c.planning = &drivers.PlanningState{Available: available && c.modelName != "", Mode: "default"}
	c.resetPlanMode = resumed
}

func (c *conversation) PlanningState() *drivers.PlanningState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.planningSnapshot()
}

func (c *conversation) planningSnapshot() *drivers.PlanningState {
	if c.planning == nil {
		return nil
	}
	state := *c.planning
	state.Steps = slices.Clone(state.Steps)
	return &state
}

func (c *conversation) SetPlanningMode(ctx context.Context, mode string) (*drivers.PlanningState, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing || c.ctx.Err() != nil {
		return nil, drivers.ErrClosed
	}
	if c.planning == nil || !c.planning.Available {
		return nil, drivers.ErrUnsupported
	}
	if c.turn != nil || c.goalLocksPermission() {
		return nil, drivers.ErrPending
	}
	switch mode {
	case "plan", "default":
		c.planning.Mode = mode
	case "reject":
		if c.planning.Mode != "plan" || c.planning.Status != "completed" || c.planning.Proposal == "" {
			return nil, drivers.ErrInvalid
		}
		c.planning.Status = "rejected"
	default:
		return nil, drivers.ErrInvalid
	}
	c.planning.Revision++
	return c.planningSnapshot(), nil
}

// collabParams is called while reserving a turn with the conversation mutex held.
// A default-mode turn needs explicit parameters after Plan because Codex keeps
// the mode and permissions of the last turn.
func (c *conversation) collabParams(turn *turnState) map[string]any {
	if c.planning == nil || !c.planning.Available {
		return nil
	}
	model, effort := c.modelName, c.effort
	if c.modelSel != "" {
		model = c.modelSel
	}
	if c.override != "" {
		effort = c.override
	}
	var requestedEffort any
	if effort != "" {
		requestedEffort = effort
	}
	mode := c.planning.Mode
	turn.planning = mode == "plan"
	if !turn.planning && !c.resetPlanMode {
		return nil
	}
	if turn.planning {
		c.resetPlanMode = true
		*c.planning = drivers.PlanningState{Available: true, Mode: mode, Status: "running", Revision: c.planning.Revision + 1}
		c.planItem = ""
	}
	return map[string]any{"mode": mode, "settings": map[string]any{
		"model": model, "reasoning_effort": requestedEffort, "developer_instructions": nil,
	}}
}

func (c *conversation) applyPlanNotification(method string, n notification) {
	if !c.turn.planning || c.turn.interrupting || c.planning == nil {
		return
	}
	switch method {
	case "turn/plan/updated":
		c.planning.Explanation = boundedPlanText(n.Explanation, maxPlanStep)
		steps := make([]drivers.PlanningStep, 0, min(len(n.Plan), maxPlanSteps))
		for _, step := range n.Plan[:min(len(n.Plan), maxPlanSteps)] {
			switch step.Status {
			case "pending", "inProgress", "completed":
			default:
				continue
			}
			text := strings.TrimSpace(boundedPlanText(step.Step, maxPlanStep))
			if text != "" {
				steps = append(steps, drivers.PlanningStep{Text: text, Status: step.Status})
			}
		}
		c.planning.Steps = steps
	case "item/plan/delta":
		if n.ItemID == "" {
			return
		}
		if c.planItem != n.ItemID {
			c.planItem = n.ItemID
			c.planning.Proposal = ""
		}
		if len(c.planning.Proposal) < maxPlanText {
			c.planning.Proposal = boundedPlanText(c.planning.Proposal+n.Delta, maxPlanText)
		}
	case "item/completed":
		if n.Item.Type != "plan" {
			return
		}
		c.planItem = n.Item.ID
		c.planning.Proposal = boundedPlanText(n.Item.Text, maxPlanText)
	default:
		return
	}
	c.planning.TurnID = c.turn.id
	c.planning.Revision++
}

func (c *conversation) finishPlan(turn *turnState, status string) {
	if turn.planning && c.planning != nil {
		c.planning.TurnID, c.planning.Status = turn.id, status
		c.planning.Revision++
	}
}

func (c *conversation) rejectUnstartedPlan(turn *turnState, err error) bool {
	var failure *rpcFailure
	if !turn.planning || !errors.As(err, &failure) {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.turn != turn || turn.id != "" {
		return false
	}
	c.finishPlan(turn, "failed")
	c.turn = nil
	c.emit(drivers.Event{Type: "turn.failed"})
	close(turn.done)
	return true
}

func boundedPlanText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	const suffix = "…"
	return strings.ToValidUTF8(text[:limit-len(suffix)], "") + suffix
}

var _ drivers.PlanningSession = (*conversation)(nil)
