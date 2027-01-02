package pipeline

import (
	"errors"
	"fmt"
)

// RollbackPolicy controls whether rollback is triggered on stage failure.
type RollbackPolicy struct {
	OnApplyFailure bool
}

// DefaultRollbackPolicy returns a policy that rolls back on any Apply failure.
func DefaultRollbackPolicy() RollbackPolicy {
	return RollbackPolicy{OnApplyFailure: true}
}

// ShouldRollback returns true when the policy mandates rollback for the
// given stage failure.
func (p RollbackPolicy) ShouldRollback(stage Stage, err error) bool {
	if err == nil {
		return false
	}
	return stage == StageApply && p.OnApplyFailure
}

// ExecuteRollback goes over the Apply steps that ran, in reverse order, and
// calls Rollback() on each one that implements RollbackStep. The step that
// failed is included, because it can have written part of its changes. An error
// does not stop the rest: every step gets its chance to restore.
// Steps that do not implement RollbackStep are silently skipped.
func ExecuteRollback(steps []StepResult, stepIndex map[string]Step) StageResult {
	result := StageResult{Stage: StageRollback, Success: true}
	// Several steps can share one backup and report the same file.
	reported := map[string]bool{}
	var errs []error

	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i].Status != StepStatusSucceeded && steps[i].Status != StepStatusFailed {
			continue
		}
		step, ok := stepIndex[steps[i].StepID].(RollbackStep)
		if !ok {
			continue
		}

		item := StepResult{StepID: step.ID(), Status: StepStatusRolledBack}
		if err := step.Rollback(); err != nil {
			item.Status = StepStatusFailed
			item.Err = err
			result.Success = false
			if !reported[err.Error()] {
				reported[err.Error()] = true
				errs = append(errs, fmt.Errorf("rollback step %q: %w", step.ID(), err))
			}
		}
		result.Steps = append(result.Steps, item)
	}

	result.Err = errors.Join(errs...)
	return result
}
