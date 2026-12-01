package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

type preparedTestStep struct {
	id  string
	run func() error
}

func (s preparedTestStep) ID() string { return s.id }
func (s preparedTestStep) Run() error { return s.run() }

func TestPrepareInstallDoesNotBuildAgainAtApproval(t *testing.T) {
	var built int
	var ran []string
	path := filepath.Join(t.TempDir(), "written")
	req := InstallRequest{
		BuildPlan: func(install.Catalog, install.Intent, install.Options) (install.Plan, error) {
			built++
			return install.Plan{StagePlan: pipeline.StagePlan{
				Targets: []string{path},
				Prepare: []pipeline.Step{preparedTestStep{"snapshot", func() error {
					ran = append(ran, "snapshot")
					return nil
				}}},
				Apply: []pipeline.Step{preparedTestStep{"write", func() error {
					ran = append(ran, "write")
					return os.WriteFile(path, []byte("approved"), 0600)
				}}},
			}}, nil
		},
	}
	cat := &installFakeCatalog{}
	operation, preview := PrepareInstall(req, cat, basicRegistry(), nil)
	if built != 1 || preview.Kind != InstallDryRun || operation == nil {
		t.Fatalf("builds=%d preview=%+v", built, preview)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview wrote a file: %v", err)
	}
	if targets := operation.Targets(); !slices.Equal(targets, []string{path}) {
		t.Fatalf("targets = %v", targets)
	}
	preview.ApplySteps[0].ID = "caller edit"
	approved := operation.Preview()
	if outcome := operation.Apply(context.Background()); outcome.Kind != InstallSucceeded || outcome.ApplySteps[0].ID != "write" {
		t.Fatalf("apply = %+v", outcome)
	}
	if built != 1 || len(approved) != 2 || !slices.Equal(ran, []string{approved[0].ID, approved[1].ID}) {
		t.Fatalf("builds=%d preview=%v ran=%v", built, approved, ran)
	}
	if result := operation.Apply(context.Background()); !errors.Is(result.ExecResult.Err, pipeline.ErrPlanUnavailable) {
		t.Fatalf("second apply = %+v", result)
	}
	if len(ran) != 2 {
		t.Fatalf("ran %v", ran)
	}
}
