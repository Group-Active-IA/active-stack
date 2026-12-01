package app

import (
	"context"
	"maps"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// UninstallRequest carries the data Uninstall needs to build and run an
// uninstall plan, moved out of headless.ParsedUninstallFlags (design.md D2,
// D3, D5): only the operation's own data, no transport fields (Yes,
// RestoreManifestPath as a raw path). RestoreManifest and OverwriteEdited
// are optional: the terminal path (RunHeadlessUninstall) completes them
// after reading the manifest from disk; the Windows path (RunWindowsUninstall)
// never completes them, matching today's behavior where
// `windows uninstall --strategy restore` always fails in BuildPlan
// (design.md D5, internal/uninstall/plan.go:52-53).
type UninstallRequest struct {
	HomeDir string
	Intent  uninstall.Intent
	DryRun  bool

	// RestoreManifest, when non-nil, is wired into uninstall.Options so
	// StrategyRestore can build its plan. Left nil on the Windows path.
	RestoreManifest *backup.Manifest

	// OverwriteEdited confirms restoring managed files that were edited
	// after the Claude migration. Left false on the Windows path.
	OverwriteEdited bool

	// Lang is unused by Uninstall's own logic today (the engine's own
	// strings are language-agnostic at this layer); kept for symmetry with
	// InstallRequest and for a future localized Outcome field.
	Lang i18n.Lang

	// BuildPlan, when nil, defaults to uninstall.BuildPlan. Symmetric with
	// InstallRequest.BuildPlan (design.md D3): lets a caller (or a test) spy
	// on or replace the uninstall.Options a BuildPlan call receives, without
	// touching uninstall.BuildPlan itself.
	BuildPlan func(cat uninstall.Catalog, intent uninstall.Intent, opts uninstall.Options) (uninstall.Plan, error)

	// OnSuccess is called once, only after a successful Execute, with the
	// request's Intent. A non-nil error here yields UninstallOnSuccessFailed.
	OnSuccess func(uninstall.Intent) error
}

// UninstallOutcomeKind classifies how an Uninstall call ended (design.md D3,
// mirrors InstallOutcomeKind).
type UninstallOutcomeKind int

const (
	// UninstallSucceeded: the plan executed and OnSuccess (if any) returned nil.
	UninstallSucceeded UninstallOutcomeKind = iota
	// UninstallDryRun: DryRun was true; the plan was built but nothing ran.
	UninstallDryRun
	// UninstallPlanFailed: BuildPlan returned an error.
	UninstallPlanFailed
	// UninstallExecutionFailed: the orchestrator's Execute returned a
	// non-nil error (ExecResult carries rollback details, successful or not).
	UninstallExecutionFailed
	// UninstallOnSuccessFailed: Execute succeeded but OnSuccess returned an
	// error (OnSuccessErr carries it).
	UninstallOnSuccessFailed
)

// UninstallOutcome is the result of Uninstall. It carries no text: the
// transport renders it (design.md D3, D4).
type UninstallOutcome struct {
	Kind UninstallOutcomeKind

	// PlanErr is set when Kind == UninstallPlanFailed.
	PlanErr error

	// PrepareSteps and ApplySteps list the planned steps, in order, for
	// UninstallDryRun and for every Kind reached after a successful BuildPlan.
	PrepareSteps []StepRef
	ApplySteps   []StepRef

	// ExecResult is set for UninstallExecutionFailed, UninstallOnSuccessFailed
	// and UninstallSucceeded (the three Kinds reached after Execute ran).
	ExecResult pipeline.ExecutionResult

	// OnSuccessErr is set when Kind == UninstallOnSuccessFailed.
	OnSuccessErr error
}

// Uninstall builds the uninstall plan for in.Intent and executes it via the
// pipeline orchestrator with rollback, calling in.OnSuccess only after a
// successful Execute. It never writes to any writer and never reads flags
// or env — all input arrives in UninstallRequest, cat and reg; all output is
// the returned UninstallOutcome (design.md D3, D4, D5). Moved from
// cmd/active-stack/headless/uninstall_executor.go's RunHeadlessUninstall
// (tasks.md 7.1).
//
// obs receives every pipeline.ProgressEvent emitted during Execute, in the
// same order RunHeadlessUninstall's progressFn did.
func Uninstall(ctx context.Context, in UninstallRequest, cat uninstall.Catalog, reg uninstall.Registry, obs Observer) UninstallOutcome {
	prepared, preview := prepareUninstall(in, cat, reg, obs, false)
	if prepared == nil || in.DryRun {
		return preview
	}
	return prepared.Apply(ctx)
}

// PrepareUninstall builds an executable operation and its dry-run outcome.
// Discard or cancel the prepared operation to leave the filesystem unchanged.
func PrepareUninstall(in UninstallRequest, cat uninstall.Catalog, reg uninstall.Registry, obs Observer) (*PreparedOperation[UninstallOutcome], UninstallOutcome) {
	in.Intent.Agents = slices.Clone(in.Intent.Agents)
	in.Intent.Custom = slices.Clone(in.Intent.Custom)
	if in.RestoreManifest != nil {
		manifest := *in.RestoreManifest
		manifest.Entries = slices.Clone(manifest.Entries)
		manifest.RestoreGuards = maps.Clone(manifest.RestoreGuards)
		in.RestoreManifest = &manifest
	}
	return prepareUninstall(in, cat, reg, obs, true)
}

func prepareUninstall(in UninstallRequest, cat uninstall.Catalog, reg uninstall.Registry, obs Observer, guardTargets bool) (*PreparedOperation[UninstallOutcome], UninstallOutcome) {
	progressFn := func(e pipeline.ProgressEvent) {
		if obs != nil {
			obs.OnProgress(e)
		}
	}

	opts := uninstall.Options{
		HomeDir:         in.HomeDir,
		Registry:        reg,
		OnProgress:      progressFn,
		OverwriteEdited: in.OverwriteEdited,
		RestoreManifest: in.RestoreManifest,
	}

	buildPlanFn := in.BuildPlan
	if buildPlanFn == nil {
		buildPlanFn = uninstall.BuildPlan
	}
	plan, err := buildPlanFn(cat, in.Intent, opts)
	if err != nil {
		return nil, UninstallOutcome{Kind: UninstallPlanFailed, PlanErr: err}
	}

	prepareSteps := stepRefs(string(pipeline.StagePrepare), plan.Prepare)
	applySteps := stepRefs(string(pipeline.StageApply), plan.Apply)

	reviewed, err := reviewOperation(plan.StagePlan, guardTargets)
	if err != nil {
		return nil, UninstallOutcome{Kind: UninstallPlanFailed, PlanErr: err}
	}
	preview := UninstallOutcome{
		Kind:         UninstallDryRun,
		PrepareSteps: slices.Clone(prepareSteps),
		ApplySteps:   slices.Clone(applySteps),
	}
	apply := func(ctx context.Context) UninstallOutcome {
		orch := pipeline.NewOrchestrator(
			pipeline.DefaultRollbackPolicy(),
			pipeline.WithProgressFunc(progressFn),
		)
		result := reviewed.Execute(orch)

		if result.Err != nil {
			return UninstallOutcome{
				Kind:         UninstallExecutionFailed,
				ExecResult:   result,
				PrepareSteps: prepareSteps,
				ApplySteps:   applySteps,
			}
		}

		if in.OnSuccess != nil {
			if err := in.OnSuccess(in.Intent); err != nil {
				return UninstallOutcome{
					Kind:         UninstallOnSuccessFailed,
					OnSuccessErr: err,
					ExecResult:   result,
					PrepareSteps: prepareSteps,
					ApplySteps:   applySteps,
				}
			}
		}

		return UninstallOutcome{
			Kind:         UninstallSucceeded,
			ExecResult:   result,
			PrepareSteps: prepareSteps,
			ApplySteps:   applySteps,
		}
	}
	unavailable := func() UninstallOutcome {
		return UninstallOutcome{
			Kind:       UninstallExecutionFailed,
			ExecResult: pipeline.ExecutionResult{Err: pipeline.ErrPlanUnavailable},
		}
	}
	return &PreparedOperation[UninstallOutcome]{plan: reviewed, apply: apply, unavailable: unavailable}, preview
}
