package providers

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/gui/session"
)

type dashboardSessions interface {
	DashboardSessions() map[string][]session.DashboardSession
}

type ProjectDashboard struct {
	Projects        []DashboardProject `json:"projects"`
	InstalledAgents int                `json:"installedAgents"`
}

type DashboardProject struct {
	Project
	Available  bool                       `json:"available"`
	Git        ProjectGit                 `json:"git"`
	Foundation DashboardFoundation        `json:"foundation"`
	Team       bool                       `json:"team"`
	Sessions   []session.DashboardSession `json:"sessions"`
}

type DashboardFoundation struct {
	Status   string `json:"status"`
	Step     string `json:"step,omitempty"`
	Complete bool   `json:"complete"`
}

// UseDashboardSessions wires the live session snapshot before serving requests.
func (r *ProjectRegistry) UseDashboardSessions(source dashboardSessions) {
	r.dashboardSessions = source
}

func (r *ProjectRegistry) ServeProjectDashboard(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	c, err := catalog.Load()
	if err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	dashboard, err := r.dashboard(c, func(program string) bool {
		_, err := exec.LookPath(program)
		return err == nil
	})
	writeProjectReply(w, http.StatusOK, dashboard, err)
}

func (r *ProjectRegistry) dashboard(c *catalog.Catalog, hasProgram func(string) bool) (ProjectDashboard, error) {
	list, err := r.List()
	if err != nil {
		return ProjectDashboard{}, err
	}
	result := ProjectDashboard{Projects: make([]DashboardProject, 0, len(list))}
	for id := range catalogAgentIDs(c) {
		if program, known := agentPrograms[id]; known && hasProgram(program.executable) {
			result.InstalledAgents++
		}
	}
	var sessions map[string][]session.DashboardSession
	if r.dashboardSessions != nil {
		sessions = r.dashboardSessions.DashboardSessions()
	}
	for _, project := range list {
		item := DashboardProject{
			Project: project, Foundation: DashboardFoundation{Status: "unavailable"},
			Sessions: append([]session.DashboardSession{}, sessions[project.ID]...),
		}
		root, err := r.OpenProject(project.ID)
		if err == nil {
			item.Available = true
			item.Git = projectGit(root)
			item.Foundation = dashboardFoundation(root)
			item.Team = projectHasTeam(root)
			root.Close()
		}
		result.Projects = append(result.Projects, item)
	}
	return result, nil
}

func dashboardFoundation(root *os.Root) DashboardFoundation {
	state := projectFoundationWithMissing(root)
	return DashboardFoundation{Status: state.Status, Step: state.Step, Complete: state.Step == "done"}
}

func projectHasTeam(root *os.Root) bool {
	data, err := readSummaryFile(root, ".active-stack/team.json", 64<<10)
	if err != nil {
		return false
	}
	var team struct {
		Version  *int   `json:"version"`
		Size     int    `json:"size"`
		Tracking string `json:"tracking"`
	}
	return json.Unmarshal(data, &team) == nil && team.Size >= 2 &&
		(team.Version == nil || *team.Version == 1) && (team.Tracking == "local" || team.Tracking == "clickup")
}
