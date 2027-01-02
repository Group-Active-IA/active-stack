package install

import (
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/verify"
)

// A warning of the verification is shown and does not undo the install.
func TestVerifyStepShowsWarnings(t *testing.T) {
	warning := &verify.Warnings{Checks: []verify.CheckResult{{ID: "path:engram", Error: "engram is not in PATH", Status: verify.CheckStatusWarning}}}
	var events []pipeline.ProgressEvent
	step := &verifyStep{fn: func() error { return warning }, onProgress: func(e pipeline.ProgressEvent) { events = append(events, e) }}
	if err := step.Run(); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	if len(events) != 1 || events[0].Status != pipeline.StepStatusDegraded || events[0].StepID != step.ID() || !errors.Is(events[0].Err, warning) {
		t.Fatalf("events = %+v", events)
	}

	failed := errors.New("failed")
	step.fn = func() error { return failed }
	if err := step.Run(); !errors.Is(err, failed) || len(events) != 1 {
		t.Errorf("a failure: %v, %d events", err, len(events))
	}
}
