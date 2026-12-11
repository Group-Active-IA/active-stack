package drivers

import (
	"context"
	"errors"
)

var ErrGoalPolicyPending = errors.New("selected permission mode has not been applied to the thread")

// ThreadGoal is the objective and accounting reported by the agent for one thread.
type ThreadGoal struct {
	Objective       string `json:"objective"`
	Status          string `json:"status"`
	TokenBudget     *int64 `json:"tokenBudget"`
	TokensUsed      int64  `json:"tokensUsed"`
	TimeUsedSeconds int64  `json:"timeUsedSeconds"`
}

type ThreadGoalState struct {
	Availability string      `json:"availability"`
	Revision     uint64      `json:"revision"`
	Goal         *ThreadGoal `json:"goal"`
}

type ThreadGoalChange struct {
	Action      string `json:"action"`
	Objective   string `json:"objective,omitempty"`
	TokenBudget *int64 `json:"tokenBudget,omitempty"`
}

type ThreadGoalSession interface {
	GoalState() ThreadGoalState
	ChangeGoal(context.Context, ThreadGoalChange) (ThreadGoalState, error)
}
