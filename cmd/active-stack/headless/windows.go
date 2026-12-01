package headless

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/system"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

type windowsDetectResponse struct {
	DetectedAgents []string                    `json:"detected_agents"`
	Dependencies   windowsDependenciesResponse `json:"dependencies"`
}

// windowsDependencyEntry is one dependency's wire shape in the "windows
// detect" response. InstallCommand is a single display string pre-joined
// from system.InstallCommandsForDep — the .NET side only ever needs text to
// show, never argv it could execute.
type windowsDependencyEntry struct {
	Name           string `json:"name"`
	Required       bool   `json:"required"`
	Installed      bool   `json:"installed"`
	Version        string `json:"version,omitempty"`
	InstallHint    string `json:"install_hint"`
	InstallCommand string `json:"install_command,omitempty"`
}

type windowsDependenciesResponse struct {
	Dependencies    []windowsDependencyEntry `json:"dependencies"`
	AllPresent      bool                     `json:"all_present"`
	MissingRequired []string                 `json:"missing_required"`
	MissingOptional []string                 `json:"missing_optional"`
}

// toWindowsDependenciesResponse translates a system.DependencyReport into its
// JSON wire shape, joining each missing dependency's platform install command
// (if any) into a single display string via system.InstallCommandsForDep.
func toWindowsDependenciesResponse(report system.DependencyReport, profile system.PlatformProfile) windowsDependenciesResponse {
	entries := make([]windowsDependencyEntry, 0, len(report.Dependencies))
	for _, dep := range report.Dependencies {
		entry := windowsDependencyEntry{
			Name:        dep.Name,
			Required:    dep.Required,
			Installed:   dep.Installed,
			Version:     dep.Version,
			InstallHint: dep.InstallHint,
		}
		if !dep.Installed {
			if cmds := system.InstallCommandsForDep(dep.Name, profile); len(cmds) > 0 {
				lines := make([]string, 0, len(cmds))
				for _, cmd := range cmds {
					lines = append(lines, strings.Join(cmd, " "))
				}
				entry.InstallCommand = strings.Join(lines, "\n")
			}
		}
		entries = append(entries, entry)
	}
	return windowsDependenciesResponse{
		Dependencies:    entries,
		AllPresent:      report.AllPresent,
		MissingRequired: report.MissingRequired,
		MissingOptional: report.MissingOptional,
	}
}

type windowsOptionsResponse struct {
	Modes             []windowsModeOption      `json:"modes"`
	ForcedComponents  []windowsComponentOption `json:"forced_components"`
	CustomComponents  []windowsComponentOption `json:"custom_components"`
	TierCapable       bool                     `json:"tier_capable"`
	TierCapableAgents []string                 `json:"tier_capable_agents"`
	PermissionTiers   []windowsPermissionTier  `json:"permission_tiers"`
}

type windowsModeOption struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	LongDescription string `json:"long_description,omitempty"`
}

// windowsPermissionTier describes one permission tier for the GUI's tier
// selection screen (D3, design.md). PermissionTiers is always the same three
// entries in display order; only TierCapable / TierCapableAgents vary with
// the requested agent set.
type windowsPermissionTier struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	Default         bool   `json:"default"`
	Warning         string `json:"warning,omitempty"`
	LongDescription string `json:"long_description,omitempty"`
}

type windowsComponentOption struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	Recommended     bool   `json:"recommended,omitempty"`
	LongDescription string `json:"long_description,omitempty"`
}

