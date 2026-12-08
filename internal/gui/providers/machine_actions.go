package providers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/assets"
	"github.com/Group-Active-IA/active-stack/internal/agents"
	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
	"github.com/Group-Active-IA/active-stack/internal/update"
	"github.com/Group-Active-IA/active-stack/internal/verify"
)

const machineActionsRoute = "/api/v1/machine/operations"
const operationIDBytes = 24

type actionRequest struct {
	Action   string               `json:"action"`
	Agent    model.Agent          `json:"agent"`
	Mode     model.InstallMode    `json:"mode"`
	Custom   []string             `json:"custom"`
	Tier     model.PermissionTier `json:"tier"`
	BackupID string               `json:"backupId"`
	Name     string               `json:"name"`
}

type actionPlan struct {
	ID             string                 `json:"id"`
	Steps          []pipeline.PlannedStep `json:"steps"`
	Targets        []string               `json:"targets"`
	ExpiresAt      time.Time              `json:"expiresAt"`
	Agent          model.Agent            `json:"agent,omitempty"`
	Mode           model.InstallMode      `json:"mode,omitempty"`
	Custom         []string               `json:"custom,omitempty"`
	Tier           model.PermissionTier   `json:"tier,omitempty"`
	BackupID       string                 `json:"backupId,omitempty"`
	PreviousName   string                 `json:"previousName,omitempty"`
	Name           string                 `json:"name,omitempty"`
	RestoreTargets []restoreTarget        `json:"restoreTargets,omitempty"`
}

type actionResult struct {
	Status     string `json:"status"`
	Rollback   string `json:"rollback,omitempty"`
	BackupID   string `json:"backupId,omitempty"`
	RecoveryID string `json:"recoveryId,omitempty"`
}

type restoreTarget struct {
	Path   string `json:"path"`
	Action string `json:"action"`
}

type completedAction struct {
	id     string
	result actionResult
}

type pendingAction struct {
	plan   actionPlan
	apply  func(context.Context) actionResult
	cancel func() bool
}

func (p pendingAction) discard() {
	if p.cancel != nil {
		p.cancel()
	}
}

type machineActions struct {
	mu        sync.Mutex
	home      string
	cat       *catalog.Catalog
	agents    *agents.Registry
	pending   *pendingAction
	runningID string
	completed []completedAction
	// buildInstall permits tests to prepare a rollback-capable fixture.
	buildInstall func(install.Catalog, install.Intent, install.Options) (install.Plan, error)
}

type guiInstallRegistry struct{ *agents.Registry }

func (r guiInstallRegistry) Get(a model.Agent) (install.AgentAdapter, bool) {
	return r.Registry.Get(a)
}

type guiUninstallRegistry struct{ *agents.Registry }

func (r guiUninstallRegistry) Get(a model.Agent) (uninstall.AgentAdapter, bool) {
	return r.Registry.Get(a)
}

// MachineActions creates the per-run operation service. Its routes are mounted
// only behind the server's cookie and tab-token checks.
func MachineActions(c *catalog.Catalog) *machineActions {
	home, _ := os.UserHomeDir()
	reg, _ := agents.NewDefaultRegistry()
	return &machineActions{home: home, cat: c, agents: reg, buildInstall: install.BuildPlan}
}

func (m *machineActions) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if m.home == "" || m.agents == nil {
		http.Error(w, "machine operations unavailable", http.StatusServiceUnavailable)
		return
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == machineActionsRoute:
		m.writeOptions(w, r)
	case r.Method == http.MethodGet && r.URL.Path == machineActionsRoute+"/result":
		m.serveResult(w, r.URL.Query().Get("id"))
	case r.Method == http.MethodPost && r.URL.Path == machineActionsRoute+"/preview":
		var request actionRequest
		if !readActionRequest(w, r, &request) {
			return
		}
		m.preview(w, request)
	case r.Method == http.MethodPost && (r.URL.Path == machineActionsRoute+"/apply" || r.URL.Path == machineActionsRoute+"/cancel"):
		var request struct {
			ID string `json:"id"`
		}
		if !readActionRequest(w, r, &request) {
			return
		}
		m.confirm(w, r, request.ID)
	default:
		http.NotFound(w, r)
	}
}

