package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestMachineJSONReusesOnlySessionStatus(t *testing.T) {
	home := t.TempDir()
	receipt := filepath.Join(home, ".active-stack", "installation.json")
	if err := os.MkdirAll(filepath.Dir(receipt), 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	executable := "codex-one"
	probes := 0
	status := SessionStarted
	c := &catalog.Catalog{Harnesses: []model.Harness{{Agents: []model.Agent{model.AgentCodex}}}}
	read := newMachineJSON(c, func() string { return home }, func(program string) string {
		if program == "codex" {
			return executable
		}
		return ""
	}, func(string, model.Agent) MachineSession {
		probes++
		return status
	}, func() time.Time { return now })

	check := func(wantProbes int, wantSession MachineSession, wantConfiguration MachineConfiguration) {
		t.Helper()
		data, err := read()
		if err != nil {
			t.Fatal(err)
		}
		var snapshot MachineSnapshot
		if err := json.Unmarshal(data, &snapshot); err != nil {
			t.Fatal(err)
		}
		agent := snapshot.Agents[0]
		if probes != wantProbes || agent.Session != wantSession || agent.Configuration != wantConfiguration {
			t.Fatalf("probes=%d agent=%+v, want %d, %s, %s", probes, agent, wantProbes, wantSession, wantConfiguration)
		}
	}

	check(1, SessionStarted, ConfigurationUnmanaged)
	if err := os.WriteFile(receipt, []byte(`{"version":1,"agents":{"codex":{"mode":"lite"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	status = SessionNotStarted
	check(1, SessionStarted, ConfigurationManaged)
	executable = "codex-two"
	check(2, SessionNotStarted, ConfigurationManaged)
	status = SessionUnknown
	now = now.Add(machineSessionTTL)
	check(3, SessionUnknown, ConfigurationManaged)
	check(3, SessionUnknown, ConfigurationManaged)
}

func TestMachineJSONSharesConcurrentSessionProbes(t *testing.T) {
	home := t.TempDir()
	c := &catalog.Catalog{Harnesses: []model.Harness{{Agents: []model.Agent{model.AgentClaude, model.AgentCodex}}}}
	var probes atomic.Int32
	started := make(chan model.Agent, 4)
	resume := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	})
	read := newMachineJSON(c, func() string { return home }, func(program string) string { return program }, func(_ string, id model.Agent) MachineSession {
		probes.Add(1)
		started <- id
		<-resume
		return SessionStarted
	}, time.Now)

	finished := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := read()
			finished <- err
		}()
	}
	deadline := time.After(2 * time.Second)
	agents := make(map[model.Agent]bool)
	for range 2 {
		select {
		case id := <-started:
			agents[id] = true
		case <-deadline:
			t.Fatal("the Claude and Codex probes did not run concurrently")
		}
	}
	close(resume)
	for range 2 {
		select {
		case err := <-finished:
			if err != nil {
				t.Fatal(err)
			}
		case <-deadline:
			t.Fatal("machine snapshot did not finish")
		}
	}
	if len(agents) != 2 || probes.Load() != 2 {
		t.Fatalf("agents=%v, probes=%d, want one probe per agent across both reads", agents, probes.Load())
	}
}

func TestInspectMachineProjectsOnlyReadOnlyMetadata(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, ".claude")
	if err := os.Mkdir(config, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "credentials.json"), []byte("fixture-secret"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(home, ".active-stack", "backups", "install", backup.ManifestFilename)
	if err := backup.WriteManifest(manifest, backup.Manifest{
		ID: "existing", RootDir: filepath.Dir(manifest), CreatedAt: time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC),
		FileCount: 2, Description: "fixture-secret", Entries: []backup.ManifestEntry{{OriginalPath: "fixture-secret"}},
	}); err != nil {
		t.Fatal(err)
	}
	c := &catalog.Catalog{Harnesses: []model.Harness{{Agents: []model.Agent{model.AgentClaude, model.AgentCodex}}}}
	before, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	receipt := filepath.Join(home, ".active-stack", "installation.json")
	if err := os.WriteFile(receipt, []byte(`{"version":1,"agents":{"claude":{"mode":"lite"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	machine := inspectMachine(c, home,
		func(program string) bool { return program == "codex" || program == "git" },
		func(id model.Agent) MachineSession {
			if id != model.AgentCodex {
				t.Fatalf("status probe ran for missing program %s", id)
			}
			return SessionStarted
		})
	if !reflect.DeepEqual(machine.Agents, []MachineAgent{
		{ID: model.AgentClaude, Name: "Claude Code", Installed: false, Session: SessionNotApplicable, Configuration: ConfigurationManaged},
		{ID: model.AgentCodex, Name: "Codex", Installed: true, Session: SessionStarted, Configuration: ConfigurationUnmanaged},
	}) {
		t.Fatalf("agents = %+v", machine.Agents)
	}
	if len(machine.Dependencies) == 0 || machine.Dependencies[0].Name != "git" || !machine.Dependencies[0].Detected {
		t.Fatalf("dependencies = %+v", machine.Dependencies)
	}
	if len(machine.Backups) != 1 || machine.Backups[0].ID != "existing" || !machine.BackupsAvailable {
		t.Fatalf("backups = %+v", machine)
	}
	payload, err := json.Marshal(machine)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "fixture-secret") || strings.Contains(string(payload), home) {
		t.Fatalf("leaked host-private metadata: %s", payload)
	}
	after, err := os.ReadFile(manifest)
	if err != nil || string(before) != string(after) {
		t.Fatalf("manifest changed: %v", err)
	}
}

func TestInspectMachineEmptyHomeCreatesNothing(t *testing.T) {
	home := t.TempDir()
	machine := inspectMachine(&catalog.Catalog{}, home, func(string) bool { return false }, func(model.Agent) MachineSession { return SessionUnknown })
	dir, err := os.ReadDir(home)
	if err != nil || len(dir) != 0 || !machine.BackupsAvailable || len(machine.Backups) != 0 {
		t.Fatalf("home=%v snapshot=%+v error=%v", dir, machine, err)
	}
}

func TestInspectMachineUnreadableReceiptLeavesConfigurationUnknown(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".active-stack")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "installation.json"), []byte(`{"version":99}`), 0600); err != nil {
		t.Fatal(err)
	}
	c := &catalog.Catalog{Harnesses: []model.Harness{{Agents: []model.Agent{model.AgentOpenCode}}}}
	snapshot := inspectMachine(c, home, func(string) bool { return true }, func(model.Agent) MachineSession { return SessionUnknown })
	agent := snapshot.Agents[0]
	if !agent.Installed || agent.Session != SessionUnknown || agent.Configuration != ConfigurationUnknown {
		t.Fatalf("agent = %+v", agent)
	}
}