type windowsInstallEvent struct {
	Type      string `json:"type"`
	Phase     string `json:"phase,omitempty"`
	StepID    string `json:"step_id,omitempty"`
	Message   string `json:"message,omitempty"`
	Details   string `json:"details,omitempty"`
	Success   bool   `json:"success,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

func RunWindowsDetect(homeDir string, reg install.Registry, w io.Writer) error {
	machine := app.DetectMachine(context.Background(), homeDir, reg, app.MachineDeps{})

	return json.NewEncoder(w).Encode(windowsDetectResponse{
		DetectedAgents: agentsToStrings(machine.Agents),
		Dependencies:   toWindowsDependenciesResponse(machine.Detection.Dependencies, machine.Detection.System.Profile),
	})
}

// detectAgents scans homeDir for agent configs and returns the detected agent
// ids as strings, WITHOUT filtering by adapter registration. Kept as an
// unexported wrapper over app.DetectAgents with the same signature so
// windows_detect_agents_test.go (package headless) keeps passing unedited
// (design.md D2).
func detectAgents(homeDir string) []string {
	return agentsToStrings(app.DetectAgents(homeDir))
}

// detectSupportedAgents is detectAgents filtered down to agents that have a
// registered adapter. Shared by RunWindowsDetect (install) and
// RunWindowsUninstallOptions (uninstall) so the two paths cannot drift. Kept
// as an unexported wrapper over app.SupportedAgents with the same signature
// so windows_detect_agents_test.go (package headless) keeps passing unedited
// (design.md D2).
//
// This mirrors tui.AvailableAgentsList and prevents "no adapter registered
// for agent X" failures in BuildPlan when the user selects an agent detected
// on the machine (e.g. an empty/leftover config dir for gemini or
// antigravity) but not yet fully implemented by the installer. Before this
// was shared, RunWindowsUninstallOptions called detectAgents directly with
// no filtering: the uninstall flow would report and let the user select an
// unsupported agent, then fail with "no adapter registered" while build the
// removal steps — after having already removed whatever the user DID intend
// to uninstall, i.e. a targeted uninstall would look like it entirely failed.
func detectSupportedAgents(homeDir string, reg install.Registry) []string {
	return agentsToStrings(app.SupportedAgents(homeDir, reg))
}

// agentsToStrings converts []model.Agent to []string, preserving order and
// nilness isn't load-bearing here: all callers only ever build an empty
// slice via make(..., 0, ...), never nil (app.DetectAgents and
// app.SupportedAgents both do the same), so the JSON wire shape keeps
// emitting [] rather than null.
func agentsToStrings(agents []model.Agent) []string {
	out := make([]string, 0, len(agents))
	for _, a := range agents {
		out = append(out, string(a))
	}
	return out
}

func RunWindowsOptions(cat install.Catalog, agents []model.Agent, lang i18n.Lang, w io.Writer) error {
	opts := app.InstallOptions(cat, agents, lang)

	resp := windowsOptionsResponse{
		Modes:             toWindowsModeOptions(opts.Modes),
		ForcedComponents:  toWindowsComponentOptions(opts.ForcedComponents),
		CustomComponents:  toWindowsComponentOptions(opts.CustomComponents),
		TierCapable:       opts.TierCapable,
		TierCapableAgents: agentsToStrings(opts.TierCapableAgents),
		PermissionTiers:   toWindowsPermissionTiers(opts.PermissionTiers),
	}

	return json.NewEncoder(w).Encode(resp)
}

// toWindowsModeOptions, toWindowsComponentOptions and toWindowsPermissionTiers
// map internal/app's localized, JSON-tag-free option types to headless's own
// wire DTOs field by field, preserving field order and nilness (design.md D6:
// the DTOs stay the single source of the JSON shape; app never grows JSON
// tags).
func toWindowsModeOptions(in []app.ModeOption) []windowsModeOption {
	out := make([]windowsModeOption, 0, len(in))
	for _, m := range in {
		out = append(out, windowsModeOption{
			ID:              string(m.ID),
			Label:           m.Label,
			Description:     m.Description,
			LongDescription: m.LongDescription,
		})
	}
	return out
}

func toWindowsComponentOptions(in []app.ComponentOption) []windowsComponentOption {
	out := make([]windowsComponentOption, 0, len(in))
	for _, c := range in {
		out = append(out, windowsComponentOption{
			ID:              c.ID,
			Label:           c.Label,
			Description:     c.Description,
			Recommended:     c.Recommended,
			LongDescription: c.LongDescription,
		})
	}
	return out
}

func toWindowsPermissionTiers(in []app.PermissionTierOption) []windowsPermissionTier {
	out := make([]windowsPermissionTier, 0, len(in))
	for _, t := range in {
		out = append(out, windowsPermissionTier{
			ID:              string(t.ID),
			Label:           t.Label,
			Description:     t.Description,
			Default:         t.Default,
			Warning:         t.Warning,
			LongDescription: t.LongDescription,
		})
	}
	return out
}

func RunWindowsInstall(params ParsedFlags, cat install.Catalog, reg install.Registry, w io.Writer) int {
	return runWindowsPipeline(params, cat, reg, w, "install_finished")
}

// runWindowsPipeline owns the JSON event-stream plumbing shared by
// "windows install" and "windows starters install" (design D3,
// windows-contract-hub-operations): the event-file tailer, `emit`,
// progress/download wiring, and the plain-output replay. It is parameterized
// by the terminal event's `type` so RunWindowsInstall passes
// "install_finished" while RunWindowsStartersInstall passes
// "starter_finished" — every other event in the stream is identical.
func runWindowsPipeline(params ParsedFlags, cat install.Catalog, reg install.Registry, w io.Writer, finishedEventType string) int {
	eventWriter := w
	var file *os.File
	if params.WindowsEventsFile != "" {
		if err := os.MkdirAll(filepath.Dir(params.WindowsEventsFile), 0o755); err == nil {
			if f, err := os.Create(params.WindowsEventsFile); err == nil {
				file = f
				eventWriter = io.MultiWriter(w, f)
			}
		}
	}
	if file != nil {
		defer file.Close()
	}

	enc := json.NewEncoder(eventWriter)
	emit := func(event windowsInstallEvent) {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339)
		_ = enc.Encode(event)
	}

	var lastStage pipeline.Stage

	lang := params.Lang

	emit(windowsInstallEvent{
		Type:    "phase_started",
		Phase:   "install",
		Message: i18n.T(lang, "windows.install.starting"),
	})

	params.ProgressEventFn = func(e pipeline.ProgressEvent) {
		if e.Stage != lastStage {
			lastStage = e.Stage
			emit(windowsInstallEvent{
				Type:    "phase_started",
				Phase:   string(e.Stage),
				Message: windowsPhaseMessage(lang, e.Stage),
			})
		}
		emit(mapProgressEvent(lang, e))
	}
	params.DownloadEventFn = func(e install.DownloadEvent) {
		emit(windowsInstallEvent{
			Type:    e.Type,
			Phase:   "apply",
			StepID:  e.StepID,
			Message: e.Message,
			Details: e.URL,
		})
	}

	var plain bytes.Buffer
	exitCode := RunHeadless(params, cat, reg, &plain)
	for _, line := range strings.Split(strings.ReplaceAll(plain.String(), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		emit(windowsInstallEvent{
			Type:    "step_output",
			Phase:   "install",
			Message: line,
			Details: line,
		})
	}

	emit(windowsInstallEvent{
		Type:    finishedEventType,
		Phase:   "install",
		Success: exitCode == 0,
		Message: installFinishedMessage(lang, exitCode),
	})

	return exitCode
}

// windowsProgressObserver adapts a pipeline.ProgressFunc to app.Observer, so
// RunWindowsUninstall's existing progressFn (which emits JSON events
// directly) can be passed to app.Uninstall without RunWindowsUninstall
// needing any other observer shape (tasks.md 7.3).
type windowsProgressObserver struct {
	fn pipeline.ProgressFunc
}

func (o *windowsProgressObserver) OnProgress(e pipeline.ProgressEvent) {
	o.fn(e)
}

func RunWindowsUninstall(params ParsedUninstallFlags, cat uninstall.Catalog, reg uninstall.Registry, w io.Writer) int {
	enc := json.NewEncoder(w)
	emit := func(event windowsInstallEvent) {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339)
		_ = enc.Encode(event)
	}

	var lastStage pipeline.Stage
	lang := params.Lang

	emit(windowsInstallEvent{
		Type:    "phase_started",
		Phase:   "uninstall",
		Message: i18n.T(lang, "windows.uninstall.starting"),
	})

	progressFn := func(e pipeline.ProgressEvent) {
		if e.Stage != lastStage {
			lastStage = e.Stage
			emit(windowsInstallEvent{
				Type:    "phase_started",
				Phase:   string(e.Stage),
				Message: windowsUninstallPhaseMessage(lang, e.Stage),
			})
		}
		emit(mapProgressEvent(lang, e))
	}

	params2 := params
	// plain is never written to: app.Uninstall's Observer emits straight to
	// emit() via progressFn, same as before this move. This buffer, and the
	// step_output loop below that reads it, are DEAD CODE kept verbatim
	// (design.md D5, windows.go:418-429 pre-move): it never produced any
	// step_output event before this move either, because nothing ever wrote
	// to plain. The defect is tracked for a change of its own in main; fixing
	// it here would change observable behavior.
	var plain bytes.Buffer
	if params2.Intent.Strategy == "" {
		params2.Intent.Strategy = uninstall.StrategyTargeted
	}

	// Mirror RunHeadlessUninstall, but with JSON-stream output instead of
	// text, now as a renderer over app.Uninstall (design.md D3, D5,
	// tasks.md 7.3). No manifest and no OverwriteEdited are wired here: the
	// Windows path never completes them, so --strategy restore still fails
	// in app.Uninstall's call to uninstall.BuildPlan, exactly as before this
	// move (internal/uninstall/plan.go:52-53).
	obs := &windowsProgressObserver{fn: progressFn}

	req := app.UninstallRequest{
		HomeDir:   params2.HomeDir,
		Intent:    params2.Intent,
		DryRun:    params2.DryRun,
		OnSuccess: params2.OnSuccess,
	}

	outcome := app.Uninstall(context.Background(), req, cat, reg, obs)

	switch outcome.Kind {
	case app.UninstallPlanFailed:
		emit(windowsInstallEvent{
			Type:    "step_failed",
			Phase:   "uninstall",
			Message: i18n.T(lang, "windows.uninstall.plan_failed"),
			Details: outcome.PlanErr.Error(),
		})
		emit(windowsInstallEvent{
			Type:    "uninstall_finished",
			Phase:   "uninstall",
			Success: false,
			Message: i18n.T(lang, "windows.uninstall.finished_fail"),
		})
		return 1

	case app.UninstallDryRun:
		for _, s := range outcome.PrepareSteps {
			emit(windowsInstallEvent{
				Type:    "step_started",
				Phase:   string(pipeline.StagePrepare),
				StepID:  s.ID,
				Message: i18n.T(lang, "windows.dryrun.planned"),
			})
			emit(windowsInstallEvent{
				Type:    "step_succeeded",
				Phase:   string(pipeline.StagePrepare),
				StepID:  s.ID,
				Message: i18n.T(lang, "windows.dryrun.listed"),
			})
		}
		for _, s := range outcome.ApplySteps {
			emit(windowsInstallEvent{
				Type:    "step_started",
				Phase:   string(pipeline.StageApply),
				StepID:  s.ID,
				Message: i18n.T(lang, "windows.dryrun.planned"),
			})
			emit(windowsInstallEvent{
				Type:    "step_succeeded",
				Phase:   string(pipeline.StageApply),
				StepID:  s.ID,
				Message: i18n.T(lang, "windows.dryrun.listed"),
			})
		}
		emit(windowsInstallEvent{
			Type:    "uninstall_finished",
			Phase:   "uninstall",
			Success: true,
			Message: i18n.T(lang, "windows.uninstall.finished_ok"),
		})
		return 0

	case app.UninstallExecutionFailed:
		for _, line := range strings.Split(strings.ReplaceAll(plain.String(), "\r\n", "\n"), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			emit(windowsInstallEvent{
				Type:    "step_output",
				Phase:   "uninstall",
				Message: line,
				Details: line,
			})
		}
		emit(windowsInstallEvent{
			Type:    "uninstall_finished",
			Phase:   "uninstall",
			Success: false,
			Message: i18n.T(lang, "windows.uninstall.finished_fail"),
			Details: outcome.ExecResult.Err.Error(),
		})
		return 1

	case app.UninstallOnSuccessFailed:
		emit(windowsInstallEvent{Type: "uninstall_finished", Phase: "uninstall", Success: false, Message: i18n.T(lang, "windows.uninstall.finished_fail"), Details: outcome.OnSuccessErr.Error()})
		return 1

	default: // app.UninstallSucceeded
		emit(windowsInstallEvent{
			Type:    "uninstall_finished",
			Phase:   "uninstall",
			Success: true,
			Message: i18n.T(lang, "windows.uninstall.finished_ok"),
		})
		return 0
	}
}

func mapProgressEvent(lang i18n.Lang, e pipeline.ProgressEvent) windowsInstallEvent {
	event := windowsInstallEvent{
		Phase:  string(e.Stage),
		StepID: e.StepID,
	}
	switch e.Status {
	case pipeline.StepStatusRunning:
		event.Type = "step_started"
		event.Message = i18n.T(lang, "windows.step.started")
	case pipeline.StepStatusSucceeded:
		event.Type = "step_succeeded"
		event.Message = i18n.T(lang, "windows.step.succeeded")
	case pipeline.StepStatusFailed:
		event.Type = "step_failed"
		event.Message = i18n.T(lang, "windows.step.failed")
	case pipeline.StepStatusRolledBack:
		event.Type = "rollback_finished"
		event.Message = i18n.T(lang, "windows.step.rolled_back")
	case pipeline.StepStatusDegraded:
		event.Type = "step_degraded"
		event.Message = i18n.T(lang, "windows.step.degraded")
	default:
		event.Type = "step_output"
		event.Message = string(e.Status)
	}
	if e.Err != nil {
		event.Details = e.Err.Error()
	}
	return event
}

func windowsPhaseMessage(lang i18n.Lang, stage pipeline.Stage) string {
	switch stage {
	case pipeline.StagePrepare:
		return i18n.T(lang, "windows.phase.prepare")
	case pipeline.StageApply:
		return i18n.T(lang, "windows.phase.apply")
	case pipeline.StageRollback:
		return i18n.T(lang, "windows.phase.rollback")
	default:
		return i18n.T(lang, "windows.phase.default")
	}
}

func windowsUninstallPhaseMessage(lang i18n.Lang, stage pipeline.Stage) string {
	switch stage {
	case pipeline.StagePrepare:
		return i18n.T(lang, "windows.uninstall.phase.prepare")
	case pipeline.StageApply:
		return i18n.T(lang, "windows.uninstall.phase.apply")
	case pipeline.StageRollback:
		return i18n.T(lang, "windows.uninstall.phase.rollback")
	default:
		return i18n.T(lang, "windows.uninstall.phase.default")
	}
}

func installFinishedMessage(lang i18n.Lang, exitCode int) string {
	if exitCode == 0 {
		return i18n.T(lang, "windows.install.finished_ok")
	}
	return i18n.T(lang, "windows.install.finished_fail")
}