func readActionRequest(w http.ResponseWriter, r *http.Request, out any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		http.Error(w, "invalid operation", http.StatusBadRequest)
		return false
	}
	if decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid operation", http.StatusBadRequest)
		return false
	}
	return true
}

func writeActionJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

type availableActionAgent struct {
	ID              model.Agent    `json:"id"`
	Name            string         `json:"name"`
	Configured      bool           `json:"configured"`
	PermissionTiers bool           `json:"permissionTiers"`
	Components      []actionChoice `json:"components"`
}

type actionChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (m *machineActions) writeOptions(w http.ResponseWriter, r *http.Request) {
	state, err := update.LoadState(m.home)
	if err != nil {
		http.Error(w, "installation state unavailable", http.StatusServiceUnavailable)
		return
	}
	language, _ := i18n.Parse(r.URL.Query().Get("lang"))
	out := make([]availableActionAgent, 0)
	for _, id := range m.agents.SupportedAgents() {
		program, known := agentPrograms[id]
		if !known || len(m.cat.ForAgent(id)) == 0 {
			continue
		}
		_, configured := state.Agents[id]
		options := app.InstallOptions(m.cat, []model.Agent{id}, language)
		candidates := make([]actionChoice, 0, len(options.CustomComponents))
		for _, item := range options.CustomComponents {
			candidates = append(candidates, actionChoice{item.ID, item.Label})
		}
		out = append(out, availableActionAgent{id, program.name, configured, options.TierCapable, candidates})
	}
	writeActionJSON(w, struct {
		Agents []availableActionAgent `json:"agents"`
	}{out})
}

func (m *machineActions) preview(w http.ResponseWriter, req actionRequest) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.runningID != "" {
		http.Error(w, "operation in progress", http.StatusConflict)
		return
	}
	operation, err := m.prepare(req)
	if err != nil {
		http.Error(w, "could not prepare operation", http.StatusUnprocessableEntity)
		return
	}
	var secret [operationIDBytes]byte
	if _, err := rand.Read(secret[:]); err != nil {
		operation.discard()
		http.Error(w, "could not prepare operation", http.StatusInternalServerError)
		return
	}
	operation.plan.ID = hex.EncodeToString(secret[:])
	operation.plan.ExpiresAt = time.Now().Add(5 * time.Minute)
	if m.pending != nil {
		m.pending.discard()
	}
	m.pending = &operation
	writeActionJSON(w, operation.plan)
}

func (m *machineActions) confirm(w http.ResponseWriter, r *http.Request, id string) {
	m.mu.Lock()
	if m.pending == nil || m.pending.plan.ID != id || m.runningID != "" {
		m.mu.Unlock()
		http.Error(w, "operation unavailable", http.StatusConflict)
		return
	}
	action := m.pending
	m.pending = nil
	expired := !time.Now().Before(action.plan.ExpiresAt)
	if expired || r.URL.Path == machineActionsRoute+"/cancel" {
		m.mu.Unlock()
		action.discard()
		if expired {
			http.Error(w, "operation expired", http.StatusConflict)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
		return
	}
	m.runningID = id
	m.mu.Unlock()
	// Once claimed, an operation finishes or rolls back even if its browser
	// disconnects. A disconnected request must not interrupt a write midway.
	writeActionJSON(w, m.apply(context.WithoutCancel(r.Context()), id, action))
}

func (m *machineActions) apply(ctx context.Context, id string, action *pendingAction) (result actionResult) {
	result.Status = "indeterminate"
	defer func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.runningID = ""
		const maxCompleted = 16
		if len(m.completed) == maxCompleted {
			m.completed = slices.Delete(m.completed, 0, 1)
		}
		m.completed = append(m.completed, completedAction{id, result})
	}()
	return action.apply(ctx)
}

