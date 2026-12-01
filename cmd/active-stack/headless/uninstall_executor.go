package headless

import (
	"context"
	"fmt"
	"io"

	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// headlessUninstallObserver renders app.Uninstall's progress events as
// terminal text, in the exact order and with the exact glyphs
// RunHeadlessUninstall always printed (design.md D4, mirrors headlessObserver
// in executor.go).
type headlessUninstallObserver struct {
	w io.Writer
}

func (o *headlessUninstallObserver) OnProgress(e pipeline.ProgressEvent) {
	switch e.Status {
	case pipeline.StepStatusRunning:
		fmt.Fprintf(o.w, "  → %s running...\n", e.StepID)
	case pipeline.StepStatusSucceeded:
		fmt.Fprintf(o.w, "  ✓ %s\n", e.StepID)
	case pipeline.StepStatusFailed:
		fmt.Fprintf(o.w, "  ✗ %s: %v\n", e.StepID, e.Err)
	case pipeline.StepStatusDegraded:
		fmt.Fprintf(o.w, "  ⚠ %s: %v\n", e.StepID, e.Err)
	case pipeline.StepStatusRolledBack:
		fmt.Fprintf(o.w, "  ↩ %s (rolled back)\n", e.StepID)
	}
}

// RunHeadlessUninstall executes the headless uninstall flow and returns the
// process exit code:
//   - 0 on success (all steps complete).
//   - 1 on pipeline failure, BuildPlan error, or rollback.
//
// It writes progress and error output to w (typically os.Stderr).
//
// RunHeadlessUninstall is a text renderer over app.Uninstall (design.md D3,
// D4, D5, tasks.md 7.2): it reads the restore manifest from disk exactly as
// before (same "error: read manifest: ..." message on failure), builds an
// UninstallRequest, calls app.Uninstall, and renders its UninstallOutcome.
// No uninstall/pipeline logic lives here anymore.
//
// This is a slimmer sibling of RunHeadless (D2): it carries no dependency gate,
// no verify hook, and no injectable BuildPlanFn — the uninstall engine needs none
// of these.
//
// When params.DryRun is true, RunHeadlessUninstall prints the plan steps and
// returns 0 without executing anything (no side-effects).
//
// The function is EXPORTED so the future tui-menu-hub change can reuse the exact
// execution path from its ScreenUninstall screen.
func RunHeadlessUninstall(params ParsedUninstallFlags, cat uninstall.Catalog, reg uninstall.Registry, w io.Writer) int {
	obs := &headlessUninstallObserver{w: w}

	req := app.UninstallRequest{
		HomeDir:         params.HomeDir,
		Intent:          params.Intent,
		DryRun:          params.DryRun,
		OverwriteEdited: params.OverwriteEdited,
		Lang:            params.Lang,
		OnSuccess:       params.OnSuccess,
	}

	// Wire RestoreManifest when strategy is restore (D6/D5).
	// The executor reads the manifest from RestoreManifestPath so that
	// RunHeadlessUninstall is self-contained and reusable by the TUI hub.
	// The dispatch layer validates that the path is non-empty before calling us
	// (task 3.2), but we defensively skip the read when the path is empty
	// (BuildPlan will error on nil RestoreManifest, which is the correct behavior).
	if params.Intent.Strategy == uninstall.StrategyRestore && params.RestoreManifestPath != "" {
		m, err := backup.ReadManifest(params.RestoreManifestPath)
		if err != nil {
			fmt.Fprintf(w, "error: read manifest: %v\n", err)
			return 1
		}
		req.RestoreManifest = &m
	}

	outcome := app.Uninstall(context.Background(), req, cat, reg, obs)

	switch outcome.Kind {
	case app.UninstallPlanFailed:
		fmt.Fprintf(w, "error: build plan: %v\n", outcome.PlanErr)
		return 1

	case app.UninstallDryRun:
		fmt.Fprintln(w, "Dry-run: plan steps (not executed):")
		for _, s := range outcome.PrepareSteps {
			fmt.Fprintf(w, "  [prepare] %s\n", s.ID)
		}
		for _, s := range outcome.ApplySteps {
			fmt.Fprintf(w, "  [apply]   %s\n", s.ID)
		}
		return 0

	case app.UninstallExecutionFailed:
		fmt.Fprintf(w, "\nUninstall failed: %v\n", outcome.ExecResult.Err)
		if outcome.ExecResult.Rollback.Stage == pipeline.StageRollback {
			if outcome.ExecResult.Rollback.Success {
				fmt.Fprintln(w, "Rollback: succeeded")
			} else {
				fmt.Fprintf(w, "Rollback: failed (%v)\n", outcome.ExecResult.Rollback.Err)
			}
		}
		return 1

	case app.UninstallOnSuccessFailed:
		fmt.Fprintf(w, "error: update installation state: %v\n", outcome.OnSuccessErr)
		return 1

	default: // app.UninstallSucceeded
		return 0
	}
}
