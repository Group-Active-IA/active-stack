package providers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/selfupdate"
	"github.com/Group-Active-IA/active-stack/internal/update"
	"github.com/Group-Active-IA/active-stack/internal/verify"
)

const maintenanceRoute = "/api/v1/machine/maintenance"

type releasePreview struct {
	ID        string    `json:"id"`
	Version   string    `json:"version"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// MachineMaintenance adds verification and restart-aware self-update to the
// same per-panel machine operation lock.
func MachineMaintenance(actions *machineActions, version string, restart func(string)) http.Handler {
	return &machineMaintenance{
		actions: actions, current: version, restart: restart,
		available: selfupdate.Available, apply: selfupdate.ApplyExpected,
		executable: os.Executable,
	}
}

type machineMaintenance struct {
	mu         sync.Mutex
	actions    *machineActions
	current    string
	pending    releasePreview
	restart    func(string)
	available  func(context.Context, string, string, string) (string, error)
	apply      func(context.Context, string, string, string, string, string) (string, error)
	executable func() (string, error)
}

func (m *machineMaintenance) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == maintenanceRoute:
		m.summary(w)
	case r.Method == http.MethodGet && r.URL.Path == maintenanceRoute+"/verify":
		m.verify(w, r)
	case r.Method == http.MethodPost && r.URL.Path == maintenanceRoute+"/check":
		m.check(w, r)
	case r.Method == http.MethodPost && r.URL.Path == maintenanceRoute+"/apply":
		var req struct {
			ID string `json:"id"`
		}
		if readActionRequest(w, r, &req) {
			m.confirm(w, r, req.ID)
		}
	default:
		http.NotFound(w, r)
	}
}

type maintenanceEvent struct {
	Action     string    `json:"action"`
	Status     string    `json:"status"`
	FinishedAt time.Time `json:"finishedAt"`
}

func (m *machineMaintenance) summary(w http.ResponseWriter) {
	history := make([]maintenanceEvent, 0)
	available := m.actions.home != ""
	if available {
		records, err := backup.NewOperations(m.actions.home).History()
		available = err == nil
		for _, record := range records {
			history = append(history, maintenanceEvent{record.Action, record.Status, record.FinishedAt})
		}
	}
	writeActionJSON(w, struct {
		Current          string             `json:"current"`
		History          []maintenanceEvent `json:"history"`
		HistoryAvailable bool               `json:"historyAvailable"`
	}{m.current, history, available})
}

type verificationCheck struct {
	ID     string             `json:"id"`
	Status verify.CheckStatus `json:"status"`
}

func (m *machineMaintenance) verify(w http.ResponseWriter, r *http.Request) {
	m.actions.mu.Lock()
	defer m.actions.mu.Unlock()
	if m.actions.runningID != "" {
		http.Error(w, "operation in progress", http.StatusConflict)
		return
	}
	if m.actions.home == "" || m.actions.agents == nil {
		http.Error(w, "verification unavailable", http.StatusServiceUnavailable)
		return
	}
	state, err := update.LoadState(m.actions.home)
	if err != nil {
		http.Error(w, "installation receipt unavailable", http.StatusServiceUnavailable)
		return
	}
	checks := []verificationCheck{{"catalog", verify.CheckStatusPassed}}
	ids := make([]model.Agent, 0, len(state.Agents))
	for id := range state.Agents {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var engineChecks []verify.Check
	seen := make(map[string]bool)
	for _, id := range ids {
		adapter, supported := m.actions.agents.Get(id)
		selection := state.Agents[id]
		if !supported || !selection.Mode.IsValid() {
			checks = append(checks, verificationCheck{"selection:" + string(id), verify.CheckStatusSkipped})
			continue
		}
		intent := install.Intent{Agents: []model.Agent{id}, Mode: selection.Mode, Custom: selection.Custom}
		harnesses, err := install.SelectHarnesses(m.actions.cat, intent)
		if err != nil {
			checks = append(checks, verificationCheck{"selection:" + string(id), verify.CheckStatusFailed})
			continue
		}
		for _, harnessID := range selection.Custom {
			harness, ok := m.actions.cat.ByID(harnessID)
			if ok && !slices.ContainsFunc(harnesses, func(h model.Harness) bool { return h.ID == harnessID }) {
				harnesses = append(harnesses, harness)
			}
		}
		for _, h := range harnesses {
			for _, check := range verify.ChecksForHarness(h, []verify.Adapter{adapter}, m.actions.home, verify.WithLocalReadsOnly()) {
				if !seen[check.ID] {
					seen[check.ID] = true
					engineChecks = append(engineChecks, check)
				}
			}
		}
	}
	if len(state.Agents) == 0 {
		checks = append(checks, verificationCheck{"configuration", verify.CheckStatusSkipped})
	}
	for _, item := range verify.RunChecks(r.Context(), engineChecks) {
		// Errors and descriptions may contain local paths or configuration
		// fragments. The panel needs only the durable identifier and outcome.
		checks = append(checks, verificationCheck{item.ID, item.Status})
	}
	writeActionJSON(w, struct {
		SchemaVersion int                 `json:"schemaVersion"`
		Checks        []verificationCheck `json:"checks"`
	}{1, checks})
}

func (m *machineMaintenance) check(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pending = releasePreview{}
	ctx, cancel := context.WithTimeout(r.Context(), selfupdate.Timeout)
	defer cancel()
	version, err := m.available(ctx, m.current, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		http.Error(w, "release lookup unavailable", http.StatusServiceUnavailable)
		return
	}
	if version == "" {
		writeActionJSON(w, releasePreview{})
		return
	}
	var secret [24]byte
	if _, err := rand.Read(secret[:]); err != nil {
		http.Error(w, "could not prepare update", http.StatusInternalServerError)
		return
	}
	m.pending = releasePreview{
		ID: hex.EncodeToString(secret[:]), Version: version, ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	writeActionJSON(w, m.pending)
}

func (m *machineMaintenance) confirm(w http.ResponseWriter, r *http.Request, id string) {
	m.mu.Lock()
	preview := m.pending
	if id == "" || id != preview.ID || !time.Now().Before(preview.ExpiresAt) {
		m.mu.Unlock()
		http.Error(w, "update unavailable", http.StatusConflict)
		return
	}
	if !m.actions.beginMaintenance() {
		m.mu.Unlock()
		http.Error(w, "operation in progress", http.StatusConflict)
		return
	}
	m.pending = releasePreview{}
	m.mu.Unlock()
	scheduled := false
	defer func() {
		if !scheduled {
			m.actions.finishMaintenance()
		}
	}()

	exe, err := m.executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil || m.actions.home == "" || m.restart == nil {
		http.Error(w, "update unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	if _, err := m.apply(ctx, m.actions.home, exe, runtime.GOOS, runtime.GOARCH, preview.Version); err != nil {
		if errors.Is(err, selfupdate.ErrReleaseChanged) {
			http.Error(w, "release changed", http.StatusConflict)
		} else {
			http.Error(w, "update failed", http.StatusBadGateway)
		}
		return
	}
	writeActionJSON(w, actionResult{Status: "restarting"})
	scheduled = true
	m.restart(exe)
}

func (m *machineActions) beginMaintenance() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.runningID != "" {
		return false
	}
	m.runningID = "maintenance"
	if m.pending != nil {
		m.pending.discard()
		m.pending = nil
	}
	return true
}

func (m *machineActions) finishMaintenance() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.runningID = ""
}
