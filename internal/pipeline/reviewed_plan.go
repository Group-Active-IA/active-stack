package pipeline

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

var (
	ErrPlanUnavailable = errors.New("reviewed plan already cancelled or consumed")
	ErrPlanChanged     = errors.New("reviewed plan changed after preview")
)

// PlannedStep identifies an operation and its stage in execution order.
type PlannedStep struct {
	Stage Stage  `json:"stage"`
	ID    string `json:"id"`
}

// ReviewedPlan owns a single-use executable plan and the ordered description
// shown to the caller. Keep it server-side, since the preview contains no code.
type ReviewedPlan struct {
	targets []string
	guard   []targetState
	mu      sync.Mutex
	plan    *StagePlan
	preview []PlannedStep
}

// ReviewPlan captures the step order without running any steps. The builder
// transfers ownership of the step values and their inputs to the reviewed plan.
func ReviewPlan(plan StagePlan) *ReviewedPlan {
	plan.Prepare = slices.Clone(plan.Prepare)
	plan.Apply = slices.Clone(plan.Apply)
	return &ReviewedPlan{plan: &plan, preview: describePlan(plan), targets: slices.Clone(plan.Targets)}
}

// ReviewPlanWithTargetGuard records metadata for the local targets known to
// the builder without reading file contents. A changed target requires a new
// preview. Steps that delegate to external installers can have other effects.
func ReviewPlanWithTargetGuard(plan StagePlan) (*ReviewedPlan, error) {
	reviewed := ReviewPlan(plan)
	for _, path := range reviewed.targets {
		state, err := observeTarget(path)
		if err != nil {
			return nil, fmt.Errorf("inspect planned target %q: %w", path, err)
		}
		reviewed.guard = append(reviewed.guard, state)
	}
	return reviewed, nil
}

// Targets returns a detached list of local files and directories known to the
// builder. For a restore the list is the candidate destinations in the backup.
func (p *ReviewedPlan) Targets() []string {
	return slices.Clone(p.targets)
}

func describePlan(plan StagePlan) []PlannedStep {
	out := make([]PlannedStep, 0, len(plan.Prepare)+len(plan.Apply))
	for _, step := range plan.Prepare {
		out = append(out, PlannedStep{Stage: StagePrepare, ID: step.ID()})
	}
	for _, step := range plan.Apply {
		out = append(out, PlannedStep{Stage: StageApply, ID: step.ID()})
	}
	return out
}

// Preview returns a detached copy for display.
func (p *ReviewedPlan) Preview() []PlannedStep {
	return slices.Clone(p.preview)
}

// Cancel discards the plan if it has not been consumed. It runs no steps.
func (p *ReviewedPlan) Cancel() bool {
	return p.take() != nil
}

func (p *ReviewedPlan) take() *StagePlan {
	p.mu.Lock()
	defer p.mu.Unlock()
	plan := p.plan
	p.plan = nil
	return plan
}

// Execute consumes the captured plan and uses the unchanged orchestration and
// rollback policy. Apply and Cancel can race, but only one can consume the plan.
func (p *ReviewedPlan) Execute(o *Orchestrator) ExecutionResult {
	plan := p.take()
	if plan == nil {
		return ExecutionResult{Err: ErrPlanUnavailable}
	}
	if !slices.Equal(p.preview, describePlan(*plan)) {
		return ExecutionResult{Err: ErrPlanChanged}
	}
	for _, before := range p.guard {
		now, err := observeTarget(before.path)
		if err != nil {
			return ExecutionResult{Err: fmt.Errorf("%w: inspect planned target %q: %w", ErrPlanChanged, before.path, err)}
		}
		if !before.matches(now) {
			return ExecutionResult{Err: fmt.Errorf("%w: %q", ErrPlanChanged, before.path)}
		}
	}
	return o.Execute(*plan)
}
