package headless

import (
	"context"
	"fmt"
	"io"

	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/system"
	"github.com/Group-Active-IA/active-stack/internal/verify"
)

// headlessObserver renders app.Install's progress events as terminal text,
// in the exact order and with the exact glyphs RunHeadless always printed
// (design.md D4): forward to params.ProgressEventFn first, then write the
// glyph line, then (for a degraded step) accumulate it into *degraded for
// the end-of-run summary printed by the wrapped OnSuccess below.
type headlessObserver struct {
	w        io.Writer
	params   *ParsedFlags
	degraded *[]pipeline.ProgressEvent
}

func (o *headlessObserver) OnProgress(e pipeline.ProgressEvent) {
	if o.params.ProgressEventFn != nil {
		o.params.ProgressEventFn(e)
	}
	switch e.Status {
	case pipeline.StepStatusRunning:
		fmt.Fprintf(o.w, "  → %s running...\n", e.StepID)
	case pipeline.StepStatusSucceeded:
		fmt.Fprintf(o.w, "  ✓ %s\n", e.StepID)
	case pipeline.StepStatusFailed:
		fmt.Fprintf(o.w, "  ✗ %s: %v\n", e.StepID, e.Err)
	case pipeline.StepStatusDegraded:
		// C-32: distinct glyph for degraded (best-effort) steps.
		fmt.Fprintf(o.w, "  ⚠ %s (degraded, best-effort): %v\n", e.StepID, e.Err)
		*o.degraded = append(*o.degraded, e)
	case pipeline.StepStatusRolledBack:
		fmt.Fprintf(o.w, "  ↩ %s (rolled back)\n", e.StepID)
	}
}

// headlessDownloadObserver additionally implements app.DownloadObserver, so
// app.Install wires install.Options.OnDownload to forward to
// params.DownloadEventFn. RunHeadless only builds this type when
// params.DownloadEventFn != nil (design.md D3 "Descargas"); otherwise it
// uses the plain headlessObserver above, so opts.OnDownload stays nil, as
// today.
type headlessDownloadObserver struct {
	headlessObserver
}

func (o *headlessDownloadObserver) OnDownload(e install.DownloadEvent) {
	o.params.DownloadEventFn(e)
}

// RunHeadless executes the headless install flow and returns the process exit code:
//   - 0  on success (all hard checks pass).
//   - 1  on pipeline failure, verify failure, or rollback.
//
// It writes progress and verify output to w (typically os.Stdout).
//
// RunHeadless is a text renderer over app.Install (design.md D3, D4):
// building InstallRequest, choosing the observer shape, calling app.Install,
// and rendering its InstallOutcome. No install/pipeline/gate logic lives
// here anymore.
//
// When params.DryRun is true, RunHeadless prints the plan steps and returns 0
// without executing anything (no side-effects).
//
// When params.VerifyHookFn is non-nil it is used as the verify hook directly
// (test injection point). Otherwise the hook stays nil, matching the "no
// hook" TUI path for the test cases that don't supply harnesses with verify
// checks.
func RunHeadless(params ParsedFlags, cat install.Catalog, reg install.Registry, w io.Writer) int {
	var degradedEvents []pipeline.ProgressEvent

	base := headlessObserver{w: w, params: &params, degraded: &degradedEvents}
	var obs app.Observer = &base
	if params.DownloadEventFn != nil {
		obs = &headlessDownloadObserver{headlessObserver: base}
	}

	// onSuccess wraps params.OnSuccess so the verify report and the degraded
	// summary print BEFORE the original OnSuccess runs, exactly as
	// RunHeadless always did (design.md D4, "Orden de OnSuccess"). It is
	// always non-nil so app.Install always reaches this point after a
	// successful Execute, printing the report/summary even when
	// params.OnSuccess itself is nil.
	onSuccess := func(intent install.Intent) error {
		// Particularidad conservada, no corregida (design.md D4): el reporte
		// de verify siempre dice "todo pasó"; las verificaciones reales
		// corren como paso del plan.
		report := verify.BuildReport(nil)
		fmt.Fprint(w, verify.RenderReport(report))

		if len(degradedEvents) > 0 {
			fmt.Fprintln(w, "\nDegraded (best-effort) harnesses:")
			for _, ev := range degradedEvents {
				reason := ""
				if ev.Err != nil {
					reason = ev.Err.Error()
				}
				fmt.Fprintf(w, "  ⚠ %s: %s\n", ev.StepID, reason)
			}
		}

		if params.OnSuccess != nil {
			return params.OnSuccess(intent)
		}
		return nil
	}

	req := app.InstallRequest{
		HomeDir:       params.HomeDir,
		Target:        params.Target,
		ProjectRoot:   params.ProjectRoot,
		Starter:       params.Starter,
		Intent:        params.Intent,
		DryRun:        params.DryRun,
		NoSelfInstall: params.NoSelfInstall,
		BinaryPath:    params.BinaryPath,
		Lang:          params.Lang,
		BuildPlan:     params.BuildPlanFn,
		VerifyHook:    params.VerifyHookFn,
		DetectDeps:    detectDepsForFn,
		OnSuccess:     onSuccess,
	}

	outcome := app.Install(context.Background(), req, cat, reg, obs)

	switch outcome.Kind {
	case app.InstallPlanFailed:
		fmt.Fprintf(w, "error: build plan: %v\n", outcome.PlanErr)
		return 1

	case app.InstallDryRun:
		fmt.Fprintln(w, "Dry-run: plan steps (not executed):")
		for _, s := range outcome.PrepareSteps {
			fmt.Fprintf(w, "  [prepare] %s\n", s.ID)
		}
		for _, s := range outcome.ApplySteps {
			fmt.Fprintf(w, "  [apply]   %s\n", s.ID)
		}
		return 0

	case app.InstallGuardAborted:
		fmt.Fprint(w, system.RenderDependencyReport(outcome.GuardReport))
		fmt.Fprintln(w)
		for _, dep := range outcome.GuardReport.Dependencies {
			if dep.Required && !dep.Installed && dep.InstallHint != "" {
				fmt.Fprintf(w, "  install hint for %s: %s\n", dep.Name, dep.InstallHint)
			}
		}
		fmt.Fprintln(w, "\nInstallation aborted: install the missing dependencies above and retry.")
		return 1

	case app.InstallExecutionFailed:
		fmt.Fprintf(w, "\nInstallation failed: %v\n", outcome.ExecResult.Err)
		if outcome.ExecResult.Rollback.Stage == pipeline.StageRollback {
			if outcome.ExecResult.Rollback.Success {
				fmt.Fprintln(w, "Rollback: succeeded")
			} else {
				fmt.Fprintf(w, "Rollback: failed (%v)\n", outcome.ExecResult.Rollback.Err)
			}
		}
		return 1

	case app.InstallOnSuccessFailed:
		fmt.Fprintf(w, "error: save installation selection: %v\n", outcome.OnSuccessErr)
		return 1

	default: // app.InstallSucceeded
		return 0
	}
}
