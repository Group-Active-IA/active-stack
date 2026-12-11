package codex

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const maxGoalBudget = 1<<53 - 1 // largest integer the web client can round-trip

type nativeThreadGoal struct {
	ThreadID string
	drivers.ThreadGoal
}

type nativeGoalResult struct {
	Goal *nativeThreadGoal
}

func validGoalObjective(objective string) bool {
	return utf8.ValidString(objective) && strings.TrimSpace(objective) != "" && utf8.RuneCountInString(objective) <= 4000
}

func validGoalBudget(budget *int64) bool {
	return budget == nil || (*budget > 0 && *budget <= maxGoalBudget)
}

func (g *nativeThreadGoal) validFor(thread string) bool {
	if g.ThreadID != thread || !validGoalObjective(g.Objective) || !validGoalBudget(g.TokenBudget) ||
		g.TokensUsed < 0 || g.TimeUsedSeconds < 0 {
		return false
	}
	switch g.Status {
	case "active", "paused", "blocked", "usageLimited", "budgetLimited", "complete":
		return true
	default:
		return false
	}
}

func unsupportedGoal(err error, method string) bool {
	var failure *rpcFailure
	return errors.As(err, &failure) && (failure.Code == -32601 ||
		(failure.Code == -32600 && (strings.Contains(failure.Message, "goals feature is disabled") ||
			strings.Contains(failure.Message, "unknown variant `"+method+"`"))))
}

func (c *conversation) loadGoal() {
	ctx, cancel := context.WithTimeout(c.ctx, 3*time.Second)
	defer cancel()
	c.mu.Lock()
	if c.goalState.Availability == "" {
		c.setGoalState("checking", nil)
	}
	thread, revision := c.thread, c.goalState.Revision
	c.mu.Unlock()
	var result nativeGoalResult
	err := c.request(ctx, "thread/goal/get", map[string]string{"threadId": thread}, &result)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.goalState.Revision != revision {
		return
	}
	switch {
	case unsupportedGoal(err, "thread/goal/get"):
		c.setGoalState("unsupported", nil)
	case err != nil || (result.Goal != nil && !result.Goal.validFor(thread)):
		c.setGoalState("error", nil)
	default:
		c.setGoalState("available", result.Goal)
	}
}

func (c *conversation) GoalState() drivers.ThreadGoalState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.goalSnapshot()
}

func (c *conversation) goalSnapshot() drivers.ThreadGoalState {
	state := c.goalState
	if state.Availability == "" {
		state.Availability = "ephemeral"
	}
	if state.Goal != nil {
		goal := *state.Goal
		if goal.TokenBudget != nil {
			budget := *goal.TokenBudget
			goal.TokenBudget = &budget
		}
		state.Goal = &goal
	}
	return state
}

func (c *conversation) setGoalState(availability string, goal *nativeThreadGoal) {
	c.goalState.Availability = availability
	c.goalState.Revision++
	c.goalState.Goal = nil
	if goal != nil {
		c.goalState.Goal = &goal.ThreadGoal
	}
}

func (c *conversation) goalActive() bool {
	return c.goalState.Goal != nil && c.goalState.Goal.Status == "active"
}

func (c *conversation) goalLocksPermission() bool {
	// A failed read does not prove that Codex has no active objective.
	return c.goalChanging || c.goalActive() || c.goalState.Availability == "checking" || c.goalState.Availability == "error"
}

func effectiveGoalMode(mode string) string {
	if mode == "" {
		return "read-only"
	}
	return mode
}

func (c *conversation) receiveGoal(msg rpcMessage) bool {
	if msg.Method != "thread/goal/updated" && msg.Method != "thread/goal/cleared" {
		return false
	}
	if c.goalState.Availability == "" || c.goalState.Availability == "unsupported" {
		return true
	}
	var params struct {
		ThreadID string
		Goal     *nativeThreadGoal
	}
	if json.Unmarshal(msg.Params, &params) == nil && params.ThreadID == c.thread {
		if msg.Method == "thread/goal/cleared" {
			c.setGoalState("available", nil)
		} else if params.Goal != nil && params.Goal.validFor(c.thread) {
			c.setGoalState("available", params.Goal)
		}
	}
	return true
}

