package pipeline

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestRollbackIncludesTheStepThatFailed(t *testing.T) {
	var order []string
	result := NewOrchestrator(DefaultRollbackPolicy()).Execute(StagePlan{Apply: []Step{
		newRollbackStep("ok", &order, nil), newRollbackStep("half", &order, errors.New("halfway")), newRollbackStep("never", &order, nil),
	}})
	if want := []string{"run:ok", "run:half", "rollback:half", "rollback:ok"}; !reflect.DeepEqual(order, want) {
		t.Errorf("order = %v, want %v", order, want)
	}
	if !result.Rollback.Success {
		t.Errorf("rollback = %v", result.Rollback.Err)
	}
}

type stuckStep struct {
	*rollbackTestStep
}

func (s stuckStep) Rollback() error {
	_ = s.rollbackTestStep.Rollback()
	return errors.New("cannot restore x")
}

func TestARollbackErrorDoesNotStopTheRest(t *testing.T) {
	var order []string
	result := NewOrchestrator(DefaultRollbackPolicy()).Execute(StagePlan{Apply: []Step{
		newRollbackStep("first", &order, nil),
		stuckStep{newRollbackStep("second", &order, nil)},
		stuckStep{newRollbackStep("third", &order, errors.New("the cause"))},
	}})
	if got := order[len(order)-1]; got != "rollback:first" {
		t.Errorf("order = %v", order)
	}
	if result.Rollback.Success || !strings.Contains(result.Err.Error(), "the cause") || strings.Count(result.Err.Error(), "cannot restore x") != 1 {
		t.Errorf("the cause and each conflict must be told once: %v", result.Err)
	}
}
