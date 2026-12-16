package providers

import (
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

// MachineSnapshot contains only data intended for the machine overview.
type MachineSnapshot struct {
	SchemaVersion    int                 `json:"schemaVersion"`
	Agents           []MachineAgent      `json:"agents"`
	Dependencies     []MachineDependency `json:"dependencies"`
	Backups          []MachineBackup     `json:"backups"`
	BackupsAvailable bool                `json:"backupsAvailable"`
}

type MachineAgent struct {
	ID            model.Agent          `json:"id"`
	Name          string               `json:"name"`
	Installed     bool                 `json:"installed"`
	Session       MachineSession       `json:"session"`
	Configuration MachineConfiguration `json:"configuration"`
}

type MachineDependency struct {
	Name     string `json:"name"`
	Detected bool   `json:"detected"`
}

type MachineBackup struct {
	ID              string    `json:"id"`
	CreatedAt       time.Time `json:"createdAt"`
	FileCount       int       `json:"fileCount"`
	Description     string    `json:"description,omitempty"`
	RenameAvailable bool      `json:"renameAvailable"`
}

// MachineJSON resolves binaries, delegates supported login status to the
// agent CLI, and reads the Active Stack installation receipt.
func MachineJSON(c *catalog.Catalog) func() ([]byte, error) {
	return newMachineJSON(c, func() string {
		home, _ := os.UserHomeDir()
		return home
	}, func(program string) string {
		path, err := exec.LookPath(program)
		if err != nil {
			return ""
		}
		return path
	}, probeSession, time.Now)
}

const machineSessionTTL = 15 * time.Second

// Cache only session badges. The receipt, backups and presence of binaries
// are read afresh so a completed operation is visible on the next request.
func newMachineJSON(c *catalog.Catalog, homeDir func() string, lookPath func(string) string, probe func(string, model.Agent) MachineSession, now func() time.Time) func() ([]byte, error) {
	sessions := map[model.Agent]*machineSessionCache{
		model.AgentClaude:   {},
		model.AgentCodex:    {},
		model.AgentOpenCode: {},
	}
	return func() ([]byte, error) {
		home := homeDir()
		return json.Marshal(inspectMachine(c, home, func(program string) bool {
			return lookPath(program) != ""
		}, func(id model.Agent) MachineSession {
			cache := sessions[id]
			if cache == nil {
				return probe(home, id)
			}
			path := lookPath(agentPrograms[id].executable)
			return cache.read(home, path, now, func() MachineSession { return probe(home, id) })
		}))
	}
}

type machineSessionCache struct {
	mu          sync.Mutex
	home        string
	executable  string
	status      MachineSession
	refreshedAt time.Time
}

func (c *machineSessionCache) read(home, executable string, now func() time.Time, probe func() MachineSession) MachineSession {
	if executable == "" {
		return SessionUnknown
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.home == home && c.executable == executable && now().Sub(c.refreshedAt) < machineSessionTTL {
		return c.status
	}
	c.status = probe()
	c.home = home
	c.executable = executable
	c.refreshedAt = now()
	return c.status
}

type machineProgram struct{ name, executable string }

var agentPrograms = map[model.Agent]machineProgram{
	model.AgentClaude:      {"Claude Code", "claude"},
	model.AgentCodex:       {"Codex", "codex"},
	model.AgentOpenCode:    {"OpenCode", "opencode"},
	model.AgentGemini:      {"Gemini CLI", "gemini"},
	model.AgentCursor:      {"Cursor", "cursor"},
	model.AgentVSCode:      {"VS Code", "code"},
	model.AgentWindsurf:    {"Windsurf", "windsurf"},
	model.AgentAntigravity: {"Antigravity", "antigravity"},
}

func inspectMachine(c *catalog.Catalog, home string, hasProgram func(string) bool, session func(model.Agent) MachineSession) MachineSnapshot {
	out := MachineSnapshot{
		SchemaVersion: 1,
		Agents:        []MachineAgent{},
		Dependencies:  []MachineDependency{},
		Backups:       []MachineBackup{},
	}
	var configurados map[model.Agent]update.AgentSelection
	if home != "" {
		if state, err := update.LoadState(home); err == nil {
			configurados = state.Agents
		}
	}
	for id := range catalogAgentIDs(c) {
		if program, known := agentPrograms[id]; known {
			installed := hasProgram(program.executable)
			configuration := ConfigurationUnknown
			if configurados != nil {
				configuration = ConfigurationUnmanaged
				if _, ok := configurados[id]; ok {
					configuration = ConfigurationManaged
				}
			}
			out.Agents = append(out.Agents, MachineAgent{
				ID: id, Name: program.name, Installed: installed,
				Session: SessionNotApplicable, Configuration: configuration,
			})
		}
	}
	slices.SortFunc(out.Agents, func(a, b MachineAgent) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	var sessions sync.WaitGroup
	defer sessions.Wait()
	for i := range out.Agents {
		agent := &out.Agents[i]
		if agent.Installed {
			sessions.Go(func() { agent.Session = session(agent.ID) })
		}
	}
	for _, name := range system.DependencyPrograms(system.PlatformProfile{OS: runtime.GOOS}) {
		out.Dependencies = append(out.Dependencies, MachineDependency{name, hasProgram(name)})
	}
	for _, h := range c.Harnesses {
		if h.ID == "openspec" {
			out.Dependencies = append(out.Dependencies, MachineDependency{h.ID, hasProgram(h.ID)})
			break
		}
	}
	if home == "" {
		return out
	}
	store := backup.NewOperations(home)
	backups, err := store.List()
	if err == nil {
		out.BackupsAvailable = true
		for _, item := range backups {
			renameAvailable := store.CanRename(item)
			description := ""
			if renameAvailable {
				description = item.Description
			}
			out.Backups = append(out.Backups, MachineBackup{
				ID: item.ID, CreatedAt: item.CreatedAt, FileCount: item.FileCount,
				Description: description, RenameAvailable: renameAvailable,
			})
		}
		slices.SortFunc(out.Backups, func(a, b MachineBackup) int { return b.CreatedAt.Compare(a.CreatedAt) })
	}
	return out
}

func catalogAgentIDs(c *catalog.Catalog) map[model.Agent]bool {
	ids := make(map[model.Agent]bool)
	for _, harness := range c.Harnesses {
		for _, id := range harness.Agents {
			ids[id] = true
		}
	}
	return ids
}