func (m *machineActions) serveResult(w http.ResponseWriter, id string) {
	if len(id) != hex.EncodedLen(operationIDBytes) {
		http.Error(w, "operation result unavailable", http.StatusNotFound)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if id == m.runningID {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	for _, item := range m.completed {
		if item.id == id {
			writeActionJSON(w, item.result)
			return
		}
	}
	http.Error(w, "operation result unavailable", http.StatusNotFound)
}

func (m *machineActions) prepare(req actionRequest) (pendingAction, error) {
	if req.Action == "restore" {
		return m.prepareRestore(req.BackupID)
	}
	if req.Action == "rename" {
		return m.prepareRename(req.BackupID, req.Name)
	}
	if req.Action == skillsAction {
		return m.prepareSkills()
	}
	adapter, ok := m.agents.Get(req.Agent)
	if !ok || len(m.cat.ForAgent(req.Agent)) == 0 {
		return pendingAction{}, errors.New("unsupported agent")
	}
	state, err := update.LoadState(m.home)
	if err != nil {
		return pendingAction{}, err
	}
	current, configured := state.Agents[req.Agent]
	agentList := []model.Agent{req.Agent}
	intent := install.Intent{Agents: agentList, Mode: req.Mode, Custom: req.Custom, Tier: req.Tier}
	store := backup.NewOperations(m.home)

	switch req.Action {
	case "backup":
		receipt := update.StatePath(m.home)
		targets := []string{receipt}
		for _, target := range []string{adapter.SettingsPath(m.home), adapter.InstructionsPath(m.home)} {
			if target != "" && !slices.Contains(targets, target) {
				targets = append(targets, target)
			}
		}
		if err := store.ValidateCreatePaths(targets); err != nil {
			return pendingAction{}, err
		}
		guard, err := reviewBackupCreation(receipt, targets)
		if err != nil {
			return pendingAction{}, err
		}
		return pendingAction{
			plan: actionPlan{Agent: req.Agent, Steps: backupStep("backup:create"), Targets: targets},
			apply: func(context.Context) actionResult {
				created, err := store.CreateReviewed(targets, "Active Stack GUI", guard)
				return actionResult{Status: backupResultStatus(err), BackupID: created.ID}
			},
		}, nil
	case "reinstall":
		if !configured {
			return pendingAction{}, errors.New("agent has no saved selection")
		}
		intent = install.Intent{Agents: agentList, Mode: current.Mode, Custom: current.Custom, Tier: current.Tier}
	case "permissions":
		if !model.TierCapable(agentList) || !intent.Tier.IsValid() {
			return pendingAction{}, errors.New("unsupported permission tier")
		}
		intent.Mode = model.ModeCustom
		intent.Custom = []string{install.SecurityFirstHarnessID}
	case "uninstall":
		if configured {
			intent.Mode, intent.Custom = current.Mode, current.Custom
			combined, err := m.withSavedExtras(intent)
			if err != nil {
				return pendingAction{}, err
			}
			intent = combined
			selected, err := install.SelectHarnesses(m.cat, intent)
			if err != nil {
				return pendingAction{}, err
			}
			intent.Mode = model.ModeCustom
			intent.Custom = make([]string, 0, len(selected))
			for _, harness := range selected {
				intent.Custom = append(intent.Custom, harness.ID)
			}
		}
		operation, err := m.prepareUninstall(intent)
		operation.plan.Agent, operation.plan.Mode, operation.plan.Custom = req.Agent, intent.Mode, intent.Custom
		if configured {
			operation.plan.Mode, operation.plan.Custom = current.Mode, current.Custom
		}
		return operation, err
	case "install":
	default:
		return pendingAction{}, errors.New("unsupported operation")
	}
	if !intent.Mode.IsValid() || (intent.Tier != "" && !intent.Tier.IsValid()) {
		return pendingAction{}, errors.New("unsupported mode or tier")
	}
	if intent.Tier == "" {
		intent.Tier = model.TierBalanceado
	}
	saved := intent
	if req.Action == "reinstall" {
		combined, err := m.withSavedExtras(intent)
		if err != nil {
			return pendingAction{}, err
		}
		intent = combined
	}
	if req.Action == "permissions" && configured {
		saved.Mode, saved.Custom = current.Mode, current.Custom
	}
	operation, err := m.prepareInstall(intent, saved, adapter)
	operation.plan.Agent = req.Agent
	if req.Action != "permissions" {
		operation.plan.Mode, operation.plan.Custom = saved.Mode, saved.Custom
	}
	if model.TierCapable(agentList) {
		operation.plan.Tier = saved.Tier
	}
	return operation, err
}

func reviewBackupCreation(receipt string, targets []string) (func() error, error) {
	if _, err := os.Lstat(filepath.Dir(receipt)); !errors.Is(err, os.ErrNotExist) {
		return pipeline.ReviewTargets(targets)
	}
	// Taking the store lock on a fresh profile creates the receipt directory.
	// The reviewed receipt itself must still be absent after taking the lock.
	var agentPaths []string
	for _, path := range targets {
		if path != receipt {
			agentPaths = append(agentPaths, path)
		}
	}
	guard, err := pipeline.ReviewTargets(agentPaths)
	if err != nil {
		return nil, err
	}
	return func() error {
		if _, err := os.Lstat(receipt); !errors.Is(err, os.ErrNotExist) {
			return pipeline.ErrPlanChanged
		}
		return guard()
	}, nil
}

// withSavedExtras translates a preset plus previously installed custom
// harnesses into one explicit selection for the engine.
func (m *machineActions) withSavedExtras(intent install.Intent) (install.Intent, error) {
	if intent.Mode == model.ModeCustom || len(intent.Custom) == 0 {
		return intent, nil
	}
	preset, err := install.SelectHarnesses(m.cat, intent)
	if err != nil {
		return install.Intent{}, err
	}
	intent.Mode = model.ModeCustom
	intent.Custom = slices.Clone(intent.Custom)
	for _, harness := range preset {
		if !slices.Contains(intent.Custom, harness.ID) {
			intent.Custom = append(intent.Custom, harness.ID)
		}
	}
	return intent, nil
}

func (m *machineActions) prepareInstall(intent, saved install.Intent, adapter agents.Adapter) (pendingAction, error) {
	selected, err := install.SelectHarnesses(m.cat, intent)
	if err != nil {
		return pendingAction{}, err
	}
	verification := verify.BuildHook(selected, []verify.Adapter{adapter}, m.home)
	req := app.InstallRequest{
		HomeDir: m.home, Intent: intent, NoSelfInstall: true,
		BuildPlan: func(c install.Catalog, selection install.Intent, opts install.Options) (install.Plan, error) {
			opts = install.WithEmbeddedSkillsFS(opts, assets.SkillsFS)
			opts.AdditionalSnapshotPaths = []string{update.StatePath(m.home)}
			return m.buildInstall(c, selection, opts)
		},
		VerifyHook: func() error {
			if err := verification(); err != nil {
				return err
			}
			return update.SaveIntent(m.home, saved)
		},
	}
	op, outcome := app.PrepareInstall(req, m.cat, guiInstallRegistry{m.agents}, nil)
	if op == nil {
		return pendingAction{}, outcome.PlanErr
	}
	return pendingAction{
		plan: actionPlan{Steps: op.Preview(), Targets: op.Targets()},
		apply: func(ctx context.Context) actionResult {
			out := op.Apply(ctx)
			switch out.Kind {
			case app.InstallSucceeded:
				if len(out.Degraded) > 0 {
					return actionResult{Status: "degraded"}
				}
				return actionResult{Status: "applied"}
			case app.InstallGuardAborted:
				return actionResult{Status: "dependencies"}
			default:
				return failedAction(out.ExecResult)
			}
		},
		cancel: op.Cancel,
	}, nil
}

func (m *machineActions) prepareUninstall(intent install.Intent) (pendingAction, error) {
	if !intent.Mode.IsValid() {
		return pendingAction{}, errors.New("unsupported mode")
	}
	req := app.UninstallRequest{
		HomeDir: m.home,
		Intent:  uninstall.Intent{Agents: intent.Agents, Mode: intent.Mode, Custom: intent.Custom, Strategy: uninstall.StrategyTargeted},
		BuildPlan: func(c uninstall.Catalog, selection uninstall.Intent, opts uninstall.Options) (uninstall.Plan, error) {
			opts.AdditionalSnapshotPaths = []string{update.StatePath(m.home)}
			plan, err := uninstall.BuildPlan(c, selection, opts)
			if err != nil {
				return uninstall.Plan{}, err
			}
			if len(plan.Prepare) == 0 {
				return uninstall.Plan{}, errors.New("no uninstall steps")
			}
			plan.Apply = append(plan.Apply, machineStep{"receipt:update", func() error {
				return update.DropAgents(m.home, selection.Agents)
			}})
			return plan, nil
		},
	}
	op, outcome := app.PrepareUninstall(req, m.cat, guiUninstallRegistry{m.agents}, nil)
	if op == nil {
		return pendingAction{}, outcome.PlanErr
	}
	return pendingAction{
		plan: actionPlan{Steps: op.Preview(), Targets: op.Targets()},
		apply: func(ctx context.Context) actionResult {
			out := op.Apply(ctx)
			if out.Kind == app.UninstallSucceeded {
				return actionResult{Status: "applied"}
			}
			return failedAction(out.ExecResult)
		},
		cancel: op.Cancel,
	}, nil
}

func (m *machineActions) prepareRestore(id string) (pendingAction, error) {
	store := backup.NewOperations(m.home)
	var operation pendingAction
	err := store.ReviewSnapshot(id, func(snapshot backup.Manifest) error {
		targets, sources, err := store.ReviewedRestorePaths(snapshot)
		if err != nil {
			return err
		}
		if len(targets) == 0 {
			return errors.New("backup has no restore destinations")
		}
		guard, err := pipeline.ReviewTargets(append(slices.Clone(targets), sources...))
		if err != nil {
			return err
		}
		actions := make([]restoreTarget, 0, len(snapshot.Entries))
		for _, entry := range snapshot.Entries {
			kind := "replace"
			if !entry.Existed {
				kind = "remove"
			}
			actions = append(actions, restoreTarget{Path: entry.OriginalPath, Action: kind})
		}
		operation = pendingAction{
			plan: actionPlan{BackupID: id, Steps: backupStep("backup:restore"), Targets: targets, RestoreTargets: actions},
			apply: func(context.Context) actionResult {
				outcome, err := store.RestoreReviewed(id, guard)
				return actionResult{Status: backupResultStatus(err), BackupID: id, RecoveryID: outcome.Recovery.ID, Rollback: string(outcome.Rollback)}
			},
		}
		return nil
	})
	return operation, err
}

func (m *machineActions) prepareRename(id, name string) (pendingAction, error) {
	name, err := backup.NormalizeBackupName(name)
	if err != nil {
		return pendingAction{}, err
	}
	store := backup.NewOperations(m.home)
	var operation pendingAction
	err = store.ReviewSnapshot(id, func(snapshot backup.Manifest) error {
		if !store.CanRename(snapshot) {
			return errors.New("backup cannot be renamed")
		}
		path := filepath.Join(snapshot.RootDir, backup.ManifestFilename)
		guard, err := pipeline.ReviewTargets([]string{path})
		if err != nil {
			return err
		}
		previous := snapshot.Description
		if previous == "" {
			previous = id
		}
		operation = pendingAction{
			plan: actionPlan{BackupID: id, Name: name, PreviousName: previous, Steps: backupStep("backup:rename"), Targets: []string{}},
			apply: func(context.Context) actionResult {
				err := store.RenameReviewed(id, name, guard)
				return actionResult{Status: backupResultStatus(err), BackupID: id}
			},
		}
		return nil
	})
	return operation, err
}

type machineStep struct {
	id  string
	run func() error
}

func (s machineStep) ID() string { return s.id }
func (s machineStep) Run() error { return s.run() }

func backupStep(id string) []pipeline.PlannedStep {
	return []pipeline.PlannedStep{{ID: id, Stage: pipeline.StageApply}}
}

func backupResultStatus(err error) string {
	switch {
	case err == nil:
		return "applied"
	case errors.Is(err, backup.ErrOperationJournal):
		return "indeterminate"
	case errors.Is(err, pipeline.ErrPlanChanged), errors.Is(err, backup.ErrReviewedBackupChanged):
		return "stale"
	default:
		return "failed"
	}
}

func failedAction(out pipeline.ExecutionResult) actionResult {
	if errors.Is(out.Err, pipeline.ErrPlanChanged) {
		return actionResult{Status: "stale"}
	}
	result := actionResult{Status: "failed"}
	if out.Rollback.Stage == pipeline.StageRollback {
		result.Rollback = "failed"
		if out.Rollback.Success {
			result.Rollback = "restored"
		}
	}
	return result
}
