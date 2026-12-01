package app

import (
	"context"
	"maps"
	"runtime"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/system"
)

// InstallRequest carries the data Install needs to build and run an install
// plan, moved out of headless.ParsedFlags (design.md D2, D3): only the
// operation's own data, no transport fields (TUI, Yes, WindowsEventsFile,
// ProgressEventFn, DownloadEventFn — those live in the Observer/
// DownloadObserver passed separately).
type InstallRequest struct {
	HomeDir       string
	Target        model.InstallTarget
	ProjectRoot   string
	Starter       *model.Starter
	Intent        install.Intent
	DryRun        bool
	NoSelfInstall bool
	BinaryPath    string
	Lang          i18n.Lang
	// BuildPlan, when nil, defaults to install.BuildPlan. headless injects its
	// own BuildPlanFn (wired with install.WithEmbeddedSkillsFS) through this
	// field (design.md D3).
	BuildPlan func(cat install.Catalog, intent install.Intent, opts install.Options) (install.Plan, error)
	// VerifyHook, when non-nil, overrides the default (nil) verify hook.
	VerifyHook func() error
	// DetectDeps is the dependency-gate detector; nil defaults to
	// system.DetectDepsFor. The seam travels per-request, not as a package
	// variable (design.md D7): headless.SetDetectDepsForFn keeps its own
	// package variable and injects it here on every call.
	DetectDeps func(ctx context.Context, deps []system.Dependency) system.DependencyReport
	// OnSuccess is called once, only after a successful Execute, with the
	// request's Intent. A non-nil error here yields InstallOnSuccessFailed.
	OnSuccess func(install.Intent) error
}

// InstallOutcomeKind classifies how an Install call ended (design.md D3).
// Install never prints text; the Kind and the other Outcome fields carry
// everything a transport (headless, GUI) needs to render it.
type InstallOutcomeKind int

const (
	// InstallSucceeded: the plan executed and OnSuccess (if any) returned nil.
	InstallSucceeded InstallOutcomeKind = iota
	// InstallDryRun: DryRun was true; the plan was built but nothing ran.
	InstallDryRun
	// InstallPlanFailed: BuildPlan returned an error.
	InstallPlanFailed
	// InstallGuardAborted: the pre-flight dependency gate found a missing
	// required dependency; nothing was executed.
	InstallGuardAborted
	// InstallExecutionFailed: the orchestrator's Execute returned a non-nil
	// error (ExecResult.Err carries it, with rollback details).
	InstallExecutionFailed
	// InstallOnSuccessFailed: Execute succeeded but OnSuccess returned an
	// error (OnSuccessErr carries it).
	InstallOnSuccessFailed
)

// InstallOutcome is the result of Install. It carries no text: the
// transport renders it (design.md D3, D4).
type InstallOutcome struct {
	Kind InstallOutcomeKind

	// PlanErr is set when Kind == InstallPlanFailed.
	PlanErr error

	// PrepareSteps and ApplySteps list the planned steps, in order, for
	// InstallDryRun and for every Kind reached after a successful BuildPlan.
	PrepareSteps []StepRef
	ApplySteps   []StepRef

	// GuardReport is set when Kind == InstallGuardAborted.
	GuardReport system.DependencyReport

	// ExecResult is set for InstallExecutionFailed, InstallOnSuccessFailed and
	// InstallSucceeded (the three Kinds reached after Execute ran).
	ExecResult pipeline.ExecutionResult

	// Degraded lists the StepStatusDegraded progress events observed during
	// Execute, in emission order (design.md D3).
	Degraded []pipeline.ProgressEvent

	// OnSuccessErr is set when Kind == InstallOnSuccessFailed.
	OnSuccessErr error
}

// stepRefs converts a plan's ordered steps into StepRefs, carrying no text.
func stepRefs(stage string, steps []pipeline.Step) []StepRef {
	if len(steps) == 0 {
		return nil
	}
	out := make([]StepRef, 0, len(steps))
	for _, s := range steps {
		out = append(out, StepRef{Stage: stage, ID: s.ID()})
	}
	return out
}

// Install builds the install plan for in.Intent, runs the pre-flight
// dependency gate, executes it via the pipeline orchestrator with rollback,
// and calls in.OnSuccess only after a successful Execute. It never writes to
// any writer and never reads flags/env — all input arrives in InstallRequest,
// cat and reg; all output is the returned InstallOutcome (design.md D3, D4,
// D6, D7). Moved from cmd/active-stack/headless/executor.go's RunHeadless
// (tasks.md 6.1).
//
// obs receives every pipeline.ProgressEvent emitted during Execute, in the
// same order RunHeadless's progressFn did. Install assigns the engine's
// download callback (install.Options.OnDownload) ONLY when obs also
// implements DownloadObserver — a plain Observer never receives a non-nil
// download callback, matching the terminal path where DownloadEventFn == nil
// today (design.md D3 "Descargas").
func Install(ctx context.Context, in InstallRequest, cat install.Catalog, reg install.Registry, obs Observer) InstallOutcome {
	prepared, preview := prepareInstall(in, cat, reg, obs, false)
	if prepared == nil || in.DryRun {
		return preview
	}
	return prepared.Apply(ctx)
}

// PrepareInstall builds an executable operation and its dry-run outcome.
// Discard or cancel the prepared operation to leave the filesystem unchanged.
func PrepareInstall(in InstallRequest, cat install.Catalog, reg install.Registry, obs Observer) (*PreparedOperation[InstallOutcome], InstallOutcome) {
	in.Intent.Agents = slices.Clone(in.Intent.Agents)
	in.Intent.Custom = slices.Clone(in.Intent.Custom)
	if in.Starter != nil {
		starter := *in.Starter
		starter.Harnesses = slices.Clone(starter.Harnesses)
		starter.Includes = slices.Clone(starter.Includes)
		starter.MCPs = slices.Clone(starter.MCPs)
		for i := range starter.MCPs {
			starter.MCPs[i].Args = slices.Clone(starter.MCPs[i].Args)
			starter.MCPs[i].Env = maps.Clone(starter.MCPs[i].Env)
		}
		in.Starter = &starter
	}
	return prepareInstall(in, cat, reg, obs, true)
}

