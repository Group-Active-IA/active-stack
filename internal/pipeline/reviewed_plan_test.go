package pipeline

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type reviewedTestStep struct {
	id    string
	write func() error
}

func (s *reviewedTestStep) ID() string { return s.id }
func (s *reviewedTestStep) Run() error { return s.write() }

func TestReviewedPlanCancelDoesNotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot")
	step := &reviewedTestStep{"snapshot", func() error { return os.WriteFile(path, []byte("snapshot"), 0600) }}
	plan := ReviewPlan(StagePlan{Prepare: []Step{step}})
	if len(plan.Preview()) != 1 {
		t.Fatal("missing preview step")
	}
	if !plan.Cancel() {
		t.Fatal("cancel failed")
	}
	result := plan.Execute(NewOrchestrator(DefaultRollbackPolicy()))
	if !errors.Is(result.Err, ErrPlanUnavailable) {
		t.Fatalf("execution error = %v", result.Err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected snapshot: %v", err)
	}
}

func TestReviewedPlanExecutesCapturedOrderOnce(t *testing.T) {
	var ran []string
	step := func(id string) *reviewedTestStep {
		return &reviewedTestStep{id, func() error { ran = append(ran, id); return nil }}
	}
	source := StagePlan{Prepare: []Step{step("backup")}, Apply: []Step{step("write"), step("verify")}}
	plan := ReviewPlan(source)
	preview := plan.Preview()
	preview[0].ID = "other"
	source.Apply[0] = step("different")
	result := plan.Execute(NewOrchestrator(DefaultRollbackPolicy()))
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	for i, ref := range plan.Preview() {
		if ran[i] != ref.ID {
			t.Fatalf("ran %v, reviewed %v", ran, plan.Preview())
		}
	}
	if err := plan.Execute(NewOrchestrator(DefaultRollbackPolicy())).Err; !errors.Is(err, ErrPlanUnavailable) {
		t.Fatalf("second execution error = %v", err)
	}
}

func TestReviewedPlanRejectsChangedStepBeforePrepare(t *testing.T) {
	backup := &reviewedTestStep{"backup", func() error { t.Error("started prepare"); return nil }}
	write := &reviewedTestStep{"write", func() error { t.Error("started apply"); return nil }}
	plan := ReviewPlan(StagePlan{Prepare: []Step{backup}, Apply: []Step{write}})
	write.id = "changed"
	if err := plan.Execute(NewOrchestrator(DefaultRollbackPolicy())).Err; !errors.Is(err, ErrPlanChanged) {
		t.Fatalf("execution error = %v", err)
	}
}

func TestReviewedPlanRollsBackSucceededSteps(t *testing.T) {
	var events []string
	failed := errors.New("apply failed")
	plan := ReviewPlan(StagePlan{
		Prepare: []Step{&plainStep{id: "backup", order: &events}},
		Apply: []Step{
			newRollbackStep("first", &events, nil),
			newRollbackStep("second", &events, failed),
		},
	})
	result := plan.Execute(NewOrchestrator(DefaultRollbackPolicy()))
	if !errors.Is(result.Err, failed) || !result.Rollback.Success {
		t.Fatalf("result = %+v", result)
	}
	want := []string{"run:backup", "run:first", "run:second", "rollback:first"}
	if !slices.Equal(want, events) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestReviewedPlanRejectsChangedTargetsBeforePrepare(t *testing.T) {
	for _, existing := range []bool{true, false} {
		t.Run(map[bool]string{true: "edited", false: "created"}[existing], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			if existing {
				if err := os.WriteFile(path, []byte("before"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			step := &reviewedTestStep{"snapshot", func() error {
				t.Error("started prepare despite target drift")
				return nil
			}}
			targets := []string{path}
			plan, err := ReviewPlanWithTargetGuard(StagePlan{Prepare: []Step{step}, Targets: targets})
			if err != nil {
				t.Fatal(err)
			}
			targets[0] = "changed by builder"
			plan.Targets()[0] = "changed by caller"
			if got := plan.Targets(); !slices.Equal(got, []string{path}) {
				t.Fatalf("targets = %v", got)
			}
			if err := os.WriteFile(path, []byte("unreviewed contents"), 0600); err != nil {
				t.Fatal(err)
			}
			result := plan.Execute(NewOrchestrator(DefaultRollbackPolicy()))
			if !errors.Is(result.Err, ErrPlanChanged) {
				t.Fatalf("unexpected result: %+v", result)
			}
		})
	}
}

func TestReviewedPlanChecksRegularFileContents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Keep a filesystem-supported timestamp for environments with coarse precision.
	if err := os.Chtimes(path, info.ModTime(), info.ModTime().Truncate(time.Second)); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	step := &reviewedTestStep{"snapshot", func() error {
		t.Error("prepare ran for a changed target")
		return nil
	}}
	plan, err := ReviewPlanWithTargetGuard(StagePlan{Prepare: []Step{step}, Targets: []string{path}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if result := plan.Execute(NewOrchestrator(DefaultRollbackPolicy())); !errors.Is(result.Err, ErrPlanChanged) {
		t.Fatalf("execute = %+v", result)
	}
}
