package app

import (
	"context"
	"sync"

	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

// PreparedOperation keeps executable steps in memory behind a detached
// preview. A transport can retain the operation until the user confirms.
type PreparedOperation[Outcome any] struct {
	mu          sync.Mutex
	plan        *pipeline.ReviewedPlan
	apply       func(context.Context) Outcome
	unavailable func() Outcome
}

func reviewOperation(plan pipeline.StagePlan, guardTargets bool) (*pipeline.ReviewedPlan, error) {
	if guardTargets {
		return pipeline.ReviewPlanWithTargetGuard(plan)
	}
	return pipeline.ReviewPlan(plan), nil
}

// Targets returns a detached list of local paths known to the engine.
func (p *PreparedOperation[Outcome]) Targets() []string {
	return p.plan.Targets()
}

// Preview describes the steps in execution order, without internal data.
func (p *PreparedOperation[Outcome]) Preview() []pipeline.PlannedStep {
	return p.plan.Preview()
}

// Cancel discards an operation before it can execute any steps.
func (p *PreparedOperation[Outcome]) Cancel() bool {
	if p.takeApply() == nil {
		return false
	}
	return p.plan.Cancel()
}

func (p *PreparedOperation[Outcome]) takeApply() func(context.Context) Outcome {
	p.mu.Lock()
	defer p.mu.Unlock()

	apply := p.apply
	p.apply = nil
	return apply
}

// Apply claims the operation, runs application preflight and executes the
// captured plan. A guarded or failed operation requires a fresh preview.
func (p *PreparedOperation[Outcome]) Apply(ctx context.Context) Outcome {
	apply := p.takeApply()
	if apply == nil {
		return p.unavailable()
	}
	defer p.plan.Cancel()
	return apply(ctx)
}