func prepareInstall(in InstallRequest, cat install.Catalog, reg install.Registry, obs Observer, guardTargets bool) (*PreparedOperation[InstallOutcome], InstallOutcome) {
	var degraded []pipeline.ProgressEvent
	progressFn := func(e pipeline.ProgressEvent) {
		if obs != nil {
			obs.OnProgress(e)
		}
		if e.Status == pipeline.StepStatusDegraded {
			degraded = append(degraded, e)
		}
	}

	opts := install.Options{
		HomeDir:               in.HomeDir,
		Target:                in.Target,
		ProjectRoot:           in.ProjectRoot,
		Registry:              reg,
		Profile:               system.PlatformProfile{OS: runtime.GOOS},
		NoSelfInstall:         in.NoSelfInstall,
		SelfInstallBinaryPath: in.BinaryPath,
		OnProgress:            progressFn,
		Lang:                  in.Lang,
		Starter:               in.Starter,
	}
	if do, ok := obs.(DownloadObserver); ok {
		opts.OnDownload = do.OnDownload
	}
	if in.VerifyHook != nil {
		opts.VerifyHook = in.VerifyHook
	}

	buildPlanFn := in.BuildPlan
	if buildPlanFn == nil {
		buildPlanFn = install.BuildPlan
	}
	plan, err := buildPlanFn(cat, in.Intent, opts)
	if err != nil {
		return nil, InstallOutcome{Kind: InstallPlanFailed, PlanErr: err}
	}

	prepareSteps := stepRefs(string(pipeline.StagePrepare), plan.Prepare)
	applySteps := stepRefs(string(pipeline.StageApply), plan.Apply)

	reviewed, err := reviewOperation(plan.StagePlan, guardTargets)
	if err != nil {
		return nil, InstallOutcome{Kind: InstallPlanFailed, PlanErr: err}
	}
	preview := InstallOutcome{
		Kind:         InstallDryRun,
		PrepareSteps: slices.Clone(prepareSteps),
		ApplySteps:   slices.Clone(applySteps),
	}
	apply := func(ctx context.Context) InstallOutcome {
		detectDeps := in.DetectDeps
		if detectDeps == nil {
			detectDeps = system.DetectDepsFor
		}

		reqDeps := system.RequiredDependencies(selectHarnessesForGate(cat, in.Intent), opts.Profile)
		if len(reqDeps) > 0 {
			report := detectDeps(ctx, reqDeps)
			if len(report.MissingRequired) > 0 {
				return InstallOutcome{
					Kind:         InstallGuardAborted,
					GuardReport:  report,
					PrepareSteps: prepareSteps,
					ApplySteps:   applySteps,
				}
			}
		}

		orch := pipeline.NewOrchestrator(
			pipeline.DefaultRollbackPolicy(),
			pipeline.WithProgressFunc(progressFn),
		)
		result := reviewed.Execute(orch)

		if result.Err != nil {
			return InstallOutcome{
				Kind:         InstallExecutionFailed,
				ExecResult:   result,
				Degraded:     slices.Clone(degraded),
				PrepareSteps: prepareSteps,
				ApplySteps:   applySteps,
			}
		}

		if in.OnSuccess != nil {
			if err := in.OnSuccess(in.Intent); err != nil {
				return InstallOutcome{
					Kind:         InstallOnSuccessFailed,
					OnSuccessErr: err,
					ExecResult:   result,
					Degraded:     slices.Clone(degraded),
					PrepareSteps: prepareSteps,
					ApplySteps:   applySteps,
				}
			}
		}

		return InstallOutcome{
			Kind:         InstallSucceeded,
			ExecResult:   result,
			Degraded:     slices.Clone(degraded),
			PrepareSteps: prepareSteps,
			ApplySteps:   applySteps,
		}
	}
	unavailable := func() InstallOutcome {
		return InstallOutcome{
			Kind:       InstallExecutionFailed,
			ExecResult: pipeline.ExecutionResult{Err: pipeline.ErrPlanUnavailable},
		}
	}
	return &PreparedOperation[InstallOutcome]{plan: reviewed, apply: apply, unavailable: unavailable}, preview
}

// selectHarnessesForGate derives the harness set the dependency gate should
// validate. Moved verbatim from headless.selectHarnessesForGate
// (executor.go:187-201; tasks.md 6.1).
func selectHarnessesForGate(cat install.Catalog, intent install.Intent) []model.Harness {
	switch intent.Mode {
	case model.ModeCustom:
		var out []model.Harness
		for _, id := range intent.Custom {
			if h, ok := cat.ByID(id); ok {
				out = append(out, h)
			}
		}
		return filterByAgents(out, intent.Agents)
	default:
		candidates := cat.ForMode(intent.Mode)
		return filterByAgents(candidates, intent.Agents)
	}
}

// filterByAgents returns harnesses that support at least one of the given
// agents. If agents is empty, all harnesses are returned. Moved verbatim
// from headless.filterByAgents (executor.go:205-219; tasks.md 6.1).
func filterByAgents(harnesses []model.Harness, agents []model.Agent) []model.Harness {
	if len(agents) == 0 {
		return harnesses
	}
	var out []model.Harness
	for _, h := range harnesses {
		for _, a := range agents {
			if h.SupportsAgent(a) {
				out = append(out, h)
				break
			}
		}
	}
	return out
}
