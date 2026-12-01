package providers

import (
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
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
	ID        model.Agent `json:"id"`
	Name      string      `json:"name"`
	Installed bool        `json:"installed"`
}

type MachineDependency struct {
	Name     string `json:"name"`
	Detected bool   `json:"detected"`
}

type MachineBackup struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	FileCount int       `json:"fileCount"`
}

// MachineJSON serves fresh data when requested. The checks resolve programs
// on PATH without launching them or inspecting credential/config files.
func MachineJSON(c *catalog.Catalog) func() ([]byte, error) {
	return func() ([]byte, error) {
		home, _ := os.UserHomeDir()
		return json.Marshal(inspectMachine(c, home, func(program string) bool {
			_, err := exec.LookPath(program)
			return err == nil
		}))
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

func inspectMachine(c *catalog.Catalog, home string, hasProgram func(string) bool) MachineSnapshot {
	out := MachineSnapshot{
		SchemaVersion: 1,
		Agents:        []MachineAgent{},
		Dependencies:  []MachineDependency{},
		Backups:       []MachineBackup{},
	}
	ids := make(map[model.Agent]bool)
	for _, harness := range c.Harnesses {
		for _, id := range harness.Agents {
			ids[id] = true
		}
	}
	for id := range ids {
		if program, known := agentPrograms[id]; known {
			out.Agents = append(out.Agents, MachineAgent{id, program.name, hasProgram(program.executable)})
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
	backups, err := app.ListBackups(home, i18n.Lang("en"))
	if err == nil {
		out.BackupsAvailable = true
		for _, backup := range backups {
			out.Backups = append(out.Backups, MachineBackup{backup.ID, backup.CreatedAt, backup.FileCount})
		}
		slices.SortFunc(out.Backups, func(a, b MachineBackup) int { return b.CreatedAt.Compare(a.CreatedAt) })
	}
	return out
}
