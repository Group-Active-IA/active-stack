package providers

import (
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"slices"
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
	return func() ([]byte, error) {
		home, _ := os.UserHomeDir()
		return json.Marshal(inspectMachine(c, home, func(program string) bool {
			_, err := exec.LookPath(program)
			return err == nil
		}, func(id model.Agent) MachineSession { return probeSession(home, id) }))
	}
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
			status := SessionNotApplicable
			if installed {
				status = session(id)
			}
			configuration := ConfigurationUnknown
			if configurados != nil {
				configuration = ConfigurationUnmanaged
				if _, ok := configurados[id]; ok {
					configuration = ConfigurationManaged
				}
			}
			out.Agents = append(out.Agents, MachineAgent{
				ID: id, Name: program.name, Installed: installed,
				Session: status, Configuration: configuration,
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