func (c *conversation) goalRequest(change drivers.ThreadGoalChange) (string, map[string]any, error) {
	goal := c.goalState.Goal
	if change.Action != "save" && (goal == nil || change.Objective != "" || change.TokenBudget != nil) {
		return "", nil, drivers.ErrInvalid
	}
	if c.turn != nil && change.Action != "pause" {
		return "", nil, drivers.ErrPending
	}
	params := map[string]any{"threadId": c.thread, "origin": "user"}
	var status string
	switch change.Action {
	case "clear":
		return "thread/goal/clear", params, nil
	case "pause":
		status = "paused"
	case "resume":
		status = "active"
	case "save":
		objective := strings.TrimSpace(change.Objective)
		if !validGoalObjective(objective) || !validGoalBudget(change.TokenBudget) {
			return "", nil, drivers.ErrInvalid
		}
		params["tokenBudget"] = change.TokenBudget
		if goal == nil || objective != goal.Objective {
			params["objective"] = objective
			status = "active"
			if goal != nil && goal.Status == "paused" {
				status = "paused"
			}
		} else if c.goalActive() {
			// Increasing the budget of an active goal can let it continue.
			status = "active"
		}
	default:
		return "", nil, drivers.ErrInvalid
	}
	if status == "active" && (effectiveGoalMode(c.mode) != effectiveGoalMode(c.appliedGoalMode) ||
		(c.planning != nil && c.planning.Mode == "plan") || c.appliedGoalPlan) {
		return "", nil, drivers.ErrGoalPolicyPending
	}
	if status != "" {
		params["status"] = status
	}
	return "thread/goal/set", params, nil
}

func (c *conversation) ChangeGoal(ctx context.Context, change drivers.ThreadGoalChange) (drivers.ThreadGoalState, error) {
	if err := ctx.Err(); err != nil {
		return c.GoalState(), err
	}
	c.mu.Lock()
	state := c.goalSnapshot()
	if c.closing || c.ctx.Err() != nil {
		c.mu.Unlock()
		return state, drivers.ErrClosed
	}
	if c.goalChanging || state.Availability == "checking" {
		c.mu.Unlock()
		return state, drivers.ErrPending
	}
	if c.savedID == "" || state.Availability != "available" {
		c.mu.Unlock()
		return state, drivers.ErrUnsupported
	}
	method, params, err := c.goalRequest(change)
	if err != nil {
		c.mu.Unlock()
		return state, err
	}
	c.goalChanging = true
	thread := c.thread
	c.mu.Unlock()

	// A browser disconnect cannot cancel a mutation already sent to the agent.
	operation, cancel := context.WithTimeout(c.ctx, 5*time.Second)
	defer cancel()
	var result nativeGoalResult
	if method == "thread/goal/clear" {
		var cleared struct{ Cleared *bool }
		err = c.request(operation, method, params, &cleared)
		if err == nil && cleared.Cleared == nil {
			err = drivers.ErrUnavailable
		}
	} else {
		err = c.request(operation, method, params, &result)
		if err == nil && (result.Goal == nil || !result.Goal.validFor(thread)) {
			err = drivers.ErrUnavailable
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.goalChanging = false
	if c.goalState.Revision == state.Revision {
		if unsupportedGoal(err, method) {
			c.setGoalState("unsupported", nil)
			err = drivers.ErrUnsupported
		} else if err == nil {
			c.setGoalState("available", result.Goal)
		}
	}
	return c.goalSnapshot(), err
}

var _ drivers.ThreadGoalSession = (*conversation)(nil)
